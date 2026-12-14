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

package com.github.yumeyucca.yumebox.runtime.client.session

import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.util.PollingTimerSpecs
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.core.util.enumByNameOrNull
import com.github.yumeyucca.yumebox.runtime.api.PausedLocalRuntime
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.api.RuntimePhase
import com.github.yumeyucca.yumebox.runtime.api.RuntimeRoute
import com.github.yumeyucca.yumebox.runtime.api.RuntimeSnapshot
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import timber.log.Timber

/**
 * Probe / attach / fallback for external-controller mode. The wanted preference stays on the store; this object owns
 * the live takeover so [RuntimeSession] does not grow a second lifecycle.
 */
internal class RuntimeRemoteSwitch(
    private val deps: RuntimeSessionDeps,
    private val operationMutex: Mutex,
    private val snapshot: () -> RuntimeSnapshot,
    private val publishRemoteRunning: () -> Unit,
    private val reconcile: suspend () -> Unit,
    private val startLocal: suspend (RunMode) -> Unit,
    private val startTrafficPolling: () -> Unit,
    private val stopTrafficPolling: () -> Unit,
    private val connectBackend: suspend () -> Unit,
) {
    private val scope = deps.scope
    private val store = deps.preferences
    private val control = deps.control
    private val probe: suspend () -> Boolean = { deps.gateway.probeRemoteController() }
    private val mutex = Mutex()
    private var probeJob: Job? = null
    private var refreshJob: Job? = null

    /** Consecutive unreachable probes while a remote session is held. One miss must not restart the local runtime. */
    private var unreachableStreak = 0

    fun apply() {
        scope.launch { mutex.withLock { applyLocked() } }
    }

    private suspend fun applyLocked() {
        if (!store.isRemoteControllerWanted()) {
            detachIfHolding()
            stopWatch()
            return
        }
        startWatch()
        checkRemote(refresh = true)
    }

    private suspend fun applyRemoteResult(
        reachable: Boolean,
        backend: RemoteBackend?,
        refresh: Boolean,
    ) {
        if (!store.isRemoteControllerWanted()) {
            detachIfHolding()
            return
        }
        // A setting change queues another apply; never attach using the previous target's reply.
        if (store.activeRemoteBackend() != backend) return
        if (reachable && backend != null) {
            unreachableStreak = 0
            attach(refresh)
            return
        }
        if (!isHolding()) return
        unreachableStreak += 1
        if (unreachableStreak < DETACH_AFTER_MISSES) return
        unreachableStreak = 0
        detachIfHolding()
    }

    private suspend fun checkRemote(refresh: Boolean) {
        val backend = store.activeRemoteBackend()
        val reachable = RemoteControllerProbe.isReachable(probe)
        applyRemoteResult(reachable, backend, refresh)
    }

    private fun startWatch() {
        if (probeJob?.isActive == true) return
        probeJob = scope.launch {
            PollingTimers.ticks(PollingTimerSpecs.RemoteControllerProbe).conflate().collect {
                // The probe is a network round trip; holding the state mutex across it would queue every apply().
                val backend = store.activeRemoteBackend()
                val reachable =
                    if (store.isRemoteControllerWanted()) RemoteControllerProbe.isReachable(probe) else false
                mutex.withLock {
                    runCatching { applyRemoteResult(reachable, backend, refresh = false) }
                        .onFailure { error ->
                            if (error is CancellationException) throw error
                            Timber.w(error, "Controller watchdog apply failed")
                        }
                }
            }
        }
    }

    private fun stopWatch() {
        probeJob?.cancel()
        probeJob = null
    }

    private fun isWatchingRemote(): Boolean {
        val current = snapshot()
        return current.owner == RuntimeOwner.RemoteController && current.phase == RuntimePhase.Running
    }

    private suspend fun attach(refresh: Boolean) {
        if (deps.route() == RuntimeRoute.Remote && isWatchingRemote() && !refresh) return
        refreshJob?.cancel()
        val attached = operationMutex.withLock {
            if (!isWatchingRemote()) {
                if (!pauseLocalIfRunning()) return@withLock false
                store.setControllerAttached(true)
                publishRemoteRunning()
            } else {
                store.setControllerAttached(true)
            }
            true
        }
        if (!attached) return
        // Node/traffic refreshes may wait on slow HTTP requests. They must never hold the watchdog.
        refreshJob = scope.launch {
            runCatching {
                connectBackend()
                // A detach can land while this refresh was waiting on the network; starting polling
                // afterwards would leave a remote poll loop behind the local runtime.
                if (!store.controllerAttached.value) return@launch
                startTrafficPolling()
                if (!store.controllerAttached.value) {
                    stopTrafficPolling()
                    return@launch
                }
                deps.onAfterRunning()
            }
                .onFailure { error ->
                    if (error is CancellationException) throw error
                    Timber.d(error, "Remote controller backend refresh skipped")
                }
        }
    }

    private fun isHolding(): Boolean =
        store.controllerAttached.value || snapshot().owner == RuntimeOwner.RemoteController

    private suspend fun detachIfHolding() {
        if (isHolding()) detach()
    }

    private suspend fun detach() {
        refreshJob?.cancel()
        refreshJob = null
        stopTrafficPolling()
        val paused = store.takePausedLocal()
        val pausedMode = paused?.resumableMode()
        if (pausedMode == null) {
            store.setControllerAttached(false)
            if (snapshot().owner == RuntimeOwner.RemoteController) {
                reconcile()
            }
            refreshJob = scope.launch {
                if (snapshot().phase == RuntimePhase.Running) {
                    deps.onAfterRunning()
                } else {
                    deps.onAfterIdle()
                }
            }
            return
        }
        Timber.i("Controller fallback: resuming local runtime owner=${paused.ownerName} mode=$pausedMode")
        // Start straight from the remote snapshot: publishing an Idle transition first would wake
        // the preview process and then immediately tear it down for the local start.
        runCatching { startLocal(pausedMode) }
            .onSuccess {
                // The core is up. Clear the attach flag last so the route stays Remote (and the
                // preview stays stopped) for the whole start, then re-project local ownership.
                store.setControllerAttached(false)
                reconcile()
            }
            .onFailure { error ->
                store.setControllerAttached(false)
                if (error is CancellationException) throw error
                Timber.w(error, "Failed to resume local runtime after controller fallback")
                reconcile()
            }
    }

    private suspend fun pauseLocalIfRunning(): Boolean = runCatching {
        val state = control.state.value
        val owner = state.owner
        // A Failed state can still own a live core when teardown failed; stopping it is the
        // only way to guarantee the remote controller is not racing a local tunnel.
        if (owner != RuntimeOwner.VpnService && owner != RuntimeOwner.RootDaemon) {
            store.takePausedLocal()
            return@runCatching true
        }
        val mode = state.mode ?: deps.preferences.runMode.value
        if (state.active) {
            store.rememberPausedLocal(owner.name, mode.name)
        } else {
            // A failed/stopping local runtime is stopped but not resumed when the controller
            // later detaches: it was not serving when the switch happened.
            store.takePausedLocal()
        }
        Timber.i("Controller switch: pausing local runtime owner=$owner mode=$mode")
        control.stop()
        stopTrafficPolling()
        true
    }
        .getOrElse { error ->
            if (error is CancellationException) throw error
            // The local core is still serving; do not remember it as a remote-controlled pause.
            store.takePausedLocal()
            Timber.w(error, "Failed to pause local runtime on controller switch")
            false
        }

    /** Only a paused local core (VPN or root) is resumed. */
    private fun PausedLocalRuntime.resumableMode(): RunMode? {
        val owner = enumByNameOrNull<RuntimeOwner>(ownerName)
        if (owner != RuntimeOwner.VpnService && owner != RuntimeOwner.RootDaemon) return null
        return enumByNameOrNull<RunMode>(modeName)
    }

    private companion object {
        /** About a few seconds of continuous probe failure before the local runtime is resumed. */
        const val DETACH_AFTER_MISSES = 4
    }
}
