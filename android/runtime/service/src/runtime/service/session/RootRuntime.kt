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

package com.github.yumeyucca.yumebox.runtime.service.session

import android.content.Context
import android.os.SystemClock
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.model.TunConfig
import com.github.yumeyucca.yumebox.core.runtime.StartupTaskCoordinator
import com.github.yumeyucca.yumebox.core.util.PersistedJson
import com.github.yumeyucca.yumebox.core.util.YamlCodec
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.runtime.service.core.CoreArtifacts
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonProbe
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonState
import com.github.yumeyucca.yumebox.runtime.service.log.RuntimeLog
import com.github.yumeyucca.yumebox.runtime.service.root.RootAccessSupport
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.withContext

/**
 * Compiles the active profile for a root [RunMode.Tun] / [RunMode.Ebpf] daemon and swaps it in. The daemon that is
 * already serving keeps serving through the compile; [CoreProcess.startRoot] reaps it under the lifecycle lock right
 * before the new exec.
 */
class RootRuntime(
    private val kernelManager: KernelManager,
    private val settings: NetworkSettingsStore,
    private val specFactory: SessionRuntimeSpecFactory,
    private val artifacts: CoreArtifacts,
    private val startupTaskCoordinator: StartupTaskCoordinator,
    private val rootDaemonState: RootDaemonState,
    private val rootDaemonProbe: RootDaemonProbe,
) {
    /**
     * On failure the daemon this call launched is reaped again, so afterwards [RootDaemonProbe.trackedAlive] tells
     * whether the previous daemon still serves.
     */
    suspend fun start(context: Context, mode: RunMode): ProfileRuntimeConfig {
        require(mode == RunMode.Tun || mode == RunMode.Ebpf) { "RootRuntime handles root modes only, got $mode" }
        val log = RuntimeLog.writer(context, mode)
        log.beginSession(RuntimeLog.Type.Launcher, "root start mode=${mode.name}")
        val previousPid = rootDaemonState.load()?.pid
        try {
            withContext(Dispatchers.IO) {
                RootAccessSupport.require()
                if (mode == RunMode.Tun) {
                    val runtime = kernelManager.activeKernelRuntime(context)
                    check(runtime == "mihomo") { "Root Tun mode requires a mihomo kernel; active runtime is $runtime" }
                }
                if (mode == RunMode.Ebpf) {
                    check(kernelManager.isEbpfKernelActive(context)) {
                        "eBPF mode requires an active kernel with the ebpf capability"
                    }
                }
            }
            startupTaskCoordinator.awaitWarmup()
            val spec = withContext(Dispatchers.IO) { specFactory.createActiveSpec() }
            log.i(
                RuntimeLog.Type.Launcher,
                "profile=${spec.profileName} overrides=${spec.overrideSpecs.size}",
            )
            val config = CompiledConfigPipeline(context).compile(spec).finalYaml
            log.i(RuntimeLog.Type.Launcher, "compiled")
            withContext(Dispatchers.IO) {
                val managedTun =
                    if (mode == RunMode.Tun && !spec.passthrough && settings.managedTun.value) {
                        PersistedJson.encodeToString(TunConfig.serializer(), specFactory.managedTunConfig())
                    } else null
                validateRootMode(config, mode, managedTun != null)
                CoreProcess(context, artifacts, rootDaemonState, rootDaemonProbe)
                    .startRoot(
                        mode.coreArg,
                        config,
                        profileUuid = spec.profileUuid,
                        managedTun = managedTun,
                        controlChannel = settings.controlChannel.value,
                        passthrough = spec.passthrough,
                    )
            }
            awaitReady(context)
            withContext(Dispatchers.IO) { CoreProcess.confirmRootEndpoint(rootDaemonState, rootDaemonProbe) }
            log.i(RuntimeLog.Type.Launcher, "success: root daemon running mode=${mode.name}")
            return ProfileRuntimeConfig(spec.profileUuid, config)
        } catch (error: Throwable) {
            withContext(NonCancellable + Dispatchers.IO) {
                if (rootDaemonState.load()?.pid != previousPid) {
                    try {
                        CoreProcess.stopRoot(rootDaemonState, rootDaemonProbe)
                    } catch (_: Throwable) {}
                }
            }
            if (error !is CancellationException) {
                log.e(RuntimeLog.Type.Launcher, "root start failed", error)
            }
            throw error
        }
    }

    /** Reject incompatible entry points before replacing the serving daemon. */
    private fun validateRootMode(config: String, mode: RunMode, managed: Boolean) {
        val root = YamlCodec.loadMap(config)
        val types = (root["listeners"] as? List<*>)?.mapNotNull { (it as? Map<*, *>)?.get("type") }.orEmpty()
        val tun = (root["tun"] as? Map<*, *>)?.get("enable") == true || "tun" in types
        if (mode == RunMode.Ebpf) {
            require(!tun) { "eBPF conflicts with an active TUN; disable the profile's TUN first" }
            require("ebpf" in types) { "eBPF requires a listener of type ebpf in the profile or an enabled override" }
        } else {
            require("ebpf" !in types) { "Root Tun conflicts with an eBPF listener" }
            require(!managed || "tun" !in types) { "Managed Root Tun conflicts with a named TUN listener" }
            require(managed || tun) { "Enable tun in the profile or select app-managed Root Tun" }
        }
    }

    private suspend fun awaitReady(context: Context) {
        var nextLivenessCheckAt = 0L
        ControllerReadiness.await(
            ensureAlive = {
                val now = SystemClock.elapsedRealtime()
                if (now >= nextLivenessCheckAt) {
                    nextLivenessCheckAt = now + LIVENESS_INTERVAL_MS
                    if (!rootDaemonProbe.trackedAlive()) {
                        error(CoreProcess.coreLogTail(context) ?: "root core exited during startup")
                    }
                }
            },
            probe = {
                CoreProcess.probeController(context)
                true
            },
            onTimeout = { lastError ->
                val tail = CoreProcess.coreLogTail(context)
                throw IllegalStateException(
                    "root core controller unavailable: " +
                        (lastError?.message ?: "startup timed out") +
                        (tail?.let { " ($it)" }.orEmpty()),
                    lastError,
                )
            },
        )
    }

    private val LIVENESS_INTERVAL_MS = 300L
}
