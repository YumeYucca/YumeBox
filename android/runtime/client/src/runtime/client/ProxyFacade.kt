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

@file:Suppress("UnusedSymbol")

package com.github.yumeyucca.yumebox.runtime.client

import android.content.Context
import com.github.yumeyucca.yumebox.core.model.*
import com.github.yumeyucca.yumebox.domain.model.ProxyDelayStore
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.domain.model.toInfo
import com.github.yumeyucca.yumebox.runtime.api.*
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.runtime.api.AppVisibilityTracker
import com.github.yumeyucca.yumebox.runtime.client.session.ConnectionHistoryManager
import com.github.yumeyucca.yumebox.runtime.client.session.ConnectionHistoryTracker
import com.github.yumeyucca.yumebox.runtime.client.session.RuntimeCoreOps
import com.github.yumeyucca.yumebox.runtime.client.session.RuntimeGroupHub
import com.github.yumeyucca.yumebox.runtime.client.session.RuntimeSession
import com.github.yumeyucca.yumebox.runtime.client.session.RuntimeSessionDeps
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.*
import timber.log.Timber

enum class ProxyGroupSyncPriority {
    OFF,
    SLOW,
    FAST;

    /**
     * The more urgent of the two. The constants are declared in ascending urgency, so the ordering lives here instead
     * of in a call-site `ordinal` comparison that a reordering would silently flip.
     */
    fun max(other: ProxyGroupSyncPriority): ProxyGroupSyncPriority = if (ordinal >= other.ordinal) this else other
}

/**
 * Who currently wants proxy groups synced. Requests are merged per source: the highest requested
 * [ProxyGroupSyncPriority] wins, and OFF drops that source's entry so a screen that went away cannot leave a stale FAST
 * behind.
 */
enum class ProxyGroupSyncSource {
    /** The app-wide subscription (home screen). */
    Home,

    /** The proxy page, or the left pane of the phone split view. */
    Page,

    /** The node list in the right pane of the phone split view. */
    Detail,

    /** The proxy sheet overlay. */
    Sheet,
}

/** The controller that produced the current node snapshot. Preview data is read-only. */
enum class NodeDataSource {
    None,
    Preview,
    Active,
}

/** Keeps the last successful node snapshot through real-core handoff and reload transitions. */
data class NodeSessionState(
    val source: NodeDataSource = NodeDataSource.None,
    val groups: List<ProxyGroupInfo> = emptyList(),
    val everReady: Boolean = false,
)

/**
 * UI-facing runtime facade. Runtime lifecycle/state live in [RuntimeSession]; proxy-group ops live in
 * [RuntimeGroupHub].
 */
class ProxyFacade(
    context: Context,
    private val preferences: RuntimePreferences,
    private val control: RuntimeControl,
    private val previewControl: PreviewRuntimeControl,
    private val gateway: RuntimeCoreGateway,
    private val delayStore: ProxyDelayStore,
    private val appVisibilityTracker: AppVisibilityTracker,
    private val pollingTimers: PollingTimers,
    private val connectionHistoryManager: ConnectionHistoryManager,
    route: () -> RuntimeRoute,
) {
    private val routeNow = route

    private companion object {
        const val RUNTIME_PAYLOAD_REFRESH_TICKS = 15
    }

    private val scope =
        CoroutineScope(
            SupervisorJob() +
                Dispatchers.Default +
                CoroutineExceptionHandler { _, error -> Timber.e(error, "Uncaught failure in ProxyFacade scope") }
        )

    private val session: RuntimeSession
    private val coreOps = RuntimeCoreOps(gateway)
    private val groups: RuntimeGroupHub
    private val _nodeSession = MutableStateFlow(NodeSessionState())

    private var previewWarmupJob: Job? = null
    private val syncPriorityRequests = MutableStateFlow<Map<ProxyGroupSyncSource, ProxyGroupSyncPriority>>(emptyMap())
    private val connectionHistory =
        ConnectionHistoryTracker(
            scope,
            gateway,
            { runtimeSnapshot.value.running },
            appVisibilityTracker,
            pollingTimers,
            connectionHistoryManager,
        )

    val runtimeSnapshot: StateFlow<RuntimeSnapshot>
    val isRunning: StateFlow<Boolean>
    val currentProfile: StateFlow<Profile?>
    val trafficNow: StateFlow<Traffic>
    val trafficTotal: StateFlow<Traffic>
    val proxyGroups: StateFlow<List<ProxyGroupInfo>>
    val nodeSession: StateFlow<NodeSessionState> = _nodeSession.asStateFlow()
    val resolvedPrimaryNode: StateFlow<Proxy?>

    init {
        session =
            RuntimeSession(
                RuntimeSessionDeps(
                    context = context,
                    appVisibilityTracker = appVisibilityTracker,
                    pollingTimers = pollingTimers,
                    scope = scope,
                    preferences = preferences,
                    route = routeNow,
                    control = control,
                    gateway = gateway,
                    queryTrafficNowAction = { coreOps.queryTrafficNow() },
                    queryTrafficTotalAction = { coreOps.queryTrafficTotal() },
                    onAfterRunning = {
                        previewControl.stopPreview()
                        if (appVisibilityTracker.isForeground.value) {
                            refreshAllSafely()
                        }
                    },
                    onAfterIdle = {
                        if (appVisibilityTracker.isForeground.value) {
                            refreshPreviewStateSafely()
                        }
                    },
                    onGroupTick = { groups.refreshSafely() },
                    onTrafficTickExtra = { tick, nowRead, totalRead ->
                        if (
                            tick % RUNTIME_PAYLOAD_REFRESH_TICKS == 0 &&
                                session.shouldRefreshRuntimePayload(groups.isGroupsEmpty())
                        ) {
                            refreshAllSafely(nowRead, totalRead)
                        }
                    },
                    onClearGroups = { reset -> groups.clear(reset) },
                )
            )
        groups =
            RuntimeGroupHub(
                scope = scope,
                session = session,
                coreOps = coreOps,
                delayStore = delayStore,
                pollingTimers = pollingTimers,
            )
        runtimeSnapshot = session.runtimeSnapshot
        isRunning = runtimeSnapshot.map { snapshot -> snapshot.running }.stateIn(scope, SharingStarted.Eagerly, false)
        currentProfile = session.currentProfile
        trafficNow = session.trafficNow
        trafficTotal = session.trafficTotal
        proxyGroups = nodeSession.map { state -> state.groups }.stateIn(scope, SharingStarted.Eagerly, emptyList())
        resolvedPrimaryNode = groups.resolvedPrimaryNode
        session.bootstrap()
        connectionHistory.start()
        observeNodeSession()
        observeProxyGroupSyncPriority()
        observeAppVisibility()
    }

    fun isRemoteControllerActive(): Boolean = routeNow() == RuntimeRoute.Remote

    fun proxyDelayFlow(name: String) = delayStore.delayFlow(name)

    /** Fresh per-node measurements, used to retire one test spinner at a time. */
    fun proxyDelayMeasurements() = delayStore.measurementFlow()

    fun applyRemoteControllerState() = session.applyRemoteControllerState()

    fun setProxyGroupSyncPriority(
        priority: ProxyGroupSyncPriority,
        source: ProxyGroupSyncSource = ProxyGroupSyncSource.Home,
    ) {
        syncPriorityRequests.update { current ->
            if (priority == ProxyGroupSyncPriority.OFF) {
                current - source
            } else {
                current + (source to priority)
            }
        }
    }

    fun warmUpProxyGroups() {
        if (previewWarmupJob?.isActive == true) return
        previewWarmupJob = launchPreviewWarmup()
    }

    suspend fun awaitProxyGroupWarmUp() {
        val existing = previewWarmupJob
        if (existing?.isCompleted == true) return
        val job = existing?.takeIf { it.isActive } ?: launchPreviewWarmup().also { previewWarmupJob = it }
        job.join()
    }

    suspend fun reconcileRuntimeState() {
        session.reconcile()
        refreshCurrentProfile()
    }

    suspend fun reloadProxy(mode: RunMode = preferences.runMode.value) {
        session.reload(mode)
    }

    suspend fun startProxy(request: RuntimeStartRequest) {
        withContext(Dispatchers.IO) { previewControl.stopPreview() }
        try {
            session.start(request)
        } catch (error: Throwable) {
            previewControl.resumePreviewWhenEligible()
            throw error
        }
    }

    suspend fun startProxy(mode: RunMode = preferences.runMode.value) = startProxy(RuntimeStartRequest(mode = mode))

    suspend fun stopProxy(request: RuntimeStopRequest) {
        try {
            session.stop(request)
        } finally {
            previewControl.resumePreviewWhenEligible()
        }
    }

    suspend fun stopProxy(reason: String? = null) = stopProxy(RuntimeStopRequest(reason = reason))

    suspend fun selectProxy(group: String, proxyName: String): Boolean =
        if (nodeSession.value.source == NodeDataSource.Active) {
            groups.selectProxy(group, proxyName)
        } else {
            false
        }

    suspend fun healthCheck(group: String, onProgress: (Int, Int) -> Unit) =
        onNodeOwner(
            onActive = { groups.healthCheck(group, onProgress) },
            onPreview = { previewControl.previewHealthCheck(group, onProgress) },
            onNone = {},
        )

    suspend fun healthCheckAll(onProgress: (Int, Int) -> Unit) =
        onNodeOwner(
            onActive = { groups.healthCheckAll(onProgress) },
            onPreview = { previewControl.previewHealthCheckAll(onProgress) },
            onNone = {},
        )

    suspend fun healthCheckProxy(proxyName: String): Int =
        onNodeOwner(
            onActive = { groups.healthCheckProxy(proxyName) },
            onPreview = { previewControl.previewHealthCheckProxy(proxyName) },
            onNone = { 0 },
        )

    /**
     * Sends a node operation to whichever backend currently publishes the node list: the real runtime, or the preview
     * runtime that stands in while the real one is down.
     */
    private inline fun <T> onNodeOwner(
        onActive: () -> T,
        onPreview: () -> T,
        onNone: () -> T,
    ): T =
        when (_nodeSession.value.source) {
            NodeDataSource.Active -> onActive()
            NodeDataSource.Preview -> if (previewControl.routeNow() == RuntimeRoute.Idle) onPreview() else onNone()
            NodeDataSource.None -> onNone()
        }

    suspend fun queryConnections(): ConnectionSnapshot {
        if (!session.snapshotValue().phase.isActiveOrStopping) {
            return ConnectionSnapshot()
        }
        return coreOps.queryConnections()
    }

    suspend fun queryTrafficTotal(): Long = session.queryTrafficTotal {
        coreOps.queryTrafficTotal()
    }

    suspend fun queryTrafficNow(): Long = session.queryTrafficNow { coreOps.queryTrafficNow() }

    suspend fun refreshProxyGroups() {
        if (previewControl.usePreviewForNodes()) {
            previewControl.ensurePreviewRunning()
        } else {
            groups.refreshProxyGroups()
        }
    }

    suspend fun refreshProxyGroup(name: String, sort: ProxySort = ProxySort.Default) {
        if (nodeSession.value.source == NodeDataSource.Preview && previewControl.routeNow() == RuntimeRoute.Idle) {
            previewControl.refreshPreviewGroup(name, sort)
        } else {
            groups.refreshProxyGroup(name, sort)
        }
    }

    suspend fun refreshCurrentProfile() {
        val snapshot = session.snapshotValue()
        if (isRemoteControllerActive()) {
            session.setCurrentProfile(null, snapshot)
            return
        }
        bestEffort("Failed to refresh current profile") {
            session.connectBackend()
            if (session.isCurrent(snapshot)) session.setCurrentProfile(gateway.profile().queryActive(), snapshot)
        }
    }

    suspend fun refreshAll() = refreshRuntimePayload(nowRead = false, totalRead = false)

    private suspend fun refreshProfileAndGroups(snapshot: RuntimeSnapshot) {
        refreshCurrentProfile()
        if (session.isCurrent(snapshot)) refreshProxyGroups()
    }

    private suspend fun refreshRuntimePayload(nowRead: Boolean, totalRead: Boolean) {
        val snapshot = session.snapshotValue()
        refreshProfileAndGroups(snapshot)
        if (!nowRead && session.isCurrent(snapshot)) queryTrafficNow()
        if (!totalRead && session.isCurrent(snapshot)) queryTrafficTotal()
    }

    private fun launchPreviewWarmup(): Job = scope.launch {
        bestEffort("Warm up proxy groups skipped") { refreshProxyGroups() }
    }

    private suspend fun refreshAllSafely(nowRead: Boolean = false, totalRead: Boolean = false) {
        if (!session.snapshotValue().servesNodes) return
        bestEffort("Refresh runtime data skipped") { refreshRuntimePayload(nowRead, totalRead) }
    }

    private suspend fun refreshPreviewStateSafely() {
        bestEffort("Refresh preview data skipped") {
            refreshCurrentProfile()
            previewControl.resumePreviewWhenEligible()
        }
    }

    private fun observeProxyGroupSyncPriority() {
        scope.launch {
            combine(
                    session.runtimeSnapshot,
                    syncPriorityRequests,
                    appVisibilityTracker.isForeground,
                ) { snapshot, requests, isForeground ->
                    resolveEffectiveProxyGroupSyncPriority(snapshot, requests, isForeground)
                }
                .distinctUntilChanged()
                .collect { priority -> session.startGroupPolling(priority) }
        }
    }

    /**
     * Runs a best-effort runtime step. Cancellation always propagates; every other failure is logged with [message] and
     * dropped, because the next tick or the next visibility change retries it.
     */
    private suspend inline fun bestEffort(message: String, block: () -> Unit) {
        try {
            block()
        } catch (error: CancellationException) {
            currentCoroutineContext().ensureActive()
            Timber.d(error, "%s: cancelled internally", message)
        } catch (error: Throwable) {
            Timber.w(error, message)
        }
    }

    private fun observeAppVisibility() {
        scope.launch {
            appVisibilityTracker.isForeground.collect { isForeground ->
                if (isForeground) {
                    bestEffort("Runtime reconcile skipped") { session.reconcile() }
                } else {
                    session.stopTrafficPolling()
                }
            }
        }
    }

    private fun observeNodeSession() {
        scope.launch {
            combine(
                    session.currentProfile,
                    session.runtimeSnapshot,
                    groups.groups,
                    previewControl.nodeState,
                    combine(previewControl.runtimeState, previewControl.route) { runtime, route -> runtime to route },
                ) { profile, snapshot, activeGroups, previewState, (runtime, route) ->
                    NodeInputs(
                        hasProfile = profile != null,
                        snapshot = snapshot,
                        activeGroups = activeGroups,
                        previewGroups = previewState.groups,
                        previewReady = runtime.preview?.phase?.running == true && previewState.ready,
                        previewRoute = route,
                    )
                }
                .collect { input ->
                    val previewGroups = input.previewGroups.map(ProxyGroup::toInfo)
                    when {
                        input.activeGroups.isNotEmpty() && input.snapshot.servesNodes ->
                            publishNodeSession(NodeDataSource.Active, input.activeGroups)
                        input.previewReady && input.previewRoute == RuntimeRoute.Idle && previewGroups.isNotEmpty() ->
                            publishNodeSession(NodeDataSource.Preview, previewGroups)
                        !input.hasProfile && input.snapshot.owner != RuntimeOwner.RemoteController ->
                            _nodeSession.value = NodeSessionState()
                        input.snapshot.owner == RuntimeOwner.RemoteController && input.activeGroups.isEmpty() ->
                            _nodeSession.value = NodeSessionState(everReady = _nodeSession.value.everReady)
                        _nodeSession.value.everReady ->
                            _nodeSession.value = _nodeSession.value.copy(source = NodeDataSource.None)
                    }
                }
        }
    }

    /** Callers only publish non-empty groups. */
    private fun publishNodeSession(source: NodeDataSource, nodeGroups: List<ProxyGroupInfo>) {
        if (source != _nodeSession.value.source) {
            delayStore.publish(nodeGroups)
        }
        _nodeSession.value =
            NodeSessionState(
                source = source,
                groups = nodeGroups,
                everReady = true,
            )
    }

    private data class NodeInputs(
        val hasProfile: Boolean,
        val snapshot: RuntimeSnapshot,
        val activeGroups: List<ProxyGroupInfo>,
        val previewGroups: List<ProxyGroup>,
        val previewReady: Boolean,
        val previewRoute: RuntimeRoute,
    )

    private fun resolveEffectiveProxyGroupSyncPriority(
        snapshot: RuntimeSnapshot,
        requests: Map<ProxyGroupSyncSource, ProxyGroupSyncPriority>,
        isForeground: Boolean,
    ): ProxyGroupSyncPriority {
        if (!isForeground || !snapshot.servesNodes) return ProxyGroupSyncPriority.OFF
        return requests.values.reduceOrNull(ProxyGroupSyncPriority::max) ?: ProxyGroupSyncPriority.OFF
    }
}
