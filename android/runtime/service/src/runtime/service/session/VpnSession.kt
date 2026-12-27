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

import android.net.VpnService
import android.os.SystemClock
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.runtime.api.RuntimeComponents
import com.github.yumeyucca.yumebox.runtime.api.appContextOrSelf
import com.github.yumeyucca.yumebox.runtime.service.core.CoreArtifacts
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonProbe
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonState
import com.github.yumeyucca.yumebox.runtime.service.log.RuntimeLog
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileConfigTester
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * The VPN data plane of one `TunService` instance. Compile and validate the profile before launch, then probe
 * the controller. Callers serialize all calls.
 */
internal class VpnSession(
    service: VpnService,
    settings: NetworkSettingsStore,
    artifacts: CoreArtifacts,
    components: RuntimeComponents,
    rootDaemonState: RootDaemonState,
    rootDaemonProbe: RootDaemonProbe,
) {
    private val context = service.appContextOrSelf
    private val pipeline = CompiledConfigPipeline(context)
    private val configTester = ProfileConfigTester(artifacts)
    private val transport = VpnTunTransport(service, settings, artifacts, components, rootDaemonState, rootDaemonProbe)
    private val log = RuntimeLog.writer(context, RuntimeLog.Source.LocalTun)

    @Volatile private var loaded: LoadedRuntime? = null

    val loadedConfig: ProfileRuntimeConfig?
        get() = loaded?.let { ProfileRuntimeConfig(it.spec.profileUuid, it.config.yaml) }

    val isPassthrough: Boolean
        get() = loaded?.spec?.passthrough == true

    suspend fun start(spec: RuntimeSpec) {
        val startedAt = SystemClock.elapsedRealtime()
        log.i(RuntimeLog.Type.Session, "start begin profile=${spec.profileName}")
        val runtime = compileVpn(spec)
        log.i(RuntimeLog.Type.Session, "compiled elapsedMs=${elapsedSince(startedAt)}")
        launch(runtime)
        log.i(RuntimeLog.Type.Session, "success: started elapsedMs=${elapsedSince(startedAt)}")
    }

    private suspend fun compileVpn(spec: RuntimeSpec): LoadedRuntime {
        val config = RuntimeProfile(pipeline.compile(spec).finalYaml)
        config.fields.listeners.forEach {
            when (it.type) {
                "tun" -> error("VPN already owns the TUN device; remove the named TUN listener")
                "ebpf" -> error("An eBPF listener requires eBPF mode")
            }
        }
        val bytes =
            withContext(Dispatchers.IO) {
                config.launchBytes(spec.profileDir, spec.passthrough).also { payload ->
                    configTester.validateRuntimeConfigOrThrow(context, payload, sensitive = spec.ageSecretKey != null)
                }
            }
        return LoadedRuntime(spec, config, bytes)
    }

    /**
     * Swaps the running config. [ReloadRejectedException] reports a rejection that left the previous config serving
     * because it satisfies the new override policy.
     */
    suspend fun reload(spec: RuntimeSpec) {
        val previous = checkNotNull(loaded) { "runtime not started" }
        log.i(RuntimeLog.Type.Reload, "begin profile=${spec.profileName}")
        val runtime =
            try {
                compileVpn(spec)
            } catch (error: CancellationException) {
                throw error
            } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
                log.e(RuntimeLog.Type.Reload, "rejected; previous config still running", error)
                throw ReloadRejectedException(previous.spec, error)
            }
        if (spec.passthrough && !previous.spec.passthrough) {
            withContext(Dispatchers.IO) { transport.stop() }
            loaded = null
            return launch(runtime)
        }
        try {
            launch(runtime)
        } catch (error: CancellationException) {
            throw error
        } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
            log.e(RuntimeLog.Type.Reload, "rejected; restoring previous config", error)
            launch(previous)
            throw ReloadRejectedException(previous.spec, error)
        }
        log.i(RuntimeLog.Type.Reload, "success profile=${spec.profileName}")
    }

    /** Blocking: returns after the child core has exited. */
    fun stop() {
        loaded = null
        runCatching { transport.stop() }.onFailure { error -> log.e(RuntimeLog.Type.Session, "stop failed", error) }
    }

    private suspend fun launch(runtime: LoadedRuntime) {
        withContext(Dispatchers.IO) { transport.start(runtime) }
        loaded = runtime
        awaitReady(runtime)
    }

    private suspend fun awaitReady(runtime: LoadedRuntime) {
        val expectedGroups by lazy {
            runtime.config.fields.groups.mapNotNull { it.name?.content?.trim()?.takeIf(String::isNotEmpty) }
        }
        var controllerAnswered = false
        ControllerReadiness.await(
            ensureAlive = {
                if (!CoreProcess.isLocalCoreAlive()) {
                    error("core process exited before controller became ready" + coreTailSuffix())
                }
            },
            probe = {
                val groups = CoreProcess.probeGroupCount(context)
                controllerAnswered = true
                groups > 0 || expectedGroups.isEmpty()
            },
            onTimeout = { lastError ->
                val detail =
                    if (controllerAnswered) {
                        "runtime loaded but exposed 0 proxy groups; " +
                            "expected=${expectedGroups.size} sample=${expectedGroups.take(5)}"
                    } else {
                        "core controller unavailable during startup" + (lastError?.message?.let { ": $it" }.orEmpty())
                    }
                log.w(RuntimeLog.Type.Verify, detail)
                throw IllegalStateException(detail + coreTailSuffix(), lastError)
            },
        )
        log.i(RuntimeLog.Type.Verify, "success: controller ready")
    }

    private fun coreTailSuffix(): String = CoreProcess.coreLogTail(context)?.let { " ($it)" }.orEmpty()

    private fun elapsedSince(startedAt: Long): Long = SystemClock.elapsedRealtime() - startedAt
}

/** The new config failed; [restored] is still serving. */
internal class ReloadRejectedException(val restored: RuntimeSpec, cause: Throwable) :
    IllegalStateException(cause.message ?: "reload rejected", cause)
