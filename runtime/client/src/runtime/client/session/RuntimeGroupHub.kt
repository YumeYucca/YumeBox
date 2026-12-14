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

import com.github.yumeyucca.yumebox.core.model.ProxySort
import com.github.yumeyucca.yumebox.core.util.PollingTimerSpecs
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.domain.model.ProxyDelayStore
import com.github.yumeyucca.yumebox.domain.model.ProxyDelayTestSession
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.domain.model.planProxyDelayTests
import com.github.yumeyucca.yumebox.runtime.client.servesNodes
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicLong
import kotlinx.coroutines.*
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import timber.log.Timber

/** Proxy-group cache + refresh/select/health operations owned by the runtime session surface. */
internal class RuntimeGroupHub(
    private val scope: CoroutineScope,
    private val session: RuntimeSession,
    private val coreOps: RuntimeCoreOps,
    delayStore: ProxyDelayStore,
) {
    private companion object {
        const val PROXY_SELECT_FULL_REFRESH_DELAY_MS = 400L
    }

    private val groupStore =
        ProxyGroupStore(
            isRuntimeRunning = { session.snapshotValue().running },
            onGroupsReady = { ready -> session.updateGroupsReady(ready) },
            delayStore = delayStore,
        )
    private val refreshMutex = Mutex()
    private val delayTestMutex = Mutex()
    // Background polling would republish a snapshot taken before the probe and drop live results.
    private val delayTestRunning = AtomicBoolean(false)
    private val delayedRefreshLock = Any()
    private val clearGeneration = AtomicLong()
    private var scheduledGroupsRefresh: Job? = null

    private data class GroupSessionEpoch(
        val runtimeGeneration: Long,
        val clearGeneration: Long,
    )

    private data class DelayTestContext(
        val epoch: GroupSessionEpoch,
        val groups: List<ProxyGroupInfo>,
    ) {
        val proxiesByGroup = groups.associate { group -> group.name to group.proxies }
    }

    val groups
        get() = groupStore.groups

    val resolvedPrimaryNode
        get() = groupStore.resolvedPrimaryNode

    fun proxyDelayFlow(name: String) = groupStore.proxyDelayFlow(name)

    fun clear(resetGroups: Boolean) {
        clearGeneration.incrementAndGet()
        synchronized(delayedRefreshLock) {
            scheduledGroupsRefresh?.cancel()
            scheduledGroupsRefresh = null
        }
        groupStore.clear(resetGroups)
    }

    fun isGroupsEmpty(): Boolean = groupStore.groups.value.isEmpty()

    suspend fun selectProxy(group: String, proxyName: String): Boolean {
        Timber.d("Select proxy: group=$group proxy=$proxyName")
        groupStore.recordSelectedNow(group, proxyName)
        return try {
            val ok = coreOps.patchSelector(group, proxyName)
            if (ok) {
                // The selector is already committed in the core. A follow-up read failure must
                // not paint the old node back over a successful selection.
                runCatching { refreshProxyGroup(group) }
                    .onFailure { error ->
                        if (error is CancellationException) throw error
                        Timber.d(error, "Select proxy confirmation refresh skipped: %s", group)
                    }
                scheduleGroupsRefresh(PROXY_SELECT_FULL_REFRESH_DELAY_MS)
            } else {
                groupStore.clearSelectedNow(group, expected = proxyName)
                runCatching { refreshProxyGroup(group) }
                    .onFailure { error ->
                        if (error is CancellationException) throw error
                        Timber.d(error, "Select proxy revert refresh skipped: %s", group)
                    }
            }
            ok
        } catch (error: CancellationException) {
            // The remote/local core may already have accepted the selection. A cancelled
            // follow-up refresh must not paint the old node back over it.
            throw error
        } catch (error: Exception) {
            groupStore.clearSelectedNow(group, expected = proxyName)
            throw error
        }
    }

    suspend fun healthCheck(group: String, onProgress: (Int, Int) -> Unit) {
        Timber.d("Health check request: group=%s", group)
        runDelayTests(onProgress) { listOf(group) }
    }

    suspend fun healthCheckAll(onProgress: (Int, Int) -> Unit) {
        Timber.d("Health check all request")
        runDelayTests(onProgress) { groups -> groups.map(ProxyGroupInfo::name) }
    }

    suspend fun healthCheckProxy(proxyName: String): Int {
        Timber.d("Health check proxy request: proxy=%s", proxyName)
        val epoch = currentEpoch()
        val delay = delayTestMutex.withLock {
            withContext(Dispatchers.Default) {
                val measured = coreOps.healthCheckProxy(proxyName)
                val batch = mapOf(proxyName to measured)
                groupStore.recordDirectDelays(batch, { isCurrentEpoch(epoch) })
                refreshMutex.withLock {
                    if (isCurrentEpoch(epoch)) groupStore.commitDirectDelays(batch, { isCurrentEpoch(epoch) })
                }
                measured
            }
        }
        Timber.d("Health check proxy done: proxy=%s delay=%s", proxyName, delay)
        scheduleHealthcheckRefresh(epoch)
        return delay
    }

    suspend fun refreshProxyGroups() {
        val epoch = currentEpoch()
        refreshMutex.withLock {
            if (!isCurrentEpoch(epoch)) return
            val snapshot = session.snapshotValue()
            // Preview groups arrive through PreviewRuntimeControl; this store only mirrors the
            // real core. Querying the local controller while nothing runs used the real endpoint
            // (and often stale secret) instead of the preview one.
            if (!snapshot.running) return@withLock
            val groups =
                withContext(Dispatchers.IO) {
                    runCatching { queryGroups() }
                        .getOrElse { error ->
                            if (error is CancellationException) throw error
                            Timber.e(error, "Failed to refresh proxy groups")
                            session.verifyLocalRuntime(snapshot)
                            null
                        }
                }
            if (groups != null) {
                withContext(Dispatchers.Default) {
                    groupStore.publish(groupStore.mergeReportedDelays(groups), { isCurrentEpoch(epoch) })
                }
            }
        }
    }

    suspend fun refreshProxyGroup(name: String, sort: ProxySort = ProxySort.Default) {
        val epoch = currentEpoch()
        if (!session.snapshotValue().running) {
            if (groupStore.groups.value.isEmpty()) {
                refreshProxyGroups()
            }
            return
        }
        refreshMutex.withLock {
            if (!isCurrentEpoch(epoch)) return
            val updatedGroup =
                withContext(Dispatchers.IO) {
                    runCatching { groupStore.toInfo(coreOps.queryProxyGroup(name, sort)) }
                        .getOrElse { error ->
                            if (error is CancellationException) throw error
                            Timber.e(error, "Failed to refresh proxy group: %s", name)
                            null
                        }
                } ?: return
            if (!isCurrentEpoch(epoch)) return
            withContext(Dispatchers.Default) {
                val mergedGroup = groupStore.mergeReportedDelays(listOf(updatedGroup)).first()
                groupStore.publish(groupStore.upsert(mergedGroup), { isCurrentEpoch(epoch) })
            }
        }
    }

    suspend fun refreshSafely() {
        if (delayTestRunning.get() || !session.snapshotValue().servesNodes) return
        runCatching { refreshProxyGroups() }
            .onFailure { error ->
                if (error is CancellationException) {
                    // An internal controller cancellation is not this polling loop's cancellation.
                    currentCoroutineContext().ensureActive()
                    Timber.d(error, "Runtime proxy group sync skipped")
                    return@onFailure
                }
                Timber.d(error, "Runtime proxy group sync skipped")
            }
    }

    private fun scheduleGroupsRefresh(
        delayMillis: Long = 0L,
        epoch: GroupSessionEpoch = currentEpoch(),
    ) {
        lateinit var job: Job
        synchronized(delayedRefreshLock) {
            scheduledGroupsRefresh?.cancel()
            job =
                scope.launch(start = CoroutineStart.LAZY) {
                    try {
                        awaitDelay(delayMillis, "runtime_proxy_groups_refresh")
                        if (isCurrentEpoch(epoch)) {
                            refreshSafely()
                        }
                    } finally {
                        synchronized(delayedRefreshLock) {
                            if (scheduledGroupsRefresh === job) {
                                scheduledGroupsRefresh = null
                            }
                        }
                    }
                }
            scheduledGroupsRefresh = job
            job.start()
        }
    }

    private suspend fun runDelayTests(
        onProgress: (Int, Int) -> Unit,
        groupNames: (groups: List<ProxyGroupInfo>) -> List<String>,
    ) {
        val context =
            delayTestMutex.withLock { withContext(Dispatchers.Default) { currentDelayTestContext() } } ?: return
        // Resolve provider ownership once in the background; probes share the in-flight refresh.
        withContext(Dispatchers.IO) {
            runCatching { coreOps.warmUpProviderSnapshot() }
                .onFailure { error -> if (error is CancellationException) throw error }
        }
        // Probing and live publishing run off the UI thread; StateFlow delivers each finished
        // chip to Compose. The group list is reconciled once from the returned result set.
        val measured =
            withContext(Dispatchers.Default) {
                delayTestRunning.set(true)
                try {
                    ProxyDelayTestSession(
                            targets = planProxyDelayTests(groupNames(context.groups), context.proxiesByGroup),
                            isActive = { isCurrentEpoch(context.epoch) },
                            onResult = { batch ->
                                groupStore.recordDirectDelays(batch) { isCurrentEpoch(context.epoch) }
                            },
                            measureNode = { proxyName -> coreOps.healthCheckProxy(proxyName) },
                            measureGroup = { groupName -> coreOps.healthCheck(groupName) },
                        )
                        .run(onProgress)
                } finally {
                    delayTestRunning.set(false)
                }
            } ?: return
        withContext(Dispatchers.Default) {
            refreshMutex.withLock {
                if (isCurrentEpoch(context.epoch)) {
                    groupStore.commitDirectDelays(measured) { isCurrentEpoch(context.epoch) }
                }
            }
        }
        scheduleHealthcheckRefresh(context.epoch)
    }

    private fun scheduleHealthcheckRefresh(epoch: GroupSessionEpoch) {
        if (!isCurrentEpoch(epoch)) return
        scheduleGroupsRefresh(PollingTimerSpecs.ProxyHealthcheckRefresh.intervalMillis, epoch)
    }

    private suspend fun queryGroups(): List<ProxyGroupInfo> = coreOps.queryAllProxyGroups().map(groupStore::toInfo)

    private suspend fun currentDelayTestContext(): DelayTestContext? {
        val epoch = currentEpoch()
        val freshGroups =
            withContext(Dispatchers.IO) {
                runCatching { queryGroups() }
                    .onFailure { error ->
                        if (error is CancellationException) throw error
                        Timber.d(error, "Delay-test group snapshot unavailable")
                    }
                    .getOrNull()
            } ?: return null
        if (!isCurrentEpoch(epoch)) return null

        refreshMutex.withLock {
            if (!isCurrentEpoch(epoch)) return null
            groupStore.publish(groupStore.mergeReportedDelays(freshGroups), { isCurrentEpoch(epoch) })
        }
        return DelayTestContext(epoch, freshGroups)
    }

    private fun currentEpoch(): GroupSessionEpoch =
        GroupSessionEpoch(
            runtimeGeneration = session.snapshotValue().generation,
            clearGeneration = clearGeneration.get(),
        )

    private fun isCurrentEpoch(epoch: GroupSessionEpoch): Boolean =
        session.snapshotValue().generation == epoch.runtimeGeneration && clearGeneration.get() == epoch.clearGeneration

    private suspend fun awaitDelay(delayMillis: Long, name: String) {
        if (delayMillis <= 0L) return
        PollingTimers.awaitTick(
            PollingTimerSpecs.dynamic(
                name = name,
                intervalMillis = delayMillis,
                initialDelayMillis = delayMillis,
            )
        )
    }
}
