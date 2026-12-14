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

import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.runtime.api.AppVisibilityTracker
import com.github.yumeyucca.yumebox.runtime.api.Profile
import com.github.yumeyucca.yumebox.runtime.api.RuntimeCoreGateway
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.api.RuntimePhase
import com.github.yumeyucca.yumebox.runtime.api.RuntimeRoute
import com.github.yumeyucca.yumebox.runtime.api.RuntimeSnapshot
import com.github.yumeyucca.yumebox.runtime.api.RuntimeStartSource
import com.github.yumeyucca.yumebox.runtime.api.RuntimeState
import com.github.yumeyucca.yumebox.runtime.api.appContextOrSelf
import com.github.yumeyucca.yumebox.runtime.client.ProxyGroupSyncPriority
import com.github.yumeyucca.yumebox.runtime.client.RuntimeStartRequest
import com.github.yumeyucca.yumebox.runtime.client.RuntimeStateMapper
import com.github.yumeyucca.yumebox.runtime.client.RuntimeStopRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import timber.log.Timber

/**
 * UI-side view of the runtime: mirrors [RuntimeSessionDeps.control] into a [RuntimeSnapshot] enriched with profile /
 * group / traffic readiness, and drives payload refreshes and traffic polling. Lifecycle decisions stay in the control;
 * remote-controller takeover lives in [RuntimeRemoteSwitch].
 */
internal class RuntimeSession(private val deps: RuntimeSessionDeps) {
    private val scope = deps.scope
    private val control = deps.control
    private val gateway = deps.gateway
    private val preferences = deps.preferences

    private companion object {
        const val TRAFFIC_TOTAL_POLL_TICKS = 10
    }

    private val appContext = deps.context.appContextOrSelf

    /** Serializes snapshot publication between the local state mirror and the remote switch. */
    private val operationMutex = Mutex()
    private var generationCounter = 0L

    /** Local-state generation whose payload refresh already ran. */
    private var refreshedGeneration = -1L

    private val _runtimeSnapshot = MutableStateFlow(RuntimeStateMapper.idleSnapshot(preferences.runMode.value))
    val runtimeSnapshot: StateFlow<RuntimeSnapshot> = _runtimeSnapshot.asStateFlow()

    private val _currentProfile = MutableStateFlow<Profile?>(null)
    val currentProfile: StateFlow<Profile?> = _currentProfile.asStateFlow()

    private val _trafficNow = MutableStateFlow(0L)
    val trafficNow: StateFlow<Long> = _trafficNow.asStateFlow()

    private val _trafficTotal = MutableStateFlow(0L)
    val trafficTotal: StateFlow<Long> = _trafficTotal.asStateFlow()

    private val polling =
        RuntimePolling(
            scope = scope,
            isRunning = { _runtimeSnapshot.value.running },
            onTrafficTick = { tick ->
                runCatching {
                    queryTrafficNow(deps.queryTrafficNowAction)
                    if (tick % TRAFFIC_TOTAL_POLL_TICKS == 0) {
                        queryTrafficTotal(deps.queryTrafficTotalAction)
                    }
                }
                    .onFailure { error ->
                        if (error is CancellationException) throw error
                        Timber.d(error, "Traffic polling skipped")
                    }
                deps.onTrafficTickExtra(tick)
            },
            onGroupTick = { deps.onGroupTick() },
        )

    private val eventBridge =
        RuntimeEventBridge(
            context = appContext,
            onConfigChanged = { scope.launch { onConfigChanged() } },
        )

    private val remoteSwitch =
        RuntimeRemoteSwitch(
            deps = deps,
            operationMutex = operationMutex,
            snapshot = { _runtimeSnapshot.value },
            publishRemoteRunning = {
                _currentProfile.value = null
                _trafficNow.value = 0L
                _trafficTotal.value = 0L
                // Local node data belongs to the local core. The remote controller may serve a
                // different profile, so do not let a stale list drive selection or delay tests.
                deps.onClearGroups(true)
                publishSnapshot(
                    RuntimeSnapshot(
                        owner = RuntimeOwner.RemoteController,
                        phase = RuntimePhase.Running,
                        runMode = preferences.runMode.value,
                        generation = nextGeneration(),
                        startedAt = System.currentTimeMillis(),
                    )
                )
            },
            reconcile = { reconcile(refreshPayload = false) },
            startLocal = { mode -> startAfterRemoteFallback(mode) },
            startTrafficPolling = { startTrafficPolling() },
            stopTrafficPolling = { stopTrafficPolling() },
            connectBackend = { connectBackend() },
        )

    fun bootstrap() {
        eventBridge.register()
        // Attached/paused-local are session state, not preferences. A process that died while
        // attached must not keep advertising a remote runtime it never re-probed.
        preferences.setControllerAttached(false)
        preferences.takePausedLocal()
        if (preferences.isRemoteControllerWanted()) applyRemoteControllerState()
        scope.launch { control.state.collect { state -> mirrorLocal(state) } }
        scope.launch {
            preferences.remoteControllerEnabled.collect { applyRemoteControllerState() }
        }
    }

    fun isRemoteControllerActive(): Boolean = deps.route() == RuntimeRoute.Remote

    fun snapshotValue(): RuntimeSnapshot = _runtimeSnapshot.value

    private fun publishSnapshot(snapshot: RuntimeSnapshot) {
        _runtimeSnapshot.value = snapshot
    }

    private fun nextGeneration(): Long = ++generationCounter

    fun startTrafficPolling() {
        if (AppVisibilityTracker.isForeground.value) {
            polling.startTraffic()
        }
    }

    fun stopTrafficPolling() = polling.stopTraffic()

    fun startGroupPolling(priority: ProxyGroupSyncPriority) = polling.startGroups(priority)

    private fun clearRuntimePayload() {
        _currentProfile.value = null
        deps.onClearGroups(false)
        _trafficNow.value = 0L
        _trafficTotal.value = 0L
    }

    suspend fun setCurrentProfile(profile: Profile?) = operationMutex.withLock {
        // A remote attach can land between the caller's active check and this write. The remote
        // runtime serves a different controller, so a local profile must not overwrite the
        // summary it just cleared.
        if (profile != null && isRemoteControllerActive()) return@withLock
        _currentProfile.value = profile
        // A compare-and-set merge keeps a lifecycle publish that landed meanwhile; read-copy-write
        // here could republish an older phase/owner over it.
        _runtimeSnapshot.update { snapshot ->
            snapshot.copy(
                profileReady = profile != null,
                // Null means "the backend has no active profile"; keeping the previous name would
                // show a profile that is no longer active.
                profileUuid = profile?.uuid?.toString(),
                profileName = profile?.name,
            )
        }
    }

    fun updateGroupsReady(ready: Boolean) {
        _runtimeSnapshot.update { snapshot -> snapshot.copy(groupsReady = ready) }
    }

    private fun updateTrafficReady() {
        // Compare-and-set: a remote attach may publish a new owner between the read and the write;
        // copying the stale snapshot back would overwrite that transition.
        _runtimeSnapshot.update { snapshot ->
            if (snapshot.trafficReady) snapshot else snapshot.copy(trafficReady = true)
        }
    }

    fun applyRemoteControllerState() = remoteSwitch.apply()

    private suspend fun mirrorLocal(state: RuntimeState) {
        operationMutex.withLock { applyLocalLocked(state, forceRefresh = false) }
    }

    /**
     * Publishes [state] unless the remote controller holds the snapshot, and refreshes the payload once per settled
     * state: each Running generation (outside a reload) and each idle one.
     */
    private fun applyLocalLocked(state: RuntimeState, forceRefresh: Boolean) {
        if (isRemoteControllerActive() || _runtimeSnapshot.value.owner == RuntimeOwner.RemoteController) {
            // The remote controller owns the published snapshot; a reload that was still in flight
            // locally must not
            // survive as a stale flag on it.
            if (_runtimeSnapshot.value.reloading) {
                publishSnapshot(_runtimeSnapshot.value.copy(reloading = false))
            }
            return
        }
        val previous = _runtimeSnapshot.value
        val next = mapLocal(state, previous)
        if (previous.running && !next.running && !state.reloading) clearRuntimePayload()
        publishSnapshot(next)

        val settled =
            (state.phase == RuntimePhase.Running && !state.reloading) ||
                state.phase == RuntimePhase.Idle ||
                state.phase == RuntimePhase.Failed
        if (next.running) startTrafficPolling() else stopTrafficPolling()
        if (!settled || (!forceRefresh && state.generation == refreshedGeneration)) return
        refreshedGeneration = state.generation
        scope.launch { if (next.running) deps.onAfterRunning() else deps.onAfterIdle() }
    }

    private fun mapLocal(state: RuntimeState, previous: RuntimeSnapshot): RuntimeSnapshot {
        val configuredMode = preferences.runMode.value
        if (state.owner == RuntimeOwner.None) {
            return RuntimeStateMapper.idleSnapshot(
                configuredMode = configuredMode,
                generation = nextGeneration(),
                lastError = state.lastError,
            )
        }
        // Readiness survives only while the same session keeps running (reload, error notes).
        val keep =
            previous.owner == state.owner &&
                previous.phase == RuntimePhase.Running &&
                state.phase == RuntimePhase.Running
        val profile = _currentProfile.value
        return RuntimeSnapshot(
            owner = state.owner,
            phase = state.phase,
            runMode = state.mode ?: configuredMode,
            profileReady = keep && previous.profileReady,
            groupsReady = keep && previous.groupsReady,
            trafficReady = keep && previous.trafficReady,
            profileUuid = profile?.uuid?.toString(),
            profileName = profile?.name,
            lastError = state.lastError,
            startedAt = state.startedAt,
            generation = nextGeneration(),
            reloading = state.reloading,
        )
    }

    /** Re-checks core liveness, republishes the local state and optionally refreshes payload. */
    suspend fun reconcile(refreshPayload: Boolean = true) {
        if (isRemoteControllerActive()) {
            applyRemoteControllerState()
            return
        }
        control.verify()
        operationMutex.withLock {
            // The remote can attach while verify() is suspended. Do not turn its freshly published
            // snapshot into an idle one just because the owner was local when this call started.
            if (isRemoteControllerActive()) return@withLock
            if (_runtimeSnapshot.value.owner == RuntimeOwner.RemoteController) {
                publishSnapshot(
                    RuntimeStateMapper.idleSnapshot(
                        preferences.runMode.value,
                        generation = nextGeneration(),
                    )
                )
            }
            applyLocalLocked(control.state.value, forceRefresh = refreshPayload)
        }
    }

    /** Idle config edits change what the preview shows; running ones arrive as a reload. */
    private suspend fun onConfigChanged() {
        if (isRemoteControllerActive() || control.state.value.active) return
        deps.onAfterIdle()
    }

    /**
     * Applies changed settings to an active runtime: a reload in the same [mode], an owner switch otherwise. An idle
     * runtime stays idle.
     */
    suspend fun reload(mode: RunMode) {
        if (isRemoteControllerActive()) return
        val state = control.state.value
        when {
            !state.active -> Unit
            state.mode == mode -> control.reload()
            else -> control.start(mode, RuntimeStartSource.Ui)
        }
    }

    /**
     * Restores a paused local core while the remote controller is still marked attached. The fallback owns the
     * remote-switch mutex, so no new attach can race this start; keeping the attach flag set until the core is up keeps
     * [RuntimeRoute] out of Idle and stops the preview process from being forked just to be reaped a moment later.
     */
    suspend fun startAfterRemoteFallback(mode: RunMode) {
        val activeProfile = gateway.profile().queryActive()
        check(activeProfile != null) { "No profile selected" }
        operationMutex.withLock {
            _currentProfile.value = activeProfile
            _runtimeSnapshot.update { snapshot ->
                snapshot.copy(
                    profileReady = true,
                    profileUuid = activeProfile.uuid.toString(),
                    profileName = activeProfile.name,
                )
            }
        }
        control.start(mode, RuntimeStartSource.ControllerFallback)
    }

    suspend fun start(request: RuntimeStartRequest) {
        if (isRemoteControllerActive()) {
            Timber.i("Ignoring startProxy: remote controller mode active")
            return
        }
        Timber.i("Start proxy: mode=${request.mode}")
        val activeProfile = request.profile ?: gateway.profile().queryActive()
        check(activeProfile != null) { "No profile selected" }
        setCurrentProfile(activeProfile)
        control.start(request.mode, RuntimeStartSource.Ui)
    }

    suspend fun stop(request: RuntimeStopRequest) {
        if (isRemoteControllerActive()) {
            Timber.i("Ignoring stopProxy: remote controller mode active")
            return
        }
        control.stop(request.reason)
    }

    /**
     * The controller did not answer: returns true when that is because the local core itself is gone (the control then
     * already dropped to Idle).
     */
    suspend fun verifyLocalRuntime(snapshot: RuntimeSnapshot): Boolean {
        if (snapshot.owner != RuntimeOwner.VpnService && snapshot.owner != RuntimeOwner.RootDaemon) {
            return false
        }
        control.verify()
        return !control.state.value.active
    }

    suspend fun queryTrafficTotal(query: suspend () -> Long): Long = queryTraffic(_trafficTotal, query)

    suspend fun queryTrafficNow(query: suspend () -> Long): Long = queryTraffic(_trafficNow, query)

    /** Reads 0 without touching the core while nothing is running. */
    private suspend fun queryTraffic(
        target: MutableStateFlow<Long>,
        query: suspend () -> Long,
    ): Long {
        if (!_runtimeSnapshot.value.running) {
            target.value = 0L
            return 0L
        }
        val traffic = query()
        target.value = traffic
        updateTrafficReady()
        return traffic
    }

    suspend fun connectBackend() {
        gateway.core()
    }

    fun shouldRefreshRuntimePayload(groupsEmpty: Boolean): Boolean {
        val snapshot = _runtimeSnapshot.value
        return snapshot.phase == RuntimePhase.Running &&
            (!snapshot.profileReady || !snapshot.groupsReady || groupsEmpty || _currentProfile.value == null)
    }
}
