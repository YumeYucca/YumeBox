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
import com.github.yumeyucca.yumebox.core.runtime.runtimeHomeDir
import com.github.yumeyucca.yumebox.runtime.api.CoreApi
import com.github.yumeyucca.yumebox.runtime.service.profile.fileProviderPaths
import com.github.yumeyucca.yumebox.runtime.service.util.SocketOwnerResolver
import com.github.yumeyucca.yumebox.runtime.service.util.awaitProcessGone
import com.github.yumeyucca.yumebox.runtime.transport.CoreController
import com.topjohnwu.superuser.Shell
import java.io.File
import java.io.FileInputStream
import java.io.FileOutputStream
import java.io.RandomAccessFile
import java.net.InetAddress
import java.net.InetSocketAddress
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
import timber.log.Timber

/** The running core's UNIX REST controller: socket path + bearer secret. */
data class CoreEndpoint(
    val sock: String,
    val secret: String,
    val fileProviders: Map<String, String> = emptyMap(),
)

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
class CoreProcess(private val context: Context) {
    @Volatile private var ownerChannel: Channel? = null
    @Volatile private var ownerExecutor: ExecutorService? = null

    /**
     * Reap any live core, then open the tun, then fork. The tun is created inside the lifecycle lock so a root daemon
     * and this VPN cannot hold a tunnel at the same time.
     */
    fun startVpn(
        config: String,
        stack: String,
        openTunnel: () -> VpnTunnel,
    ): CoreEndpoint = withLifecycleLock {
        reapBeforeLaunch()
        val tunnel = openTunnel()
        launchVpn(tunnel.fd, tunnel.gateway, tunnel.dns, config, stack)
    }

    private fun launchVpn(
        tunFd: Int,
        gateway: String,
        dns: String,
        config: String,
        stack: String,
    ): CoreEndpoint {
        try {
            val home = prepareHome(clearCoreLog = true)
            val sock = File(home, SOCK).absolutePath
            // The profile's own `secret:` is the only bearer; it stays out of argv either way.
            val secret = controllerSecretFromConfig(config)

            val args =
                arrayOf(
                    "--home",
                    home.absolutePath,
                    "--controller",
                    sock,
                    "--gateway",
                    gateway,
                    "--dns",
                    dns,
                    "--stack",
                    stack,
                    "--mode",
                    "vpn",
                    "--sdk",
                    Build.VERSION.SDK_INT.toString(),
                )
            Timber.tag(TAG).i("launch core, tunFd=%d", tunFd)
            val proc = spawn(home, args)
            running = proc

            // Stream config over the socketpair (in memory), then the TUN fd as a terminating
            // SCM_RIGHTS message. The core dups the fd; the app closes its own copy in finally.
            val handoff = runCatching {
                val channel = Channel(proc.channelFd)
                // sendmsg is blocking and the lifecycle lock is held: a child that never drains the
                // socket must not hang start/stop forever. Bound the write, then kill the child and
                // shut the channel down so the writer thread can return.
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

            return CoreEndpoint(sock, secret, fileProviderPaths(config, home)).also { current = it }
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
                        // VpnService.protect talks directly to netd's fwmarkd socket: handle inline
                        // with zero heap allocation, zero thread hop, and no queued-fd leak window.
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

                        // ConnectivityManager / PackageManager queries cross Binder into system_server:
                        // offload to the bounded pool so slow owner lookups never stall protect().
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
            // A refused/failed protect is one RPC failure, not a reason to tear down the owner loop: the core would
            // lose protection for every later socket. Reply failed and keep serving.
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
        // [4B reqId][1B op][1B proto][1B srcLen][srcIP][2B srcPort][1B dstLen][dstIP][2B dstPort]
        if (length < 13) return null
        val protocol = buffer[5].toInt() and 0xFF
        var offset = 6

        val srcLen = buffer[offset++].toInt() and 0xFF
        if ((srcLen != 4 && srcLen != 16) || offset + srcLen + 3 > length) return null
        val srcIp = InetAddress.getByAddress(buffer.copyOfRange(offset, offset + srcLen))
        offset += srcLen
        val srcPort = ((buffer[offset++].toInt() and 0xFF) shl 8) or (buffer[offset++].toInt() and 0xFF)

        val dstLen = buffer[offset++].toInt() and 0xFF
        // ConnectivityManager.getConnectionOwnerUid requires identical address families and non-zero ports.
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
     * socket ([reconnectRoot]). [mode] = "tun" or "ebpf".
     */
    fun startRoot(
        mode: String,
        config: String,
    ): CoreEndpoint = withLifecycleLock {
        reapBeforeLaunch()
        launchRoot(mode, config)
    }

    private fun launchRoot(
        mode: String,
        config: String,
    ): CoreEndpoint {
        val home = prepareHome(clearCoreLog = false)
        val sock = File(home, SOCK).absolutePath
        val secret = controllerSecretFromConfig(config)

        // A detached `su` daemon can't inherit the config socketpair the VPN core streams over, so
        // hand the compiled config (proxy secrets) through a named pipe instead of a file: the core
        // reads it once via --config and nothing is ever written to disk — the same
        // no-plaintext-at-rest posture as VPN. Drop any legacy plaintext run.yaml an older build
        // left behind.
        File(home, LEGACY_ROOT_CONFIG).delete()
        val fifo = File(home, ROOT_CONFIG_PIPE).apply { delete() }
        Os.mkfifo(fifo.absolutePath, ROOT_PIPE_MODE)

        val shell = CoreArtifacts.shell(context).absolutePath
        val coreLibrary = CoreArtifacts.library(context).absolutePath
        val logFile = File(home, CORE_LOG).absolutePath
        val command =
            "exec ${quote(shell)} ${CoreArtifacts.LIBRARY_OPTION} ${quote(coreLibrary)} " +
                "--mode $mode --home ${quote(home.absolutePath)} " +
                "--sdk ${Build.VERSION.SDK_INT} " +
                "--controller ${quote(sock)} " +
                "--config ${quote(fifo.absolutePath)} " +
                "</dev/null >${quote(logFile)} 2>&1 & echo \$!"

        Timber.tag(TAG).i("launch root core, mode=%s", mode)
        val result = Shell.cmd(command).exec()
        val pid = result.out.asSequence().mapNotNull { it.trim().toIntOrNull() }.firstOrNull()
        if (!(result.isSuccess && pid != null && pid > 0)) {
            fifo.delete()
            error("root core launch failed (success=${result.isSuccess} out=${result.out})")
        }

        // Feed the config into the pipe; the core's ReadFile blocks until we open+write. Run it on
        // a daemon thread with a timeout so a core that died on launch (no reader) can't block the
        // caller forever; then unlink the pipe node (it holds nothing at rest either way).
        val writer = Thread {
            runCatching {
                FileOutputStream(fifo).use { it.write(config.toByteArray(Charsets.UTF_8)) }
            }
                .onFailure { Timber.tag(TAG).w(it, "root config pipe write failed") }
        }
            .apply {
                isDaemon = true
                start()
            }
        writer.join(FIFO_WRITE_TIMEOUT_MS)
        if (writer.isAlive) {
            // The daemon never opened the pipe. Kill it before opening the read end: consuming the config while a live
            // reader could still arrive would unlink the FIFO under it and strand the daemon on a dead inode.
            Timber.tag(TAG).w("root config handoff timed out; killing pid %d", pid)
            runCatching { Shell.cmd("kill -KILL $pid").exec() }
            try {
                FileInputStream(fifo).use { it.readBytes() }
            } catch (_: Throwable) {}
            fifo.delete()
            error("root core config handoff timed out; pid $pid did not read its config")
        }
        fifo.delete()

        val record =
            RootDaemonState.Record(
                pid = pid,
                secret = secret,
                mode = mode,
                startTimeTicks = RootDaemonProbe.startTimeTicks(pid) ?: 0L,
                launchedAt = System.currentTimeMillis(),
            )
        val paths = fileProviderPaths(config, home)
        RootDaemonState.saveFileProviders(paths)
        RootDaemonProbe.commit(record)
        Timber.tag(TAG).i("root core launched, pid=%d mode=%s", pid, mode)
        return CoreEndpoint(sock, secret, paths).also { current = it }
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

            // The app owns the parent directory, so it can replace a stale root-owned cache even
            // when root access has since been revoked. This only discards an inaccessible cache.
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
        val bundled = CoreArtifacts.shell(context).absolutePath
        val launchArgs = CoreArtifacts.arguments(context, args)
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
        val src = CoreArtifacts.shell(context)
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
                // All local profiles share the same socket, but never their upload destinations.
                controller?.invalidateProviderList()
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
        internal fun realCoreReserved(): Boolean = isLocalCoreAlive() || RootDaemonProbe.trackedAlive()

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
        fun reconnectRoot(context: Context): String? = withLifecycleLock {
            val record = RootDaemonState.load() ?: return@withLifecycleLock null
            when (RootDaemonProbe.identity(record)) {
                null -> {
                    null
                }

                false -> {
                    RootDaemonProbe.discard()
                    null
                }

                true -> {
                    RootDaemonProbe.commit(record)
                    current =
                        CoreEndpoint(
                            context.runtimeHomeDir.resolve(SOCK).absolutePath,
                            record.secret,
                            RootDaemonState.loadFileProviders(),
                        )
                    record.mode
                }
            }
        }

        /** Stop the root daemon and return only after that pid is gone. */
        fun stopRoot() = withLifecycleLock { reapRootDaemon() }

        private val lifecycleLock = ReentrantLock()

        internal inline fun <T> withLifecycleLock(body: () -> T): T {
            lifecycleLock.lock()
            try {
                return body()
            } finally {
                lifecycleLock.unlock()
            }
        }

        private fun reapRootDaemon() {
            val record = RootDaemonState.load() ?: return
            if (!RootDaemonProbe.reap(record)) {
                error("root core ${record.pid} is still running")
            }
            RootDaemonProbe.discard()
            current = null
        }

        private const val VPN_STOP_GRACE_MS = 2_000L
        private const val VPN_STOP_KILL_WAIT_MS = 500L
        private const val VPN_STOP_POLL_MS = 25L

        // Config is delivered over this named pipe (never persisted); LEGACY_ROOT_CONFIG is the old
        // plaintext file, deleted on launch. 0600 = owner-only (app creates it, root reads it).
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
                                socketFactory = UnixSocketFactory(context.runtimeHomeDir.resolve(SOCK).absolutePath),
                                fileProviders = { current?.fileProviders.orEmpty() },
                                secret = { current?.secret.orEmpty() },
                            )
                    )
                    .also { controller = it }

        private const val TAG = "CoreProcess"
        private const val CHUNK = 32 * 1024

        /** sendmsg and the child's config read share one bounded handoff window. */
        private const val HANDOFF_TIMEOUT_MS = 5_000L
        private const val OWNER_QUERY_BUFFER_SIZE = 4096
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
