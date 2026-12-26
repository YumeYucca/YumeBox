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

package com.github.yumeyucca.yumebox.runtime.service.preview

import android.content.Context
import com.github.yumeyucca.yumebox.core.model.Proxy
import com.github.yumeyucca.yumebox.core.model.ProxyGroup
import com.github.yumeyucca.yumebox.core.model.ProxySort
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.domain.model.ProxyDelayStore
import com.github.yumeyucca.yumebox.domain.model.ProxyDelayTestSession
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupOverlay
import com.github.yumeyucca.yumebox.domain.model.membersByGroup
import com.github.yumeyucca.yumebox.domain.model.planProxyDelayTests
import com.github.yumeyucca.yumebox.domain.model.withDelays
import com.github.yumeyucca.yumebox.runtime.api.CoreSlot
import com.github.yumeyucca.yumebox.runtime.api.PreviewNodeState
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.api.RuntimePhase
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.core.CoreArtifacts
import com.github.yumeyucca.yumebox.runtime.service.core.PreviewCoreProcess
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonProbe
import com.github.yumeyucca.yumebox.runtime.service.profile.ImportedDao
import com.github.yumeyucca.yumebox.runtime.service.session.CompiledConfigPipeline
import com.github.yumeyucca.yumebox.runtime.service.session.SessionRuntimeSpecFactory
import java.util.concurrent.atomic.AtomicLong
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import timber.log.Timber

/**
 * Foreground-only owner for the preview shell. Callers explicitly suspend it before a real core launch and resume it
 * after an idle transition; this keeps preview independent from VPN/Root ownership and makes the handoff observable
 * instead of racing two controllers.
 */
class PreviewRuntimeManager(
    context: Context,
    private val delayStore: ProxyDelayStore,
    private val serviceStore: ServiceStore,
    private val networkSettings: NetworkSettingsStore,
    private val importedDao: ImportedDao,
    private val factory: SessionRuntimeSpecFactory,
    artifacts: CoreArtifacts,
    rootDaemonProbe: RootDaemonProbe,
) {
    private val context = context.applicationContext
    private val pipeline = CompiledConfigPipeline(this.context)
    private val process = PreviewCoreProcess(this.context, artifacts, rootDaemonProbe)
    private val mutex = Mutex()
    private val generation = AtomicLong(0L)
    private val _state = MutableStateFlow(PreviewNodeState())
    private val _slot = MutableStateFlow<CoreSlot?>(null)
    private val delayOverlay = ProxyGroupOverlay()
    private var indexedGroups: List<ProxyGroup>? = null
    private var proxyToGroupIndex: Map<String, List<Int>> = emptyMap()
    val state: StateFlow<PreviewNodeState> = _state.asStateFlow()

    /** Lifecycle of the inspect-only process; null while it is not running. */
    val slot: StateFlow<CoreSlot?> = _slot.asStateFlow()

    private val watchdog =
        CoroutineScope(
            SupervisorJob() +
                Dispatchers.IO +
                CoroutineExceptionHandler { _, error ->
                    Timber.e(error, "Uncaught failure in PreviewRuntimeManager scope")
                }
        )

    init {
        watchdog.launch {
            while (isActive) {
                delay(PREVIEW_WATCH_MS)
                mutex.withLock {
                    if (_slot.value != null && !process.isAlive()) {
                        process.stop()
                        _slot.value = null
                        _state.value = PreviewNodeState()
                    }
                }
            }
        }
    }

    /**
     * Local storage only: preview must not depend on the service/controller backend being alive.
     *
     * Not a cheap flag though — it reads the persisted active profile through [ImportedDao], so a main-thread caller
     * has to hop to IO first.
     */
    fun hasActiveProfile(): Boolean = serviceStore.activeProfile?.let(importedDao::queryByUUID) != null

    /**
     * Compiles the preview config and forks the inspect-only process. Every caller is a UI coroutine, and all of it
     * blocks: file IO, `PackageManager`, `Process.start` and socket writes, queued behind the lifecycle lock. Running
     * that on Main is an ANR waiting for a slow `su`.
     */
    suspend fun ensureRunning() {
        try {
            ensureRunningLocked()
        } catch (error: CancellationException) {
            throw error
        } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
            Timber.w(error, "Preview runtime failed to start")
            runCatching { process.stop() }
            _slot.value = null
            _state.value = PreviewNodeState()
        }
    }

    private suspend fun ensureRunningLocked() =
        withContext(Dispatchers.IO) {
            var requestGeneration = generation.get()
            mutex.withLock {
                try {
                    if (generation.get() != requestGeneration) return@withLock
                    val spec = factory.createActiveSpec()
                    // An unmodified profile may open listeners or take over routes. Use only the
                    // document preview while passthrough is enabled.
                    if (spec.passthrough) {
                        reset()
                        return@withLock
                    }
                    val compiled = pipeline.compile(spec)
                    val channel = networkSettings.controlChannel.value
                    val runtimeFingerprint = "${compiled.fingerprint}:${channel.name}"
                    if (generation.get() != requestGeneration) return@withLock
                    if (process.isAlive() && _state.value.ready && _state.value.fingerprint == runtimeFingerprint) {
                        return@withLock
                    }
                    if (!process.isAlive() || _state.value.fingerprint != runtimeFingerprint) {
                        if (generation.get() != requestGeneration) return@withLock
                        requestGeneration = generation.incrementAndGet()
                        delayOverlay.clear()
                        _slot.value = null
                        process.start(compiled.finalYaml, spec.profileDir, channel)
                        if (generation.get() != requestGeneration) {
                            process.stop()
                            return@withLock
                        }
                    }
                    val groups = awaitGroups(requestGeneration)
                    if (groups == null) {
                        if (generation.get() == requestGeneration) process.stop()
                        return@withLock
                    }
                    if (generation.get() == requestGeneration && process.isAlive()) {
                        _slot.value = CoreSlot(owner = RuntimeOwner.Preview, phase = RuntimePhase.Running)
                        _state.value = PreviewNodeState(fingerprint = runtimeFingerprint, groups = groups, ready = true)
                        delayStore.publishProxyGroups(groups)
                    }
                } catch (error: CancellationException) {
                    if (_slot.value == null && generation.get() == requestGeneration) process.stop()
                    throw error
                }
            }
        }

    /** Never wait for config compilation or a controller readiness retry on the real-core handoff. */
    fun stop() {
        generation.incrementAndGet()
        delayOverlay.clear()
        _slot.value = null
        process.stop()
    }

    fun reset() {
        stop()
        _state.value = PreviewNodeState()
    }

    /** Preview is read-only for selection, but mihomo's delay probes are safe and useful here. */
    suspend fun healthCheck(group: String, onProgress: (Int, Int) -> Unit) = runDelayTests(onProgress) { listOf(group) }

    suspend fun healthCheckAll(onProgress: (Int, Int) -> Unit) =
        runDelayTests(onProgress) { proxiesByGroup -> proxiesByGroup.keys.toList() }

    suspend fun healthCheckProxy(proxyName: String): Int {
        val previewGeneration = generation.get()
        return mutex.withLock {
            withContext(Dispatchers.Default) {
                if (!isCurrentGeneration(previewGeneration)) return@withContext -1
                val measured = process.controller().healthCheckProxy(proxyName)
                val batch = mapOf(proxyName to measured)
                recordDirectDelays(previewGeneration, batch)
                commitDirectDelays(previewGeneration, batch)
                measured
            }
        }
    }

    suspend fun refreshGroup(name: String, sort: ProxySort) {
        val previewGeneration = generation.get()
        mutex.withLock {
            if (!isCurrentGeneration(previewGeneration)) return@withLock
            val refreshed = mergeReportedDelays(listOf(process.controller().queryProxyGroup(name, sort))).first()
            if (!isCurrentGeneration(previewGeneration)) return@withLock
            val previous = _state.value
            val merged =
                previous.groups.let { groups ->
                    if (groups.none { it.name == name }) groups + refreshed
                    else groups.map { group -> if (group.name == name) refreshed else group }
                }
            _state.value = previous.copy(groups = merged, ready = true)
            delayStore.publishProxyGroups(merged)
        }
    }

    private suspend fun refreshGroups(previewGeneration: Long) {
        val incoming = process.controller().queryAllProxyGroups()
        if (!isCurrentGeneration(previewGeneration)) {
            return
        }
        val previous = _state.value
        val merged = mergeReportedDelays(incoming)
        _state.value = previous.copy(groups = merged, ready = true)
        delayStore.publishProxyGroups(merged)
    }

    /** Keep a direct delay probe from being overwritten by the controller's lagging history. */
    private fun mergeReportedDelays(incoming: List<ProxyGroup>): List<ProxyGroup> {
        delayOverlay.prune(membersByGroup(incoming.map { group -> group.name to group.proxies }))
        return incoming
            .map { group ->
                group.copy(
                    proxies =
                        group.proxies.map { proxy ->
                            proxy.copy(
                                delay =
                                    delayOverlay.mergeDelay(
                                        groupName = group.name,
                                        proxyName = proxy.name,
                                        reportedDelay = proxy.delay,
                                    )
                            )
                        }
                )
            }
            .let(delayOverlay::paintProxyGroups)
    }

    /** Refreshes the groups under the lock, then probes outside it so selection reads stay live. */
    private suspend fun runDelayTests(
        onProgress: (Int, Int) -> Unit,
        groupNames: (proxiesByGroup: Map<String, List<Proxy>>) -> List<String>,
    ) {
        val previewGeneration = generation.get()
        val (controller, proxiesByGroup) =
            withContext(Dispatchers.Default) {
                mutex.withLock {
                    if (!isCurrentGeneration(previewGeneration)) return@withContext null
                    refreshGroups(previewGeneration)
                    if (!isCurrentGeneration(previewGeneration)) return@withContext null
                    process.controller() to _state.value.groups.associate { it.name to it.proxies }
                }
            } ?: return
        withContext(Dispatchers.IO) {
            runCatching { controller.warmUpProviderSnapshot() }
                .onFailure { error -> if (error is CancellationException) throw error }
        }
        val measured =
            withContext(Dispatchers.Default) {
                ProxyDelayTestSession(
                        targets = planProxyDelayTests(groupNames(proxiesByGroup), proxiesByGroup),
                        isActive = { isCurrentGeneration(previewGeneration) },
                        onResult = { batch -> recordDirectDelays(previewGeneration, batch) },
                        measureNode = { proxyName -> controller.healthCheckProxy(proxyName) },
                        measureGroup = { groupName -> controller.healthCheck(groupName) },
                    )
                    .run(onProgress)
            } ?: return
        mutex.withLock { commitDirectDelays(previewGeneration, measured) }
    }

    /** Publishes one measured batch to the live flows and shields it from stale snapshots. */
    @Synchronized
    private fun recordDirectDelays(
        previewGeneration: Long,
        delays: Map<String, Int>,
    ) {
        if (!isCurrentGeneration(previewGeneration)) return
        val measured = delays.filterValues { delay -> delay != 0 }
        if (measured.isEmpty()) return
        val currentGroups = _state.value.groups
        if (currentGroups.isNotEmpty()) {
            val index = proxyGroupIndex(currentGroups)
            val affectedMembers = HashMap<String, MutableSet<String>>()
            measured.keys.forEach { name ->
                index[name]?.forEach { groupIndex ->
                    affectedMembers.getOrPut(currentGroups[groupIndex].name) { mutableSetOf() } += name
                }
            }
            if (affectedMembers.isNotEmpty()) delayOverlay.recordDelays(measured, affectedMembers)
        }
        delayStore.apply(measured)
    }

    private fun proxyGroupIndex(groups: List<ProxyGroup>): Map<String, List<Int>> {
        if (indexedGroups !== groups) {
            val index = HashMap<String, MutableList<Int>>()
            groups.forEachIndexed { groupIndex, group ->
                group.proxies.forEach { proxy -> index.getOrPut(proxy.name) { mutableListOf() } += groupIndex }
            }
            indexedGroups = groups
            proxyToGroupIndex = index
        }
        return proxyToGroupIndex
    }

    /** Folds a finished run into the immutable preview group list exactly once, then republishes. */
    @Synchronized
    private fun commitDirectDelays(
        previewGeneration: Long,
        measured: Map<String, Int>,
    ) {
        if (!isCurrentGeneration(previewGeneration)) return
        val previous = _state.value
        val merged =
            if (measured.isEmpty()) {
                previous.groups
            } else {
                previous.groups.map { group -> group.copy(proxies = group.proxies.withDelays(measured)) }
            }
        val painted = delayOverlay.paintProxyGroups(merged)
        _state.value = previous.copy(groups = painted)
        delayStore.publishProxyGroups(painted)
    }

    private fun isCurrentGeneration(previewGeneration: Long): Boolean =
        generation.get() == previewGeneration && process.isAlive()

    private suspend fun awaitGroups(requestGeneration: Long): List<ProxyGroup>? =
        withTimeoutOrNull(CONTROLLER_READY_TIMEOUT_MS) {
            var groups: List<ProxyGroup>? = null
            while (groups == null) {
                currentCoroutineContext().ensureActive()
                if (generation.get() != requestGeneration || !process.isAlive()) return@withTimeoutOrNull null
                groups =
                    runCatching { process.probeAllProxyGroups() }
                        .onFailure { error -> if (error is CancellationException) throw error }
                        .getOrNull()
                if (groups == null) delay(CONTROLLER_RETRY_MS)
            }
            groups
        }

    private companion object {
        const val CONTROLLER_READY_TIMEOUT_MS = 8_000L
        const val CONTROLLER_RETRY_MS = 120L
        const val PREVIEW_WATCH_MS = 1_000L
    }
}
