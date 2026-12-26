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

package com.github.yumeyucca.yumebox.runtime.service.core

import android.content.Context
import com.github.yumeyucca.yumebox.core.bridge.Channel
import com.github.yumeyucca.yumebox.core.bridge.NativeProcess
import com.github.yumeyucca.yumebox.core.model.ControlChannel
import com.github.yumeyucca.yumebox.core.model.ProxyGroup
import com.github.yumeyucca.yumebox.core.runtime.runtimeHomeDir
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.service.session.RuntimeProfile
import com.github.yumeyucca.yumebox.runtime.service.util.awaitProcessGone
import com.github.yumeyucca.yumebox.runtime.transport.CoreController
import java.io.File
import timber.log.Timber

/**
 * Owns the inspect-only core child. It does not share the root record, the VPN endpoint, or the socket-owner channel. A
 * real core launch reaps this child, and this child does not fork while that core is alive.
 */
class PreviewCoreProcess(
    private val context: Context,
    private val artifacts: CoreArtifacts,
    private val rootDaemonProbe: RootDaemonProbe,
) {
    private var process: NativeProcess? = null
    private var controller: CoreController? = null
    private var endpoint: CoreEndpoint? = null

    fun start(
        config: RuntimeProfile,
        profileDir: String,
        controlChannel: ControlChannel = ControlChannel.IpcFirst,
    ): Unit = CoreProcess.withLifecycleLock {
        synchronized(gate) {
            if (CoreProcess.realCoreReserved(rootDaemonProbe)) {
                error("preview refused while a runtime core is active")
            }
            stopLocked()
            val home = context.runtimeHomeDir.apply { mkdirs() }
            val workdir = File(home, PREVIEW_WORKDIR).apply { mkdirs() }
            val sockFile = File(home, SOCK).apply { delete() }
            val plan =
                prepareControllerPlan(
                    sockFile = sockFile,
                    config = config.fields,
                    channel = controlChannel,
                    shellAbi = artifacts.activeKernelShellAbi(context),
                    owner = RuntimeOwner.Preview,
                )
            val args =
                arrayOf(
                    "--home",
                    home.absolutePath,
                    *plan.args.toTypedArray(),
                    *artifacts.hostArguments(context, profileDir, config.yaml, preview = true),
                    "--mode",
                    "preview",
                )
            val proc = spawn(home, workdir, args)
            try {
                Channel(proc.channelFd).use { channel ->
                    val bytes = config.yaml.toByteArray(Charsets.UTF_8)
                    var offset = 0
                    while (offset < bytes.size) {
                        val length = minOf(CHUNK, bytes.size - offset)
                        channel.writeMessage(bytes, offset, length)
                        offset += length
                    }
                }
            } catch (error: Throwable) {
                try {
                    proc.kill()
                } catch (_: Throwable) {}
                waitUntilExited(proc.pid, PREVIEW_STOP_GRACE_MS)
                throw IllegalStateException("preview config handoff failed", error)
            }
            process = proc
            active = this
            endpoint = plan.endpoint
            controller =
                CoreController(
                    local =
                        CoreController.Local(
                            socketFactory = LocalControllerSocketFactory({ endpoint }, sockFile.absolutePath),
                            baseUrl = { endpoint?.activeBaseUrl ?: "http://localhost" },
                            endpointKey = { endpoint?.activeKey ?: "local" },
                            secret = { endpoint?.activeSecret.orEmpty() },
                        )
                )
            Timber.tag(TAG).i("preview core launched, pid=%d", proc.pid)
        }
    }

    fun stop() {
        synchronized(gate) { stopLocked() }
    }

    private fun stopLocked() {
        if (active === this) active = null
        val previous = process
        process = null
        endpoint = null
        controller?.close()
        controller = null
        if (previous != null) {
            reap(previous)
        }
    }

    fun isAlive(): Boolean =
        synchronized(gate) {
            val pid = process?.pid ?: return@synchronized false
            File("/proc/$pid").exists()
        }

    fun controller(): CoreController = synchronized(gate) { checkNotNull(controller) { "Preview core is not running" } }

    suspend fun probeAllProxyGroups(): List<ProxyGroup> = controller().queryAllProxyGroups()

    private fun spawn(
        home: File,
        workdir: File,
        args: Array<String>,
    ): NativeProcess {
        val launchArgs = artifacts.previewArguments(context, args)
        return try {
            NativeProcess.start(artifacts.previewShell(context).absolutePath, launchArgs, workdir.absolutePath)
        } catch (error: Throwable) {
            Timber.tag(TAG).w(error, "preview exec from nativeLibraryDir failed; retrying extracted copy")
            NativeProcess.start(extractBin().absolutePath, launchArgs, workdir.absolutePath)
        }
    }

    private fun extractBin(): File {
        val source = artifacts.previewShell(context)
        val target = File(context.filesDir, "bin/preview")
        target.parentFile?.mkdirs()
        if (!target.exists() || target.length() != source.length()) {
            source.copyTo(target, overwrite = true)
        }
        target.setReadable(true, false)
        target.setExecutable(true, false)
        return target
    }

    companion object {
        const val TAG = "PreviewCoreProcess"
        const val SOCK = "preview.sock"
        const val PREVIEW_WORKDIR = "preview"
        const val CHUNK = 32 * 1024
        const val PREVIEW_STOP_GRACE_MS = 300L
        const val PREVIEW_STOP_KILL_WAIT_MS = 200L
        const val PREVIEW_STOP_POLL_MS = 25L

        private val gate = Any()
        private var active: PreviewCoreProcess? = null

        internal fun stopActive() {
            synchronized(gate) { active?.stopLocked() }
        }

        private fun reap(process: NativeProcess) {
            try {
                process.terminate()
            } catch (_: Throwable) {}
            if (waitUntilExited(process.pid, PREVIEW_STOP_GRACE_MS)) return
            try {
                process.kill()
            } catch (_: Throwable) {}
            waitUntilExited(process.pid, PREVIEW_STOP_KILL_WAIT_MS)
        }

        private fun waitUntilExited(
            pid: Int,
            timeoutMs: Long,
        ): Boolean = awaitProcessGone(timeoutMs, PREVIEW_STOP_POLL_MS) { File("/proc/$pid").exists() }
    }
}
