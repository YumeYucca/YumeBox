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

package com.github.yumeyucca.yumebox.runtime.service

import android.content.BroadcastReceiver
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.net.VpnService
import android.os.SystemClock
import android.service.quicksettings.TileService
import androidx.core.content.ContextCompat
import com.github.yumeyucca.yumebox.core.model.ProxySort
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.runtime.StartupTaskCoordinator
import com.github.yumeyucca.yumebox.core.runtime.requireBuiltinGeoAssets
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.data.store.RemoteControllerStore
import com.github.yumeyucca.yumebox.domain.model.ProxyDelayStore
import com.github.yumeyucca.yumebox.runtime.api.AppVisibilityTracker
import com.github.yumeyucca.yumebox.runtime.api.CoreSlot
import com.github.yumeyucca.yumebox.runtime.api.Intents
import com.github.yumeyucca.yumebox.runtime.api.PreviewNodeState
import com.github.yumeyucca.yumebox.runtime.api.PreviewRuntimeControl
import com.github.yumeyucca.yumebox.runtime.api.RuntimeControl
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.api.RuntimePhase
import com.github.yumeyucca.yumebox.runtime.api.RuntimeRoute
import com.github.yumeyucca.yumebox.runtime.api.RuntimeRouteResolver
import com.github.yumeyucca.yumebox.runtime.api.RuntimeStartSource
import com.github.yumeyucca.yumebox.runtime.api.RuntimeState
import com.github.yumeyucca.yumebox.runtime.api.RuntimeStateMachine
import com.github.yumeyucca.yumebox.runtime.api.VpnPermissionRequired
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.core.CoreArtifacts
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonProbe
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonState
import com.github.yumeyucca.yumebox.runtime.service.log.RuntimeLog
import com.github.yumeyucca.yumebox.runtime.service.preview.PreviewRuntimeManager
import com.github.yumeyucca.yumebox.runtime.service.profile.ImportedDao
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileNameUtils
import com.github.yumeyucca.yumebox.runtime.service.session.ProfileRuntimeConfig
import com.github.yumeyucca.yumebox.runtime.service.session.ReloadRejectedException
import com.github.yumeyucca.yumebox.runtime.service.session.RootRuntime
import com.github.yumeyucca.yumebox.runtime.service.session.SessionRuntimeSpecFactory
import java.util.UUID
import java.util.concurrent.atomic.AtomicBoolean
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import timber.log.Timber

/**
 * The single owner of the local core lifecycle, in-process for every caller (UI, tile, boot, Wi-Fi automation, config
 * changes). Operations run one at a time through [operations], so a caller that goes away never leaves a half-started
 * core behind, and [state] is the only source of truth — nothing is inferred from service liveness or persisted phase
 * slots.
 */
class RuntimeCoordinator(
    context: Context,
    val delayStore: ProxyDelayStore,
    private val remoteControllerStore: RemoteControllerStore,
    private val networkSettingsStore: NetworkSettingsStore,
    private val serviceStore: ServiceStore,
    private val importedDao: ImportedDao,
    private val runtimeStatus: RuntimeStatus,
    private val specFactory: SessionRuntimeSpecFactory,
    private val rootRuntime: RootRuntime,
    private val artifacts: CoreArtifacts,
    private val appVisibilityTracker: AppVisibilityTracker,
    private val rootDaemonState: RootDaemonState,
    private val rootDaemonProbe: RootDaemonProbe,
    private val failureRecord: RuntimeFailureRecord,
    private val startupTasks: StartupTaskCoordinator,
) : RuntimeControl, PreviewRuntimeControl {
    private val TAG = "RuntimeCoordinator"
    private val VPN_ATTACH_TIMEOUT_MS = 10_000L
    private val VPN_DESTROY_TIMEOUT_MS = 3_000L
    private val CORE_WATCH_INTERVAL_MS = 500L
    private val RELOAD_DEBOUNCE_MS = 150L
    private val BACKEND_UNAVAILABLE = "runtime backend unavailable"
    private val STOP_FAILED = "runtime stop failed"

    private val context: Context = context.applicationContext

    private val scope =
        CoroutineScope(
            SupervisorJob() +
                Dispatchers.Default +
                CoroutineExceptionHandler { _, error ->
                    Timber.e(error, "Uncaught failure in RuntimeCoordinator scope")
                }
        )

    /**
     * All runtime mutations, executed by [operationLoop] one at a time.
     *
     * This replaces the old `Mutex` + `reloadLock` pair: the queue is the serialization point, and only the loop writes
     * [state], so a command cannot observe a half-finished transition.
     */
    private val operations = Channel<Operation<*>>(Channel.UNLIMITED)
    private val reloadRequests = Channel<Long>(Channel.CONFLATED)
    private val bootstrapRequested = AtomicBoolean(false)
    private var bootstrapped = false
    private val stateMachine = RuntimeStateMachine()

    /** The started TunService instance, from onStartCommand until onDestroy. */
    @Volatile private var vpnService: TunService? = null

    /** The instance whose session currently carries the VPN core. */
    @Volatile private var activeVpn: TunService? = null

    /** The startup document is kept in memory, including any verified original recovered on reattach. */
    private var rootConfig: ProfileRuntimeConfig? = null

    @Volatile private var vpnAttach: CompletableDeferred<TunService>? = null

    /**
     * Set when a start gives up on its in-flight service request (stop or attach timeout). The service can still be
     * created afterwards; it must be finished instead of being adopted as a system-redelivered start.
     */
    @Volatile private var abandonVpnAttach = false

    @Volatile private var vpnDestroy: VpnDestroyLatch? = null

    /** Links an awaited onDestroy to the exact TunService instance; a stale destroy callback cannot complete it. */
    private class VpnDestroyLatch(val service: TunService) {
        val done = CompletableDeferred<Unit>()
    }

    @Volatile private var startJob: Job? = null

    private var watchJob: Job? = null

    /** elapsedRealtime right before the running owner last read its spec. */
    @Volatile private var specReadAt = 0L
    private val publicState = stateMachine.state

    /**
     * The inspect-only runtime, owned here instead of by the UI.
     *
     * Its lifecycle used to be driven from `ProxyFacade`: foreground visibility and the published snapshot decided when
     * the preview process started and stopped, so the UI could start a core process on its own. The same inputs now
     * feed [observePreviewRuntime], and callers only use the operations below.
     */
    private val preview: PreviewRuntimeManager by lazy {
        PreviewRuntimeManager(
            context,
            delayStore,
            serviceStore,
            networkSettingsStore,
            importedDao,
            specFactory,
            artifacts,
            rootDaemonProbe,
        )
    }

    override val nodeState: StateFlow<PreviewNodeState>
        get() = preview.state

    override val runtimeState: StateFlow<RuntimeState>
        get() = state

    /**
     * One answer to "who owns the runtime": the remote controller, a local core, or nobody.
     *
     * Preview gating used to re-derive this from the store on every state emission, so a remote attach that published
     * no local state never woke the loop. [route] observes both inputs.
     */
    override val route: StateFlow<RuntimeRoute> =
        combine(state, remoteControllerStore.observeActive()) { runtime, remote ->
                RuntimeRouteResolver.resolve(runtime, remote)
            }
            .stateIn(scope, SharingStarted.Eagerly, RuntimeRoute.Idle)

    /**
     * [route] read synchronously. Controller routing cannot wait for the next dispatch: an attach writes the store
     * before it connects the remote backend, so a query made from that coroutine must already see
     * [RuntimeRoute.Remote]. The flow stays the observable projection for preview gating.
     */
    override fun routeNow(): RuntimeRoute = RuntimeRouteResolver.resolve(state.value, remoteControllerStore.isActive())

    init {
        remoteControllerStore.controllerAttached.set(false)
        remoteControllerStore.takePausedLocal()
        scope.launch { operationLoop() }
        scope.launch { reloadLoop() }
        scope.launch { observeOverridePolicy() }
        scope.launch { observePreviewRuntime() }
        scope.launch {
            preview.slot.collect { slot ->
                stateMachine.publishPreview(slot)
            }
        }
    }

    /** First access reattaches a surviving root daemon or restores the last failure. */
    override val state: StateFlow<RuntimeState>
        get() {
            if (bootstrapRequested.compareAndSet(false, true)) {
                scope.launch { runOp {} }
            }
            return publicState
        }

    /** Stops the preview process; blocking, so UI callers hop to IO first. */
    override fun stopPreview() {
        preview.stop()
    }

    override suspend fun ensurePreviewRunning() {
        if (!appVisibilityTracker.isForeground.value || !usePreviewForNodes()) return
        preview.ensureRunning()
    }

    override suspend fun refreshPreviewGroup(name: String, sort: ProxySort) = preview.refreshGroup(name, sort)

    override suspend fun previewHealthCheck(group: String, onProgress: (Int, Int) -> Unit) =
        preview.healthCheck(group, onProgress)

    override suspend fun previewHealthCheckAll(onProgress: (Int, Int) -> Unit) = preview.healthCheckAll(onProgress)

    override suspend fun previewHealthCheckProxy(proxyName: String): Int = preview.healthCheckProxy(proxyName)

    /**
     * Resume or stop the preview after any lifecycle/config change. A profile removal or a real-core start must not
     * leave an unreferenced child process behind just because the route did not emit.
     */
    override suspend fun resumePreviewWhenEligible() {
        if (!appVisibilityTracker.isForeground.value || !usePreviewForNodes()) {
            withContext(Dispatchers.IO) { preview.stop() }
            return
        }
        preview.ensureRunning()
    }

    /** Whether the node list should be served by the inspect-only process. */
    override suspend fun usePreviewForNodes(): Boolean =
        !networkSettingsStore.disableAllOverride.value &&
            routeNow() == RuntimeRoute.Idle &&
            withContext(Dispatchers.IO) { preview.hasActiveProfile() }

    private fun observePreviewRuntime() {
        scope.launch {
            combine(appVisibilityTracker.isForeground, route, networkSettingsStore.disableAllOverride.state) {
                    foreground,
                    current,
                    passthrough ->
                    Triple(foreground, current, passthrough)
                }
                .collectLatest { (foreground, currentRoute, passthrough) ->
                    when {
                        passthrough -> withContext(Dispatchers.IO) { preview.reset() }
                        !foreground || currentRoute != RuntimeRoute.Idle ->
                            withContext(Dispatchers.IO) { preview.stop() }
                        !withContext(Dispatchers.IO) { preview.hasActiveProfile() } ->
                            withContext(Dispatchers.IO) { preview.reset() }
                        else ->
                            runCatching { preview.ensureRunning() }
                                .onFailure { error ->
                                    if (error is CancellationException) throw error
                                    Timber.w(error, "Preview runtime unavailable")
                                }
                    }
                }
        }
    }

    override suspend fun start(
        mode: RunMode,
        source: RuntimeStartSource,
    ) {
        try {
            runOp { startOperation(mode, source) }
        } catch (error: CancellationException) {
            currentCoroutineContext().ensureActive()
        }
    }

    override suspend fun stop(reason: String?) {
        startJob?.cancel()
        runOp { stopOperation(reason) }
    }

    override suspend fun reload() = runOp { reloadOperation(changedAt = null) }

    override suspend fun verify() = runOp { verifyOperation() }

    /** Read after any pending reload or rollback. A fresh compile must not hold up start/stop operations. */
    suspend fun profileRuntimeConfig(uuid: UUID): ProfileRuntimeConfig {
        val loaded = runOp {
            val current = publicState.value
            if (current.phase != RuntimePhase.Running) return@runOp null
            when (current.owner) {
                RuntimeOwner.VpnService -> activeVpn?.session?.loadedConfig
                RuntimeOwner.RootDaemon -> rootConfig
                else -> null
            }
        }
        if (loaded?.profileUuid == uuid.toString()) return loaded
        return specFactory.compileForDisplay(uuid)
    }

    private suspend fun <T> runOp(block: suspend () -> T): T {
        val result = CompletableDeferred<T>()
        operations.send(Operation(block, result))
        return result.await()
    }

    /**
     * The only consumer of [operations]. Each command runs in its own child job so [stop] can cancel an in-flight start
     * without cancelling the coordinator itself.
     */
    private suspend fun operationLoop() {
        for (operation in operations) {
            @Suppress("UNCHECKED_CAST") val typed = operation as Operation<Any?>
            val job = scope.async {
                bootstrapRuntime()
                typed.block()
            }
            try {
                job.join()
                try {
                    typed.result.complete(job.await())
                } catch (error: CancellationException) {
                    typed.result.cancel(error)
                } catch (@Suppress("TooGenericExceptionCaught") error: Throwable) {
                    typed.result.completeExceptionally(error)
                }
            } catch (error: CancellationException) {
                typed.result.cancel(error)
                currentCoroutineContext().ensureActive()
            } catch (@Suppress("TooGenericExceptionCaught") error: Throwable) {
                typed.result.completeExceptionally(error)
            }
        }
    }

    /**
     * Config changes are conflated, debounced, then dispatched through [runOp]. The channel buffers a change that
     * arrives before this loop starts, which the old synchronized debounce job could lose.
     */
    private suspend fun reloadLoop() {
        for (first in reloadRequests) {
            var latest = first
            delay(RELOAD_DEBOUNCE_MS)
            while (true) {
                val next = reloadRequests.tryReceive().getOrNull() ?: break
                latest = maxOf(latest, next)
            }
            runCatching { runOp { reloadOperation(changedAt = latest) } }
                .onFailure { error ->
                    if (error is CancellationException) currentCoroutineContext().ensureActive()
                    Timber.tag(TAG).w(error, "Config reload failed")
                }
        }
    }

    private suspend fun observeOverridePolicy() {
        networkSettingsStore.disableAllOverride.state.collect {
            if (!bootstrapRequested.get()) return@collect
            runCatching {
                runOp {
                    val current = publicState.value
                    if (current.phase != RuntimePhase.Running) return@runOp
                    val passthrough =
                        when (current.owner) {
                            RuntimeOwner.VpnService -> activeVpn?.session?.isPassthrough
                            RuntimeOwner.RootDaemon ->
                                withContext(Dispatchers.IO) { rootDaemonState.load()?.passthrough }
                            else -> null
                        }
                    if (passthrough != null && passthrough != networkSettingsStore.disableAllOverride.value) {
                        reloadOperation(changedAt = null)
                    }
                }
            }
                .onFailure { error ->
                    if (error is CancellationException) currentCoroutineContext().ensureActive()
                    Timber.tag(TAG).w(error, "Reload after override policy changed failed")
                }
        }
    }

    private class Operation<T>(
        val block: suspend () -> T,
        val result: CompletableDeferred<T>,
    )

    internal fun onVpnServiceStarted(service: TunService) {
        vpnService = service
        val attach = vpnAttach
        attach?.complete(service)
        if (abandonVpnAttach) {
            abandonVpnAttach = false
            if (activeVpn !== service && vpnService === service) vpnService = null
            scope.launch { withContext(Dispatchers.Main) { service.finish() } }
        } else if (attach == null && activeVpn !== service) {
            scope.launch { adoptVpnService(service) }
        }
    }

    internal fun onVpnRevoked(service: TunService) {
        if (activeVpn !== service) return
        scope.launch {
            runCatching { stop("VPN connection revoked by system") }
                .onFailure { error ->
                    if (error is CancellationException) throw error
                    Timber.tag(TAG).w(error, "Revoked session teardown failed")
                }
        }
    }

    internal fun onVpnServiceDestroyed(service: TunService) {
        if (vpnService === service) vpnService = null
        vpnDestroy?.takeIf { it.service === service }?.done?.complete(Unit)
        if (activeVpn === service) {
            scope.launch {
                runOp {
                    if (activeVpn !== service) return@runOp
                    Timber.tag(TAG).w("TunService destroyed while its session was active")
                    if (teardownQuietly(RuntimeOwner.VpnService)) {
                        publish(RuntimeOwner.None, stateMachine.state.value.mode, RuntimePhase.Idle)
                    } else {
                        fail(RunMode.VpnService, STOP_FAILED, RuntimeOwner.VpnService)
                    }
                }
            }
        }
    }

    /** A TunService the system recreated on its own (START_REDELIVER_INTENT) becomes a start. */
    private suspend fun adoptVpnService(service: TunService) {
        runCatching { start(RunMode.VpnService, RuntimeStartSource.System) }
            .onFailure { error ->
                if (error is CancellationException) throw error
                Timber.tag(TAG).w(error, "Recreated TunService not adopted")
            }
        runOp {
            if (activeVpn !== service && vpnService === service) {
                withContext(Dispatchers.Main) { service.finish() }
            }
        }
    }

    private suspend fun bootstrapRuntime() {
        if (bootstrapped) return
        bootstrapped = true
        bootstrapRequested.set(true)
        runCatching { registerConfigReceiver() }
            .onFailure { error ->
                bootstrapped = false
                Timber.tag(TAG).e(error, "Config receiver registration failed; bootstrap will retry")
            }
        val rootMode =
            try {
                withContext(Dispatchers.IO) {
                        runCatching {
                            CoreProcess.reconnectRoot(
                                context,
                                rootDaemonState,
                                rootDaemonProbe,
                                requirePassthrough = networkSettingsStore.disableAllOverride.value,
                            )
                        }
                            .onFailure { error ->
                                if (error is CancellationException) throw error
                                Timber.tag(TAG).w(error, "Root daemon reconnect probe failed")
                            }
                            .getOrNull()
                    }
                    ?.let(RunMode::fromCoreArg)
            } catch (error: CancellationException) {
                bootstrapped = false
                throw error
            }
        if (rootMode != null) {
            val record = rootDaemonState.load()
            rootConfig = recoverRootConfig(record)
            runtimeStatus.currentProfile =
                withContext(Dispatchers.IO) {
                    serviceStore.activeProfile?.let { uuid ->
                        importedDao.queryByUUID(uuid)?.let { ProfileNameUtils.resolveDisplayName(it.name, it.source) }
                    }
                }
            val launchedAt = record?.launchedAt?.takeIf { it > 0L }
            publish(RuntimeOwner.RootDaemon, rootMode, RuntimePhase.Running, startedAt = launchedAt)
            try {
                RootForegroundService.start(context)
            } catch (_: Throwable) {}
            onRunning(RuntimeOwner.RootDaemon)
            return
        }
        failureRecord.load()?.let { failure ->
            publish(
                RuntimeOwner.None,
                failure.mode,
                RuntimePhase.Failed,
                lastError = failure.error,
            )
        }
    }

    private suspend fun recoverRootConfig(record: RootDaemonState.Record?): ProfileRuntimeConfig? {
        if (record?.passthrough != true) return null
        val profileUuid = record.profileUuid ?: return null
        val digest = record.configDigest ?: return null
        val original =
            try {
                specFactory.compileForDisplay(UUID.fromString(profileUuid), passthrough = true)
            } catch (error: CancellationException) {
                throw error
            } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
                return null
            }
        if (RootDaemonState.configDigest(original.yaml.toByteArray(Charsets.UTF_8)) != digest) return null
        return ProfileRuntimeConfig(original.profileUuid, original.yaml)
    }

    private suspend fun startOperation(
        mode: RunMode,
        source: RuntimeStartSource,
    ) {
        val previous = stateMachine.state.value
        if (previous.phase == RuntimePhase.Running && previous.mode == mode) return
        if (routeNow() == RuntimeRoute.Remote && source != RuntimeStartSource.ControllerFallback) {
            RuntimeLog.writer(context, mode)
                .i(RuntimeLog.Type.Launcher, "skipped: remote controller active source=$source")
            return
        }
        if (mode == RunMode.VpnService) {
            VpnService.prepare(context)?.let { throw VpnPermissionRequired(it) }
        }
        startupTasks.awaitWarmup()
        if (!networkSettingsStore.disableAllOverride.value) context.requireBuiltinGeoAssets()
        if (routeNow() == RuntimeRoute.Remote && source != RuntimeStartSource.ControllerFallback) return

        val owner = ownerOf(mode)
        val swapsRoot = owner == RuntimeOwner.RootDaemon && previous.owner == RuntimeOwner.RootDaemon
        if (previous.owner != RuntimeOwner.None && !swapsRoot) {
            publish(
                previous.owner,
                previous.mode,
                RuntimePhase.Stopping,
                startedAt = previous.startedAt,
            )
            if (!teardownQuietly(previous.owner)) {
                val failedMode = previous.mode ?: mode
                fail(failedMode, STOP_FAILED, previous.owner)
                error("$STOP_FAILED before starting $mode")
            }
        }
        launchSlot(owner, mode, source, previous, swapsRoot)
    }

    /** [swapsRoot]: [previous] is a root daemon that keeps serving until the new exec. */
    private suspend fun launchSlot(
        owner: RuntimeOwner,
        mode: RunMode,
        source: RuntimeStartSource,
        previous: RuntimeState,
        swapsRoot: Boolean,
        reloading: Boolean = false,
    ) {
        failureRecord.clear()
        startJob = currentCoroutineContext()[Job]
        val startedAt = System.currentTimeMillis()
        specReadAt = SystemClock.elapsedRealtime()
        publish(
            RuntimeState(
                real =
                    CoreSlot(
                        owner = owner,
                        mode = mode,
                        phase = RuntimePhase.Starting,
                        startedAt = startedAt,
                    ),
                reloading = reloading,
            )
        )
        try {
            when (owner) {
                RuntimeOwner.VpnService -> {
                    startVpn(source)
                }

                else -> {
                    RootForegroundService.start(context)
                    rootConfig = withContext(Dispatchers.IO) { rootRuntime.start(context, mode) }
                }
            }
            publish(owner, mode, RuntimePhase.Running, startedAt = startedAt)
            if (routeNow() == RuntimeRoute.Remote && source != RuntimeStartSource.ControllerFallback) {
                Timber.tag(TAG).i("Remote controller attached during %s start; stopping local core", owner)
                if (teardownQuietly(owner)) {
                    publish(RuntimeOwner.None, mode, RuntimePhase.Idle)
                } else {
                    fail(mode, STOP_FAILED, owner)
                }
                return
            }
            onRunning(owner)
        } catch (error: CancellationException) {
            withContext(NonCancellable) {
                if (!keepServingRoot(swapsRoot, previous, lastError = null)) {
                    val tornDown = teardownQuietly(owner)
                    if (tornDown) {
                        publish(RuntimeOwner.None, mode, RuntimePhase.Idle)
                    } else {
                        fail(mode, STOP_FAILED, owner)
                    }
                }
            }
            throw error
        } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
            val message = error.message?.takeIf(String::isNotBlank) ?: "runtime start failed"
            if (!keepServingRoot(swapsRoot, previous, lastError = message)) {
                val tornDown = teardownQuietly(owner)
                fail(mode, message, if (tornDown) RuntimeOwner.None else owner)
            }
            throw error
        } finally {
            startJob = null
        }
    }

    /** A root swap that failed before its exec leaves the previous daemon serving. */
    private suspend fun keepServingRoot(
        swapsRoot: Boolean,
        previous: RuntimeState,
        lastError: String?,
    ): Boolean {
        if (!swapsRoot) return false
        val canKeepServing =
            withContext(Dispatchers.IO) {
                val allowed =
                    !networkSettingsStore.disableAllOverride.value || rootDaemonState.load()?.passthrough == true
                allowed && rootDaemonProbe.trackedAlive()
            }
        if (!canKeepServing) return false
        publish(
            RuntimeOwner.RootDaemon,
            previous.mode,
            RuntimePhase.Running,
            startedAt = previous.startedAt,
            lastError = lastError,
        )
        onRunning(RuntimeOwner.RootDaemon)
        return true
    }

    private suspend fun startVpn(source: RuntimeStartSource) {
        RuntimeLog.writer(context, RuntimeLog.Source.LocalTun)
            .beginSession(RuntimeLog.Type.Launcher, "request start source=$source mode=VpnService")
        val service = vpnService ?: awaitVpnService()
        activeVpn = service
        val spec = withContext(Dispatchers.IO) { specFactory.createVpnSpec() }
        service.session.start(spec)
        runtimeStatus.currentProfile = spec.profileName
    }

    private suspend fun awaitVpnService(): TunService {
        val attach = CompletableDeferred<TunService>()
        abandonVpnAttach = false
        vpnAttach = attach
        try {
            ContextCompat.startForegroundService(context, Intent(context, TunService::class.java))
            return withTimeoutOrNull(VPN_ATTACH_TIMEOUT_MS) { attach.await() }
                ?: error("TunService did not attach within ${VPN_ATTACH_TIMEOUT_MS}ms")
        } catch (error: Exception) {
            abandonVpnAttach = true
            throw error
        } finally {
            vpnAttach = null
        }
    }

    private suspend fun stopOperation(reason: String?) {
        val current = stateMachine.state.value
        if (current.owner == RuntimeOwner.None) {
            if (reason != null) publish(RuntimeOwner.None, current.mode, RuntimePhase.Idle, lastError = reason)
            return
        }
        failureRecord.clear()
        publish(current.owner, current.mode, RuntimePhase.Stopping, startedAt = current.startedAt)
        var stopped = false
        try {
            withContext(NonCancellable) { teardownSlot(current.owner) }
            stopped = true
        } catch (error: CancellationException) {
            throw error
        } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
            val message = STOP_FAILED + ": " + (error.message ?: error.javaClass.simpleName)
            val mode = current.mode
            if (mode != null) {
                fail(mode, message, current.owner)
            } else {
                publish(RuntimeOwner.None, null, RuntimePhase.Failed, lastError = message)
            }
            throw error
        } finally {
            if (stopped) publish(RuntimeOwner.None, current.mode, RuntimePhase.Idle, lastError = reason)
        }
    }

    /** [changedAt]: when the triggering config change arrived; null for an explicit reload. */
    private suspend fun reloadOperation(changedAt: Long?) {
        if (routeNow() == RuntimeRoute.Remote) return
        val current = stateMachine.state.value
        if (current.phase != RuntimePhase.Running) return
        val mode = current.mode ?: return
        val activeProfile = serviceStore.activeProfile
        if (activeProfile == null || !withContext(Dispatchers.IO) { importedDao.exists(activeProfile) }) {
            stopOperation("active profile is no longer available")
            return
        }
        if (changedAt != null && changedAt < specReadAt) return
        when (current.owner) {
            RuntimeOwner.VpnService -> {
                reloadVpn(current, mode)
            }

            RuntimeOwner.RootDaemon -> {
                try {
                    launchSlot(
                        RuntimeOwner.RootDaemon,
                        mode,
                        RuntimeStartSource.System,
                        current,
                        swapsRoot = true,
                        reloading = true,
                    )
                } catch (error: CancellationException) {
                    throw error
                } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
                    Timber.tag(TAG).w(error, "Root reload failed")
                } finally {
                    val latest = stateMachine.state.value
                    if (latest.reloading) publish(latest.copy(reloading = false))
                }
            }

            else -> {}
        }
    }

    private suspend fun reloadVpn(
        current: RuntimeState,
        mode: RunMode,
    ) {
        val service = activeVpn ?: return
        publish(current.copy(reloading = true))
        specReadAt = SystemClock.elapsedRealtime()
        startJob = currentCoroutineContext()[Job]
        try {
            val spec = withContext(Dispatchers.IO) { specFactory.createVpnSpec() }
            if (!spec.passthrough) startupTasks.awaitWarmup()
            service.session.reload(spec)
            runtimeStatus.currentProfile = spec.profileName
            publish(current.copy(reloading = false, real = current.real.copy(lastError = null)))
        } catch (error: ReloadRejectedException) {
            if (networkSettingsStore.disableAllOverride.value && !error.restored.passthrough) {
                val tornDown = teardownQuietly(RuntimeOwner.VpnService)
                fail(
                    mode,
                    error.message ?: "runtime reload failed",
                    if (tornDown) RuntimeOwner.None else RuntimeOwner.VpnService,
                )
                return
            }
            serviceStore.activeProfile = UUID.fromString(error.restored.profileUuid)
            runtimeStatus.currentProfile = error.restored.profileName
            publish(current.copy(reloading = false, real = current.real.copy(lastError = error.message)))
        } catch (error: CancellationException) {
            throw error
        } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
            Timber.tag(TAG).e(error, "VPN reload failed and nothing is serving")
            val tornDown = teardownQuietly(RuntimeOwner.VpnService)
            fail(
                mode,
                error.message ?: "runtime reload failed",
                if (tornDown) RuntimeOwner.None else RuntimeOwner.VpnService,
            )
        } finally {
            val latest = stateMachine.state.value
            if (latest.reloading) publish(latest.copy(reloading = false))
            startJob = null
        }
    }

    private suspend fun verifyOperation() {
        val current = stateMachine.state.value
        if (current.phase != RuntimePhase.Running || current.reloading) return
        val alive =
            when (current.owner) {
                RuntimeOwner.VpnService -> CoreProcess.isLocalCoreAlive()
                RuntimeOwner.RootDaemon -> withContext(Dispatchers.IO) { rootDaemonProbe.isAlive() }
                else -> true
            }
        if (alive) return
        Timber.tag(TAG).w("%s core vanished", current.owner)
        if (teardownQuietly(current.owner)) {
            publish(
                RuntimeOwner.None,
                current.mode,
                RuntimePhase.Idle,
                lastError = BACKEND_UNAVAILABLE,
            )
        } else {
            val mode = current.mode
            if (mode != null) fail(mode, STOP_FAILED, current.owner)
            else publish(current.owner, mode, RuntimePhase.Failed, lastError = STOP_FAILED)
        }
    }

    private fun onRunning(owner: RuntimeOwner) {
        watchJob?.cancel()
        watchJob = if (owner == RuntimeOwner.VpnService) watchVpnCore() else null
    }

    /** The VPN child has no other exit signal; a dead pid turns the session into Failed. */
    private fun watchVpnCore(): Job =
        scope.launch(Dispatchers.IO) {
            while (isActive) {
                delay(CORE_WATCH_INTERVAL_MS)
                if (CoreProcess.isLocalCoreAlive()) continue
                val reason =
                    "core process exited unexpectedly" + (CoreProcess.coreLogTail(context)?.let { ": $it" }.orEmpty())
                scope.launch { runOp { failIfVpnCoreDead(reason) } }
                return@launch
            }
        }

    /** Re-checked under the lock: a reload has no child for a moment by design. */
    private suspend fun failIfVpnCoreDead(reason: String) {
        val current = stateMachine.state.value
        if (current.owner != RuntimeOwner.VpnService || current.phase != RuntimePhase.Running) {
            return
        }
        if (current.reloading) {
            watchJob?.cancel()
            watchJob = watchVpnCore()
            return
        }
        if (CoreProcess.isLocalCoreAlive()) {
            watchJob?.cancel()
            watchJob = watchVpnCore()
            return
        }
        val tornDown = teardownQuietly(RuntimeOwner.VpnService)
        fail(RunMode.VpnService, reason, if (tornDown) RuntimeOwner.None else RuntimeOwner.VpnService)
    }

    private suspend fun teardownSlot(owner: RuntimeOwner) {
        watchJob?.cancel()
        watchJob = null
        when (owner) {
            RuntimeOwner.VpnService -> {
                stopVpnSlot()
            }

            RuntimeOwner.RootDaemon -> {
                try {
                    withContext(Dispatchers.IO) { CoreProcess.stopRoot(rootDaemonState, rootDaemonProbe) }
                } finally {
                    rootConfig = null
                    RootForegroundService.stop(context)
                }
            }

            else -> {}
        }
    }

    /**
     * [teardownSlot] reports a core it could not stop. Callers still publish their chosen phase, but a caller that
     * would publish Idle must use the result: claiming "off" while the core still owns the tun is worse than a failure.
     */
    private suspend fun teardownQuietly(owner: RuntimeOwner): Boolean =
        try {
            withContext(NonCancellable) { teardownSlot(owner) }
            true
        } catch (error: CancellationException) {
            throw error
        } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
            Timber.tag(TAG).e(error, "Teardown of %s failed", owner)
            false
        }

    /** Returns only after the child core is gone and the TunService instance is destroyed. */
    private suspend fun stopVpnSlot() {
        val service = activeVpn ?: vpnService
        activeVpn = null
        if (service != null) {
            val destroyed =
                if (vpnService === service) {
                    VpnDestroyLatch(service).also { vpnDestroy = it }
                } else {
                    null
                }
            withContext(Dispatchers.IO) { service.session.stop() }
            if (destroyed != null) {
                if (!destroyed.done.isCompleted) {
                    withContext(Dispatchers.Main) { service.finish() }
                    if (withTimeoutOrNull(VPN_DESTROY_TIMEOUT_MS) { destroyed.done.await() } == null) {
                        Timber.tag(TAG).w("TunService did not reach onDestroy in time")
                    }
                }
                if (vpnDestroy === destroyed) vpnDestroy = null
            }
        }
        if (CoreProcess.isLocalCoreAlive()) {
            withContext(Dispatchers.IO) { CoreProcess.killRunning() }
            if (CoreProcess.isLocalCoreAlive()) error("VPN core is still running after SIGKILL")
        }
    }

    private fun fail(
        mode: RunMode,
        message: String,
        owner: RuntimeOwner = RuntimeOwner.None,
    ) {
        Timber.tag(TAG).e("%s runtime failed: %s", mode, message)
        failureRecord.save(mode, message)
        publish(owner, mode, RuntimePhase.Failed, lastError = message)
    }

    private fun publish(
        owner: RuntimeOwner,
        mode: RunMode?,
        phase: RuntimePhase,
        startedAt: Long? = null,
        lastError: String? = null,
    ) {
        publish(
            RuntimeState(
                real =
                    CoreSlot(
                        owner = owner,
                        mode = mode,
                        phase = phase,
                        startedAt = startedAt,
                        lastError = lastError,
                    )
            )
        )
    }

    private fun publish(next: RuntimeState) {
        val previous = stateMachine.state.value
        stateMachine.publish(next)
        if (previous.phase != next.phase || previous.owner != next.owner) {
            Timber.tag(TAG).i("%s %s -> %s %s", previous.owner, previous.phase, next.owner, next.phase)
            requestTileRefresh()
        }
    }

    private fun ownerOf(mode: RunMode): RuntimeOwner =
        when (mode) {
            RunMode.VpnService -> RuntimeOwner.VpnService

            RunMode.Tun,
            RunMode.Ebpf -> RuntimeOwner.RootDaemon
        }

    private fun registerConfigReceiver() {
        val profileChanged = Intents.actionProfileChanged(context.packageName)
        val filter =
            IntentFilter().apply {
                addAction(profileChanged)
                addAction(Intents.actionOverrideChanged(context.packageName))
            }
        ContextCompat.registerReceiver(
            context,
            object : BroadcastReceiver() {
                override fun onReceive(
                    context: Context?,
                    intent: Intent?,
                ) {
                    val affectsRuntime =
                        intent?.action != profileChanged || intent.getBooleanExtra(Intents.EXTRA_AFFECTS_RUNTIME, true)
                    if (affectsRuntime) scheduleReload(SystemClock.elapsedRealtime())
                }
            },
            filter,
            ContextCompat.RECEIVER_NOT_EXPORTED,
        )
    }

    /**
     * Main thread. Bursts of changes collapse into one reload, and a change arriving while a reload is in flight folds
     * into a single follow-up run instead of cancelling nothing and starting a competing reload.
     */
    private fun scheduleReload(changedAt: Long) {
        if (!stateMachine.state.value.active) return
        reloadRequests.trySend(changedAt)
    }

    /** The QS tile only re-reads state while listening; ask the system to bind it now. */
    private fun requestTileRefresh() {
        try {
            TileService.requestListeningState(
                context,
                ComponentName(context, ProxyTileService::class.java),
            )
        } catch (_: Throwable) {}
    }
}
