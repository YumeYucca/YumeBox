/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 *
 */

@file:Suppress("SimplifiableCallChain")

package com.github.yumeyucca.yumebox.runtime.service.core

import android.annotation.SuppressLint
import android.content.Context
import android.net.VpnService
import android.os.Build
import android.os.ParcelFileDescriptor
import android.system.Os
import com.github.yumeyucca.yumebox.core.bridge.Channel
import com.github.yumeyucca.yumebox.core.bridge.NativeProcess
import com.github.yumeyucca.yumebox.core.bridge.UnixSocketFactory
import com.github.yumeyucca.yumebox.core.model.ControlChannel
import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.core.runtime.runtimeHomeDir
import com.github.yumeyucca.yumebox.core.util.YamlCodec
import com.github.yumeyucca.yumebox.runtime.api.CoreApi
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.service.profile.fileProviderPaths
import com.github.yumeyucca.yumebox.runtime.service.util.SocketOwnerResolver
import com.github.yumeyucca.yumebox.runtime.service.util.awaitProcessGone
import com.github.yumeyucca.yumebox.runtime.service.util.importedDir
import com.github.yumeyucca.yumebox.runtime.transport.CoreController
import com.topjohnwu.superuser.Shell
import java.io.File
import java.io.FileInputStream
import java.io.FileOutputStream
import java.io.RandomAccessFile
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.util.*
import java.util.concurrent.ArrayBlockingQueue
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.ThreadFactory
import java.util.concurrent.ThreadPoolExecutor
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.locks.ReentrantLock
import javax.net.SocketFactory
import timber.log.Timber

/** The running core's local REST controller: Unix socket IPC and/or loopback HTTP + bearer secret. */
data class CoreEndpoint(
    val sock: String,
    val secret: String,
    val fileProviders: Map<String, String> = emptyMap(),
    val httpAddress: String? = null,
    val httpSecret: String = secret,
    val activeHttp: Boolean = false,
) {
    val httpClientAddress: String?
        get() = httpAddress?.let(::controllerClientAddress)

    val useHttp: Boolean
        get() = activeHttp && !httpAddress.isNullOrBlank()

    val activeBaseUrl: String
        get() = if (useHttp) "http://${httpClientAddress ?: httpAddress}" else "http://localhost"

    val activeSecret: String
        get() = if (useHttp) httpSecret else secret

    val activeKey: String
        get() = if (useHttp) "local:http:$httpAddress" else "local:ipc:${sock.orEmpty()}"
}

internal class ControllerLaunchPlan(
    val args: List<String>,
    val endpoint: CoreEndpoint,
)

internal class LocalControllerSocketFactory(
    private val endpoint: () -> CoreEndpoint?,
    private val defaultSock: String,
) : SocketFactory() {
    private fun delegate(): SocketFactory =
        if (endpoint()?.useHttp == true) getDefault() else UnixSocketFactory(endpoint()?.sock ?: defaultSock)

    override fun createSocket(): Socket = delegate().createSocket()

    override fun createSocket(host: String?, port: Int): Socket = delegate().createSocket(host, port)

    override fun createSocket(
        host: String?,
        port: Int,
        localHost: InetAddress?,
        localPort: Int,
    ): Socket = delegate().createSocket(host, port, localHost, localPort)

    override fun createSocket(host: InetAddress?, port: Int): Socket = delegate().createSocket(host, port)

    override fun createSocket(
        address: InetAddress?,
        port: Int,
        localAddress: InetAddress?,
        localPort: Int,
    ): Socket = delegate().createSocket(address, port, localAddress, localPort)
}

internal fun prepareControllerPlan(
    sockFile: File,
    config: String,
    channel: ControlChannel,
    shellAbi: Int,
    owner: RuntimeOwner,
    fileProviders: Map<String, String> = emptyMap(),
    passthrough: Boolean = false,
    kernelRuntime: String = "mihomo",
): ControllerLaunchPlan {
    val allowHttp = shellAbi >= 3 && owner != RuntimeOwner.Preview
    val rawConfig = if (passthrough) runCatching { YamlCodec.loadMap(config) }.getOrNull() else null
    val configuredAddress =
        if (!allowHttp) null
        else if (passthrough) (rawConfig?.get("external-controller") as? String)?.takeIf(String::isNotBlank)
        else controllerAddressFromConfig(config)
    // Keep the fallback ready so a denied IPC connection does not require restarting the root daemon.
    val autoHttp =
        !passthrough &&
            allowHttp &&
            configuredAddress == null &&
            (owner == RuntimeOwner.RootDaemon || channel == ControlChannel.Http)
    val httpAddress =
        if (autoHttp) {
            ServerSocket(0, 1, InetAddress.getByName("127.0.0.1")).use { "127.0.0.1:${it.localPort}" }
        } else configuredAddress
    val secret =
        when {
            autoHttp -> UUID.randomUUID().toString()
            passthrough -> rawConfig?.get("secret")?.toString().orEmpty()
            else -> controllerSecretFromConfig(config)
        }
    val unixControllerKey =
        when (kernelRuntime) {
            "clash-rs" -> "external-controller-ipc"
            "concord" -> null
            else -> "external-controller-unix"
        }
    val configuredSocket =
        unixControllerKey
            ?.let { rawConfig?.get(it) as? String }
            ?.takeIf(String::isNotBlank)
            ?.let { path -> File(path).let { if (it.isAbsolute) it else sockFile.parentFile?.resolve(path) } }
    val sockPath = (configuredSocket ?: sockFile).absolutePath

    val args = buildList {
        add("--controller")
        add(sockPath)
        if (passthrough) add(CONFIG_PASSTHROUGH_FLAG)
        if (!passthrough && httpAddress != null) {
            add("--controller-http")
            add(httpAddress)
            add("--controller-secret")
            add(secret)
        }
    }
    return ControllerLaunchPlan(
        args = args,
        endpoint =
            CoreEndpoint(
                sock = sockPath,
                secret = secret,
                fileProviders = fileProviders,
                httpAddress = httpAddress,
                activeHttp = channel == ControlChannel.Http && httpAddress != null,
            ),
    )
}

private const val CONFIG_PASSTHROUGH_FLAG = "--config-passthrough"

/** A wildcard bind address listens on every interface but is not a useful browser destination. */
private fun controllerClientAddress(address: String): String {
    val separator = if (address.startsWith('[')) address.indexOf("]:") + 1 else address.lastIndexOf(':')
    if (separator <= 0) return address
    val host = address.substring(0, separator).removePrefix("[").removeSuffix("]")
    val port = address.substring(separator + 1).toIntOrNull() ?: return address
    val clientHost =
        when (host.trim().lowercase()) {
            "",
            "*",
            "0.0.0.0",
            "::" -> "127.0.0.1"
            else -> host
        }
    val hostPart = if (clientHost.contains(':') && !clientHost.startsWith('[')) "[$clientHost]" else clientHost
    return "$hostPart:$port"
}

/** Tun fd created only after the previous core has exited. */
data class VpnTunnel(
    val fd: Int,
    val gateway: String,
    val dns: String,
)

/**
 * Launches and owns the out-of-process mihomo core. A tiny `libmihomo.so` PIE shell is fork+exec'd from
 * nativeLibraryDir and dlopens the compressed `libmihomocore.so` payload, then the existing socketpair and REST
 * protocols operate unchanged.
 *
 * Egress: in VPN mode the app's own UID stays inside the tunnel so regular app requests are proxied, while each
 * outbound core socket is exempted individually via `SCM_RIGHTS` + [VpnService.protect].
 */
class CoreProcess(
    private val context: Context,
    private val artifacts: CoreArtifacts,
    private val rootDaemonState: RootDaemonState,
    private val rootDaemonProbe: RootDaemonProbe,
) {
    @Volatile private var ownerChannel: Channel? = null
    @Volatile private var ownerExecutor: ExecutorService? = null

    /**
     * Reap any live core, then open the tun, then fork. The tun is created inside the lifecycle lock so a root daemon
     * and this VPN cannot hold a tunnel at the same time.
     */
    fun startVpn(
        config: String,
        profileDir: String,
        controlChannel: ControlChannel = ControlChannel.IpcFirst,
        passthrough: Boolean = false,
        openTunnel: () -> VpnTunnel,
    ): CoreEndpoint = withLifecycleLock {
        check(artifacts.activeKernelShellAbi(context) >= 3) {
            "Update the kernel to use profile-owned configuration"
        }
        reapBeforeLaunch()
        val tunnel = openTunnel()
        launchVpn(tunnel.fd, tunnel.gateway, tunnel.dns, config, profileDir, controlChannel, passthrough)
    }

    private fun launchVpn(
        tunFd: Int,
        gateway: String,
        dns: String,
        config: String,
        profileDir: String,
        controlChannel: ControlChannel,
        passthrough: Boolean,
    ): CoreEndpoint {
        try {
            val home = prepareHome(clearCoreLog = true)
            val plan =
                prepareControllerPlan(
                    sockFile = File(home, SOCK),
                    config = config,
                    channel = controlChannel,
                    shellAbi = artifacts.activeKernelShellAbi(context),
                    owner = RuntimeOwner.VpnService,
                    fileProviders = fileProviderPaths(config, File(profileDir), home.takeIf { passthrough }),
                    passthrough = passthrough,
                    kernelRuntime = if (passthrough) artifacts.activeKernelRuntime(context) else "mihomo",
                )

            val bindings = if (passthrough) emptyArray() else artifacts.hostArguments(context, profileDir, config)
            val tunOptions = if (dns.isEmpty()) emptyArray() else arrayOf("--dns", dns)
            val args =
                arrayOf(
                    "--home",
                    home.absolutePath,
                    *plan.args.toTypedArray(),
                    *bindings,
                    "--gateway",
                    gateway,
                    *tunOptions,
                    "--mode",
                    "vpn",
                    "--sdk",
                    Build.VERSION.SDK_INT.toString(),
                )
            Timber.tag(TAG).i("launch core, tunFd=%d", tunFd)
            val proc = spawn(home, args)
            running = proc

            val handoff = runCatching {
                val channel = Channel(proc.channelFd)
                val writer =
                    Executors.newSingleThreadExecutor(
                        ThreadFactory { runnable ->
                            Thread(runnable, "core-config-handoff").apply { isDaemon = true }
                        }
                    )
                var ownershipRpcStarted = false
                try {
                    val write = writer.submit {
                        val bytes = config.toByteArray(Charsets.UTF_8)
                        var offset = 0
                        while (offset < bytes.size) {
                            val len = minOf(CHUNK, bytes.size - offset)
                            channel.writeMessage(bytes, offset, len)
                            offset += len
                        }
                        channel.writeMessage(END, 0, END.size, attachFd = tunFd)
                    }
                    try {
                        write.get(HANDOFF_TIMEOUT_MS, TimeUnit.MILLISECONDS)
                    } catch (error: TimeoutException) {
                        runCatching { stopVpnProcess(proc) }
                        runCatching { channel.close() }
                        throw IllegalStateException("config/fd handoff timed out", error)
                    }
                    startOwnerQueryLoop(channel)
                    ownershipRpcStarted = true
                } finally {
                    writer.shutdownNow()
                    if (!ownershipRpcStarted) {
                        channel.close()
                    }
                }
            }
            handoff.getOrElse { error ->
                val stopped = stopVpnProcess(proc)
                stopOwnerQueryLoop()
                if (stopped) {
                    if (running === proc) running = null
                    current = null
                }
                throw IllegalStateException(
                    if (stopped) {
                        "config/fd handoff failed"
                    } else {
                        "config/fd handoff failed and core ${proc.pid} survived SIGKILL"
                    },
                    error,
                )
            }

            current = plan.endpoint
            return plan.endpoint
        } finally {
            closeReceivedFd(tunFd)
        }
    }

    private fun startOwnerQueryLoop(channel: Channel) {
        val resolver = SocketOwnerResolver(context)
        val ownerPool =
            ThreadPoolExecutor(
                    OWNER_POOL_SIZE,
                    OWNER_POOL_SIZE,
                    OWNER_KEEP_ALIVE_SECONDS,
                    TimeUnit.SECONDS,
                    ArrayBlockingQueue(OWNER_QUEUE_CAPACITY),
                    daemonThreadFactory("Core-Owner"),
                )
                .apply { allowCoreThreadTimeOut(true) }
        ownerChannel = channel
        ownerExecutor = ownerPool

        Thread {
            val buffer = ByteArray(OWNER_QUERY_BUFFER_SIZE)
            val statusReply = ByteArray(RPC_HEADER_SIZE)
            try {
                while (true) {
                    val result = channel.readMessage(buffer, 0, buffer.size)
                    if (result.count <= 0) break
                    if (result.count < RPC_HEADER_SIZE) {
                        if (result.fd >= 0) closeReceivedFd(result.fd)
                        continue
                    }
                    val reqId = readIntBE(buffer, 0)
                    val attachedFd = result.fd
                    when (buffer[4]) {
                        OP_PROTECT -> {
                            val ok =
                                if (result.count == RPC_HEADER_SIZE && attachedFd >= 0) {
                                    protectCoreSocket(attachedFd)
                                } else {
                                    if (attachedFd >= 0) closeReceivedFd(attachedFd)
                                    false
                                }
                            writeInlineStatus(channel, statusReply, reqId, if (ok) STATUS_OK else STATUS_FAILED)
                        }

                        OP_OWNER_QUERY -> {
                            if (attachedFd >= 0) closeReceivedFd(attachedFd)
                            val parsed = parseBinaryOwnerRequest(buffer, result.count)
                            if (parsed == null) {
                                writeInlineStatus(channel, statusReply, reqId, STATUS_FAILED)
                            } else {
                                try {
                                    ownerPool.execute {
                                        val reply = resolveOwnerReply(resolver, reqId, parsed)
                                        writeRpcFrame(channel, reply)
                                    }
                                } catch (_: RejectedExecutionException) {
                                    writeInlineStatus(channel, statusReply, reqId, STATUS_FAILED)
                                }
                            }
                        }

                        else -> {
                            if (attachedFd >= 0) closeReceivedFd(attachedFd)
                            writeInlineStatus(channel, statusReply, reqId, STATUS_FAILED)
                        }
                    }
                }
            } catch (error: Throwable) {
                if (ownerChannel === channel && isLocalCoreAlive()) {
                    Timber.tag(TAG).w(error, "socket owner RPC stopped unexpectedly")
                }
            } finally {
                if (ownerChannel === channel) ownerChannel = null
                if (ownerExecutor === ownerPool) ownerExecutor = null
                ownerPool.shutdownNow()
                try {
                    channel.close()
                } catch (_: Throwable) {}
            }
        }
            .apply {
                name = "Core-SocketOwner"
                isDaemon = true
                start()
            }
    }

    private fun writeInlineStatus(channel: Channel, scratch: ByteArray, reqId: Int, status: Byte) {
        putIntBE(scratch, 0, reqId)
        scratch[4] = status
        writeRpcFrame(channel, scratch)
    }

    private fun writeRpcFrame(channel: Channel, frame: ByteArray) {
        try {
            channel.writeMessage(frame, 0, frame.size)
        } catch (_: Throwable) {}
    }

    /** Protect only the child core's socket; regular app traffic must remain inside the VPN. */
    private fun protectCoreSocket(fd: Int): Boolean =
        try {
            val protected = (context as? VpnService)?.protect(fd) == true
            if (!protected) {
                Timber.tag(TAG).w("VpnService refused core socket protection")
            }
            protected
        } catch (error: Exception) {
            Timber.tag(TAG).w(error, "core socket protection failed")
            false
        } finally {
            closeReceivedFd(fd)
        }

    private fun closeReceivedFd(fd: Int) {
        try {
            ParcelFileDescriptor.adoptFd(fd).close()
        } catch (_: Throwable) {}
    }

    private fun resolveOwnerReply(
        resolver: SocketOwnerResolver,
        reqId: Int,
        request: ParsedOwnerRequest,
    ): ByteArray {
        val result = resolver.resolveOwner(request.protocol, request.source, request.target)
        if (!result.isFound) {
            val reply = ByteArray(RPC_HEADER_SIZE)
            putIntBE(reply, 0, reqId)
            reply[4] = STATUS_FAILED
            return reply
        }

        val pkgBytes = result.packageName.toByteArray(Charsets.UTF_8)
        val reply = ByteArray(9 + pkgBytes.size)
        putIntBE(reply, 0, reqId)
        reply[4] = STATUS_OK
        putIntBE(reply, 5, result.uid)
        pkgBytes.copyInto(reply, destinationOffset = 9)
        return reply
    }

    private class ParsedOwnerRequest(
        val protocol: Int,
        val source: InetSocketAddress,
        val target: InetSocketAddress,
    )

    private fun parseBinaryOwnerRequest(buffer: ByteArray, length: Int): ParsedOwnerRequest? {
        if (length < 13) return null
        val protocol = buffer[5].toInt() and 0xFF
        var offset = 6

        val srcLen = buffer[offset++].toInt() and 0xFF
        if ((srcLen != 4 && srcLen != 16) || offset + srcLen + 3 > length) return null
        val srcIp = InetAddress.getByAddress(buffer.copyOfRange(offset, offset + srcLen))
        offset += srcLen
        val srcPort = ((buffer[offset++].toInt() and 0xFF) shl 8) or (buffer[offset++].toInt() and 0xFF)

        val dstLen = buffer[offset++].toInt() and 0xFF
        if (dstLen != srcLen || offset + dstLen + 2 > length) return null
        val dstIp = InetAddress.getByAddress(buffer.copyOfRange(offset, offset + dstLen))
        offset += dstLen
        val dstPort = ((buffer[offset++].toInt() and 0xFF) shl 8) or (buffer[offset].toInt() and 0xFF)
        if (srcPort <= 0 || dstPort <= 0) return null

        return ParsedOwnerRequest(
            protocol = protocol,
            source = InetSocketAddress(srcIp, srcPort),
            target = InetSocketAddress(dstIp, dstPort),
        )
    }

    private fun readIntBE(buf: ByteArray, offset: Int): Int =
        ((buf[offset].toInt() and 0xFF) shl 24) or
            ((buf[offset + 1].toInt() and 0xFF) shl 16) or
            ((buf[offset + 2].toInt() and 0xFF) shl 8) or
            (buf[offset + 3].toInt() and 0xFF)

    private fun putIntBE(buf: ByteArray, offset: Int, value: Int) {
        buf[offset] = (value ushr 24).toByte()
        buf[offset + 1] = (value ushr 16).toByte()
        buf[offset + 2] = (value ushr 8).toByte()
        buf[offset + 3] = value.toByte()
    }

    private fun daemonThreadFactory(prefix: String): ThreadFactory {
        val index = AtomicInteger(1)
        return ThreadFactory { runnable ->
            Thread(runnable, "$prefix-${index.getAndIncrement()}").apply { isDaemon = true }
        }
    }

    /**
     * Launch the core as a detached ROOT Tun daemon via `su`: it runs in the root SELinux domain (free to open a kernel
     * TUN and program routes) and, unlike the VPN child core, outlives the app process — reattached over the REST
     * controller ([reconnectRoot]). [mode] = "tun" or "ebpf".
     */
    fun startRoot(
        mode: String,
        config: String,
        profileUuid: String,
        managedTun: String?,
        controlChannel: ControlChannel = ControlChannel.IpcFirst,
        passthrough: Boolean = false,
    ): CoreEndpoint = withLifecycleLock {
        check(artifacts.activeKernelShellAbi(context) >= 3) {
            "Update the kernel to use profile-owned configuration"
        }
        reapBeforeLaunch()
        launchRoot(mode, config, profileUuid, managedTun, controlChannel, passthrough)
    }

    private fun launchRoot(
        mode: String,
        config: String,
        profileUuid: String,
        managedTun: String?,
        controlChannel: ControlChannel,
        passthrough: Boolean,
    ): CoreEndpoint {
        val home = prepareHome(clearCoreLog = false)
        val profileDir = context.importedDir.resolve(profileUuid)
        val plan =
            prepareControllerPlan(
                sockFile = File(home, SOCK),
                config = config,
                channel = controlChannel,
                shellAbi = artifacts.activeKernelShellAbi(context),
                owner = RuntimeOwner.RootDaemon,
                fileProviders = fileProviderPaths(config, profileDir, home.takeIf { passthrough }),
                passthrough = passthrough,
                kernelRuntime = if (passthrough) artifacts.activeKernelRuntime(context) else "mihomo",
            )

        File(home, LEGACY_ROOT_CONFIG).delete()
        val fifo = File(home, ROOT_CONFIG_PIPE).apply { delete() }
        Os.mkfifo(fifo.absolutePath, ROOT_PIPE_MODE)

        val shell = artifacts.shell(context).absolutePath
        val coreLibrary = artifacts.library(context).absolutePath
        val logFile = File(home, CORE_LOG).absolutePath
        val controllerFlags = buildList {
            addAll(plan.args)
            if (!passthrough) addAll(artifacts.hostArguments(context, profileDir.absolutePath, config))
            if (managedTun != null) {
                add("--managed-tun")
                add(managedTun)
            }
        }
            .joinToString(" ") { quote(it) }
        val command =
            "exec ${quote(shell)} ${CoreArtifacts.LIBRARY_OPTION} ${quote(coreLibrary)} " +
                "--mode $mode --home ${quote(home.absolutePath)} " +
                "--sdk ${Build.VERSION.SDK_INT} " +
                "$controllerFlags " +
                "--config ${quote(fifo.absolutePath)} " +
                "</dev/null >${quote(logFile)} 2>&1 & echo \$!"

        Timber.tag(TAG).i("launch root core, mode=%s", mode)
        val result = Shell.cmd(command).exec()
        val pid = result.out.asSequence().mapNotNull { it.trim().toIntOrNull() }.firstOrNull()
        if (!(result.isSuccess && pid != null && pid > 0)) {
            fifo.delete()
            error("root core launch failed (success=${result.isSuccess} out=${result.out})")
        }

        val configBytes = config.toByteArray(Charsets.UTF_8)
        var writeFailure: Throwable? = null
        val writer = Thread {
            runCatching {
                FileOutputStream(fifo).use { it.write(configBytes) }
            }
                .onFailure {
                    writeFailure = it
                    Timber.tag(TAG).w(it, "root config pipe write failed")
                }
        }
            .apply {
                isDaemon = true
                start()
            }
        writer.join(FIFO_WRITE_TIMEOUT_MS)
        if (writer.isAlive) {
            Timber.tag(TAG).w("root config handoff timed out; killing pid %d", pid)
            runCatching { Shell.cmd("kill -KILL $pid").exec() }
            try {
                FileInputStream(fifo).use { it.readBytes() }
            } catch (_: Throwable) {}
            fifo.delete()
            error("root core config handoff timed out; pid $pid did not read its config")
        }
        fifo.delete()
        writeFailure?.let { error ->
            runCatching { Shell.cmd("kill -KILL $pid").exec() }
            throw IllegalStateException("root config handoff failed", error)
        }

        val record =
            RootDaemonState.Record(
                pid = pid,
                secret = plan.endpoint.activeSecret,
                mode = mode,
                startTimeTicks = rootDaemonProbe.startTimeTicks(pid) ?: 0L,
                launchedAt = System.currentTimeMillis(),
                controllerHttp = plan.endpoint.httpAddress.orEmpty(),
                useHttp = plan.endpoint.useHttp,
                controllerSock = plan.endpoint.sock,
                passthrough = passthrough,
                profileUuid = profileUuid,
                configDigest = RootDaemonState.configDigest(configBytes),
            )
        rootDaemonState.saveFileProviders(plan.endpoint.fileProviders)
        rootDaemonProbe.commit(record)
        Timber.tag(TAG).i("root core launched, pid=%d mode=%s", pid, mode)
        current = plan.endpoint
        return plan.endpoint
    }

    /**
     * Clear a previous core's leftovers before a new one is written into [home]: a stale controller socket makes
     * readiness probes hit a dead daemon, and a stale selector cache owned by another uid fails mihomo's BoltDB open.
     * [clearCoreLog] is false for the root daemon, whose launcher appends to the log the core already opened.
     */
    private fun prepareHome(clearCoreLog: Boolean): File {
        val home = context.runtimeHomeDir.apply { mkdirs() }
        prepareSelectorCache(home)
        if (clearCoreLog) File(home, CORE_LOG).delete()
        File(home, SOCK).delete()
        return home
    }

    /**
     * Both root and VPN cores use this home directory. The cache must remain owned by the app UID: root can read it,
     * while the VPN child cannot recover from a root-owned BoltDB file.
     */
    private fun prepareSelectorCache(home: File) {
        val cache = File(home, SELECTOR_CACHE)
        if (cache.canRead() && cache.canWrite()) return

        if (cache.exists()) {
            val uid = context.applicationInfo.uid
            val repaired = runCatching {
                Shell.cmd(
                        "chown $uid:$uid ${quote(cache.absolutePath)} && " + "chmod 0600 ${quote(cache.absolutePath)}"
                    )
                    .exec()
                    .isSuccess
            }
                .getOrDefault(false)
            if (repaired && cache.canRead() && cache.canWrite()) {
                Timber.tag(TAG).i("restored selector cache ownership to app uid=%d", uid)
                return
            }

            check(cache.delete()) { "Unable to replace inaccessible selector cache" }
            Timber.tag(TAG).w("discarded inaccessible selector cache after ownership repair failed")
        }

        check(cache.createNewFile()) { "Unable to create selector cache" }
        cache.setReadable(true, true)
        cache.setWritable(true, true)
        check(cache.canRead() && cache.canWrite()) { "Selector cache is not accessible to app" }
    }

    fun stop() = withLifecycleLock {
        val child = running
        if (child != null) {
            stopVpnProcess(child)
            if (!isVpnProcessAlive(child.pid)) {
                if (running === child) running = null
                current = null
            }
        }
        stopOwnerQueryLoop()
    }

    /**
     * The previous core must be gone before a new one is forked. VPN and root share tun, routes and the controller
     * socket, so a successor that starts during teardown races the predecessor and leaves two mihomo processes up.
     */
    private fun reapRootDaemon() {
        val record = rootDaemonState.load() ?: return
        if (!rootDaemonProbe.reap(record)) {
            error("root core ${record.pid} is still running")
        }
        rootDaemonProbe.discard()
        running = null
    }

    private fun reapBeforeLaunch() {
        PreviewCoreProcess.stopActive()
        val child = running
        if (child != null) {
            val stopped = stopVpnProcess(child)
            if (!stopped || isVpnProcessAlive(child.pid)) {
                error("VPN core ${child.pid} is still running")
            }
            if (running === child) running = null
        }
        reapRootDaemon()
    }

    /**
     * A selector change is persisted by mihomo during its orderly shutdown. The VpnService child used to be killed
     * here, which bypassed that flush and lost every selected node on restart.
     *
     * Returns true only after the pid is confirmed gone.
     */
    private fun stopVpnProcess(process: NativeProcess): Boolean {
        try {
            process.terminate()
        } catch (_: Throwable) {}
        if (waitVpnExit(process.pid, VPN_STOP_GRACE_MS)) return true
        Timber.tag(TAG).w("VPN core did not exit after SIGTERM; sending SIGKILL")
        try {
            process.kill()
        } catch (_: Throwable) {}
        if (!waitVpnExit(process.pid, VPN_STOP_KILL_WAIT_MS)) {
            Timber.tag(TAG).w("VPN core %d still alive after SIGKILL", process.pid)
            return false
        }
        return true
    }

    private fun stopOwnerQueryLoop() {
        val channel = ownerChannel
        ownerChannel = null
        ownerExecutor?.shutdownNow()
        ownerExecutor = null
        try {
            channel?.close()
        } catch (_: Throwable) {}
    }

    /**
     * Fork the core in [home]: the nativeLibraryDir copy first (non-root exec path), then an extracted, chmod'd copy if
     * the kernel refuses that exec (real exec failures now propagate).
     */
    private fun spawn(
        home: File,
        args: Array<String>,
    ): NativeProcess {
        val wd = home.absolutePath
        val bundled = artifacts.shell(context).absolutePath
        val launchArgs = artifacts.arguments(context, args)
        return try {
            NativeProcess.start(bundled, launchArgs, workdir = wd)
        } catch (t: Throwable) {
            Timber.tag(TAG).w(t, "exec from nativeLibraryDir failed; retrying from extracted copy")
            NativeProcess.start(extractBin().absolutePath, launchArgs, workdir = wd)
        }
    }

    /** Copy the PIE shell out of nativeLibraryDir into app storage and chmod it executable. */
    @SuppressLint("SetWorldReadable")
    private fun extractBin(): File {
        val src = artifacts.shell(context)
        val dst = File(context.filesDir, "bin/mihomo")
        dst.parentFile?.mkdirs()
        if (!dst.exists() || dst.length() != src.length()) {
            src.copyTo(dst, overwrite = true)
        }
        dst.setReadable(true, false)
        dst.setExecutable(true, false)
        return dst
    }

    companion object {
        /** The endpoint of the core currently running (null when stopped). Read by the controller client. */
        @Volatile
        var current: CoreEndpoint? = null
            private set(value) {
                field = value
                controller?.invalidateProviderList()
            }

        /** The loopback HTTP endpoint for the built-in dashboards, when a local core is running. */
        fun localControllerBackend(): RemoteBackend? {
            val endpoint = current ?: return null
            val address = endpoint.httpClientAddress ?: return null
            val separator = if (address.startsWith('[')) address.indexOf("]:") + 1 else address.lastIndexOf(':')
            if (separator < 0) return null
            val host = address.substring(0, separator).removePrefix("[").removeSuffix("]")
            val port = address.substring(separator + 1).toIntOrNull() ?: return null
            return RemoteBackend(
                id = "local-core",
                name = "YumeBox",
                host = host,
                port = port,
                secret = endpoint.httpSecret,
            )
        }

        /** The running core child, tracked statically for timeout recovery (see [killRunning]). */
        @Volatile private var running: NativeProcess? = null

        private fun waitVpnExit(
            pid: Int,
            timeoutMs: Long,
        ): Boolean = awaitProcessGone(timeoutMs, VPN_STOP_POLL_MS) { isVpnProcessAlive(pid) }

        private fun isVpnProcessAlive(pid: Int): Boolean = runCatching {
            Os.kill(pid, 0)
            true
        }
            .getOrDefault(false)

        /** Last-resort SIGKILL of the VPN child after its normal SIGTERM shutdown timed out. */
        fun killRunning() = withLifecycleLock {
            val child = running ?: return@withLifecycleLock
            try {
                child.kill()
            } catch (_: Throwable) {}
            if (waitVpnExit(child.pid, VPN_STOP_KILL_WAIT_MS)) {
                if (running === child) running = null
            } else {
                Timber.tag(TAG).w("VPN core %d still alive after SIGKILL", child.pid)
            }
        }

        /** True when a VPN child or a live root record already owns tun, routes and the socket. */
        internal fun realCoreReserved(rootDaemonProbe: RootDaemonProbe): Boolean =
            isLocalCoreAlive() || rootDaemonProbe.trackedAlive()

        /** True while the non-root VPN child core is alive. */
        fun isLocalCoreAlive(): Boolean = running?.pid?.let(::isVpnProcessAlive) == true

        /** Last non-blank line of `<runtimeHome>/core.log`, read from the tail instead of loading the whole file. */
        fun coreLogTail(context: Context): String? = runCatching {
            val file = context.runtimeHomeDir.resolve(CORE_LOG)
            if (!file.isFile) return@runCatching null
            val length = file.length()
            if (length == 0L) return@runCatching null
            val chunk = ByteArray(minOf(length, CORE_LOG_TAIL_BYTES).toInt())
            RandomAccessFile(file, "r").use { input ->
                input.seek(length - chunk.size)
                input.readFully(chunk)
            }
            chunk.toString(Charsets.UTF_8).lineSequence().lastOrNull { it.isNotBlank() }?.trim()?.take(300)
        }
            .getOrNull()

        /** Full `core.log` (Go already pins log-level=error + boot markers). */
        fun coreDiagnosticLog(context: Context): String = runCatching {
            val file = context.runtimeHomeDir.resolve(CORE_LOG)
            if (!file.exists()) return@runCatching ""
            file.readText().trimEnd()
        }
            .getOrDefault("")

        /**
         * Reattach to a live root daemon after an app restart: probe liveness and republish [current] from the
         * persisted secret without relaunching. Returns the mode, or null (clearing stale state).
         */
        fun reconnectRoot(
            context: Context,
            rootDaemonState: RootDaemonState,
            rootDaemonProbe: RootDaemonProbe,
            requirePassthrough: Boolean,
        ): String? = withLifecycleLock {
            val record = rootDaemonState.load() ?: return@withLifecycleLock null
            when (rootDaemonProbe.identity(record)) {
                null -> {
                    null
                }

                false -> {
                    rootDaemonProbe.discard()
                    null
                }

                true -> {
                    if (requirePassthrough && !record.passthrough) {
                        reapRootDaemonForStop(rootDaemonState, rootDaemonProbe)
                        return@withLifecycleLock null
                    }
                    rootDaemonProbe.commit(record)
                    val httpAddress = record.controllerHttp.ifEmpty { null }
                    current =
                        CoreEndpoint(
                            sock = record.controllerSock.ifEmpty { context.runtimeHomeDir.resolve(SOCK).absolutePath },
                            activeHttp = record.useHttp,
                            secret = record.secret,
                            fileProviders = rootDaemonState.loadFileProviders(),
                            httpAddress = httpAddress,
                        )
                    record.mode
                }
            }
        }

        /** Stop the root daemon and return only after that pid is gone. */
        fun stopRoot(
            rootDaemonState: RootDaemonState,
            rootDaemonProbe: RootDaemonProbe,
        ) = withLifecycleLock { reapRootDaemonForStop(rootDaemonState, rootDaemonProbe) }

        private val lifecycleLock = ReentrantLock()

        internal inline fun <T> withLifecycleLock(body: () -> T): T {
            lifecycleLock.lock()
            try {
                return body()
            } finally {
                lifecycleLock.unlock()
            }
        }

        private fun reapRootDaemonForStop(
            rootDaemonState: RootDaemonState,
            rootDaemonProbe: RootDaemonProbe,
        ) {
            val record = rootDaemonState.load() ?: return
            if (!rootDaemonProbe.reap(record)) {
                error("root core ${record.pid} is still running")
            }
            rootDaemonProbe.discard()
            current = null
        }

        private const val VPN_STOP_GRACE_MS = 2_000L
        private const val VPN_STOP_KILL_WAIT_MS = 500L
        private const val VPN_STOP_POLL_MS = 25L

        private const val ROOT_CONFIG_PIPE = "run.pipe"
        private const val LEGACY_ROOT_CONFIG = "run.yaml"
        private const val ROOT_PIPE_MODE = 384
        private const val FIFO_WRITE_TIMEOUT_MS = 5000L
        private const val SELECTOR_CACHE = "cache.db"

        /** Core stdout/stderr log under [runtimeHomeDir]; launcher redirects both modes here. */
        const val CORE_LOG = "core.log"

        /** Enough of the log tail for the final non-blank line; a diagnostic read must not load the file. */
        private const val CORE_LOG_TAIL_BYTES = 16L * 1024L

        private fun quote(value: String): String = "'" + value.replace("'", "'\\''") + "'"

        /** Controller socket filename under the runtime home dir. Read by the client controller. */
        const val SOCK = "clash.sock"

        @Volatile private var controller: CoreController? = null

        /** Shared local-core controller client (unix socket path fixed, secret from [current]). */
        fun controller(context: Context): CoreApi = sharedController(context)

        /** Persist the resolved root controller channel once readiness probe picks IPC or HTTP. */
        internal fun confirmRootEndpoint(
            rootDaemonState: RootDaemonState,
            rootDaemonProbe: RootDaemonProbe,
        ) {
            val endpoint = current ?: return
            val record = rootDaemonState.load() ?: return
            if (record.useHttp == endpoint.useHttp) return
            rootDaemonProbe.commit(record.copy(useHttp = endpoint.useHttp, secret = endpoint.activeSecret))
        }

        /** Switching through the current setter also invalidates the previous channel's provider cache. */
        internal fun switchControllerChannel() {
            val endpoint = current ?: return
            current = endpoint.copy(activeHttp = !endpoint.useHttp)
        }

        /** Root startup probe: `/configs` answers as soon as the controller listens. */
        internal suspend fun probeController(context: Context) {
            sharedController(context).queryTunnelState()
        }

        /** VPN startup probe: number of groups the loaded config exposes. */
        internal suspend fun probeGroupCount(context: Context): Int = sharedController(context).queryGroupCount()

        private fun sharedController(context: Context): CoreController =
            controller
                ?: CoreController(
                        local =
                            CoreController.Local(
                                socketFactory =
                                    LocalControllerSocketFactory(
                                        endpoint = { current },
                                        defaultSock = context.runtimeHomeDir.resolve(SOCK).absolutePath,
                                    ),
                                baseUrl = { current?.activeBaseUrl ?: "http://localhost" },
                                endpointKey = { current?.activeKey ?: "local" },
                                fileProviders = { current?.fileProviders.orEmpty() },
                                secret = { current?.activeSecret.orEmpty() },
                            )
                    )
                    .also { controller = it }

        private const val TAG = "CoreProcess"
        private const val CHUNK = 32 * 1024

        /** sendmsg and the child's config read share one bounded handoff window. */
        private const val HANDOFF_TIMEOUT_MS = 5_000L
        private const val OWNER_QUERY_BUFFER_SIZE = 4096
        // Mirrors KERNEL_CHANNEL_RPC_HEADER and KERNEL_RPC_OP_* in kernel/abi/kernel_abi.h.
        private const val RPC_HEADER_SIZE = 5
        private const val OP_PROTECT: Byte = 0x01
        private const val OP_OWNER_QUERY: Byte = 0x02
        private const val STATUS_FAILED: Byte = 0x00
        private const val STATUS_OK: Byte = 0x01
        private const val OWNER_POOL_SIZE = 4
        private const val OWNER_QUEUE_CAPACITY = 64
        private const val OWNER_KEEP_ALIVE_SECONDS = 30L
        private val END = byteArrayOf(1)
    }
}
