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

package com.github.yumeyucca.yumebox.screen.settings

import android.app.Application
import androidx.lifecycle.viewModelScope
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.model.TunDnsMode
import com.github.yumeyucca.yumebox.core.util.stateInWhileSubscribed
import com.github.yumeyucca.yumebox.data.controller.NetworkSettingsController
import com.github.yumeyucca.yumebox.data.model.AccessControlMode
import com.github.yumeyucca.yumebox.data.model.TunStack
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsSnapshot
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.data.store.Preference
import com.github.yumeyucca.yumebox.data.store.TunOptionsSnapshot
import com.github.yumeyucca.yumebox.presentation.base.AndroidContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import com.github.yumeyucca.yumebox.runtime.service.root.RootAccessSupport
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.*
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import timber.log.Timber

/**
 * Backs both the run-mode picker ([NetworkSettingsScreen]) and the VpnService options page ([VpnServiceOptionsScreen]).
 * The parallel HTTP run mode is gone, so this exposes the configured mode plus the VpnService knobs.
 */
class NetworkSettingsViewModel(
    application: Application,
    private val settings: NetworkSettingsStore,
    private val controller: NetworkSettingsController,
) :
    AndroidContractStateViewModel<NetworkSettingsUiState, Unit>(
        application,
        NetworkSettingsUiState(network = settings.initialSnapshot()),
    ) {
    private val runMode: Preference<RunMode> = settings.runMode
    private val bypassPrivateNetwork: Preference<Boolean> = settings.bypassPrivateNetwork
    private val dnsHijack: Preference<Boolean> = settings.dnsHijack
    private val allowBypass: Preference<Boolean> = settings.allowBypass
    private val enableIPv6: Preference<Boolean> = settings.enableIPv6
    private val systemProxy: Preference<Boolean> = settings.systemProxy
    private val disableAllOverride: Preference<Boolean> = settings.disableAllOverride
    private val accessControlMode: Preference<AccessControlMode> = settings.accessControlMode

    // Root Tun geometry — its own service-config sub-page ([TunServiceOptionsScreen]).
    private val tunStack: Preference<TunStack> = settings.tunStack
    private val tunAutoRoute: Preference<Boolean> = settings.tunAutoRoute
    private val tunStrictRoute: Preference<Boolean> = settings.tunStrictRoute
    private val tunAutoRedirect: Preference<Boolean> = settings.tunAutoRedirect
    private val tunDnsMode: Preference<TunDnsMode> = settings.tunDnsMode
    private val tunIfName: Preference<String> = settings.tunIfName
    private val tunMtu: Preference<Int> = settings.tunMtu
    // Root availability, probed once on open — gates the Tun card (greyed when false, no toast).
    // Probing constructs the libsu shell, so a rooted device may surface its su prompt here; that
    // grant flow is intended. A non-rooted device fast-fails to false and the root cards stay
    // disabled.
    private val _rootAvailable = MutableStateFlow(false)
    private val _ebpfAvailable = MutableStateFlow(false)
    private val _kernels = MutableStateFlow<List<KernelManager.Kernel>>(emptyList())
    private var kernelFetchJob: kotlinx.coroutines.Job? = null
    private val _kernelOperation = MutableStateFlow<KernelOperation?>(null)
    private val _kernelFailure = MutableStateFlow<KernelFailure?>(null)
    private val _activeKernelId = MutableStateFlow(KernelManager.BUNDLED_ALPHA_ID)
    private val _installedKernels = MutableStateFlow<List<InstalledKernelUi>>(emptyList())

    /** Every network/Tun field, root/eBPF availability, and the kernel picker as one screen state. */
    override val uiState: StateFlow<NetworkSettingsUiState> =
        combine(
                settings.snapshotFlow(),
                combine(_rootAvailable, _ebpfAvailable) { root, ebpf -> root to ebpf },
                combine(
                    _kernels,
                    _kernelOperation,
                    _kernelFailure,
                    _activeKernelId,
                    _installedKernels,
                ) { availableKernels, operation, failure, active, installed ->
                    KernelUiSelection(availableKernels, operation, failure, active, installed)
                },
            ) { network, availability, kernel ->
                NetworkSettingsUiState(
                    network = network,
                    rootAvailable = availability.first,
                    ebpfAvailable = availability.second,
                    kernels = kernel.kernels,
                    kernelOperation = kernel.operation,
                    kernelFailure = kernel.failure,
                    activeKernelId = kernel.active,
                    installedKernels = kernel.installed,
                )
            }
            .stateInWhileSubscribed(
                viewModelScope,
                NetworkSettingsUiState(network = settings.initialSnapshot()),
            )

    init {
        viewModelScope.launch {
            // Everything below reads the kernel directory; none of it may run on the caller's
            // frame (this constructor runs during composition of the settings page).
            _activeKernelId.value = withContext(Dispatchers.IO) { KernelManager.activeKernelId(getApplication()) }
            refreshInstalledKernels()
            _rootAvailable.value = RootAccessSupport.isGranted()
            refreshEbpfAvailability()
        }
    }

    /**
     * Selects the run mode — the single mode key across the runtime. The root Tun cards are disabled in the UI when
     * [NetworkSettingsUiState.rootAvailable] is false, so reaching here for a root mode already implies root was
     * granted.
     */
    fun onRunModeChange(mode: RunMode) {
        if (mode == RunMode.Ebpf && !_ebpfAvailable.value) return
        controller.setRunMode(mode)
    }

    fun onBypassPrivateNetworkChange(enabled: Boolean) {
        controller.setAndRestartIfNeeded(bypassPrivateNetwork, enabled)
    }

    fun onDnsHijackChange(enabled: Boolean) {
        controller.setAndRestartIfNeeded(dnsHijack, enabled)
    }

    fun onAllowBypassChange(enabled: Boolean) {
        controller.setAndRestartIfNeeded(allowBypass, enabled)
    }

    fun onEnableIPv6Change(enabled: Boolean) {
        controller.setAndRestartIfNeeded(enableIPv6, enabled)
    }

    fun onSystemProxyChange(enabled: Boolean) {
        controller.setAndRestartIfNeeded(systemProxy, enabled)
    }

    fun onTunStackChange(value: TunStack) = controller.setAndRestartIfNeeded(tunStack, value)

    fun onTunAutoRouteChange(enabled: Boolean) = controller.setAndRestartIfNeeded(tunAutoRoute, enabled)

    fun onTunStrictRouteChange(enabled: Boolean) = controller.setAndRestartIfNeeded(tunStrictRoute, enabled)

    fun onTunAutoRedirectChange(enabled: Boolean) = controller.setAndRestartIfNeeded(tunAutoRedirect, enabled)

    fun onTunDnsModeChange(value: TunDnsMode) = controller.setAndRestartIfNeeded(tunDnsMode, value)

    fun onTunIfNameChange(value: String) {
        val trimmed = value.trim()
        if (trimmed.isNotEmpty()) controller.setAndRestartIfNeeded(tunIfName, trimmed)
    }

    fun onTunMtuChange(value: Int) {
        if (value in 576..9000) controller.setAndRestartIfNeeded(tunMtu, value)
    }

    fun onAccessControlModeChange(mode: AccessControlMode) {
        controller.setAndRestartIfNeeded(accessControlMode, mode)
    }

    fun onDisableAllOverrideChange(enabled: Boolean) {
        controller.setAndRestartIfNeeded(disableAllOverride, enabled)
    }

    /**
     * [runCatching] for suspending work: the plain version also catches [CancellationException], which turns "this
     * screen is gone" into a reported failure and lets the block run on.
     */
    private suspend fun <T> runCatchingCancellable(block: suspend () -> T): Result<T> =
        try {
            Result.success(block())
        } catch (error: CancellationException) {
            throw error
        } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
            Timber.w(error, "Kernel operation failed")
            Result.failure(error)
        }

    fun refreshKernels() {
        if (_kernelOperation.value != null) return
        // Publish the busy state before the request: the sheet is already presenting in this frame,
        // and a state
        // that arrives one frame later would first show the cached list and then collapse it.
        _kernelOperation.value = KernelOperation.Fetch
        _kernelFailure.value = null
        kernelFetchJob = viewModelScope.launch {
            try {
                runCatchingCancellable {
                    val index = KernelManager.fetchIndex()
                    _activeKernelId.value =
                        withContext(Dispatchers.IO) {
                            KernelManager.activeKernelId(getApplication())
                        }
                    _kernels.value = index.kernels
                }
                    .onFailure {
                        _kernels.value = emptyList()
                        _kernelFailure.value = KernelFailure.Fetch
                    }
            } finally {
                _kernelOperation.value = null
            }
        }
    }

    fun downloadKernels(ids: Set<String>, onFinished: (Boolean) -> Unit = {}) {
        if (_kernelOperation.value != null || ids.isEmpty()) return
        val selected = _kernels.value.filter { it.id in ids }
        if (selected.isEmpty()) return
        viewModelScope.launch {
            _kernelFailure.value = null
            val result =
                try {
                    runCatchingCancellable {
                        selected.forEachIndexed { index, kernel ->
                            _kernelOperation.value = KernelOperation.Install(kernel.id, index + 1, selected.size)
                            withContext(Dispatchers.IO) {
                                KernelManager.install(getApplication(), kernel)
                            }
                        }
                        refreshInstalledKernels()
                    }
                        .onFailure { _kernelFailure.value = KernelFailure.Download }
                } finally {
                    _kernelOperation.value = null
                }
            onFinished(result.isSuccess)
        }
    }

    /**
     * Applies the user's kernel pick. Every branch probes or writes the kernel directory, so the work runs off the
     * caller's frame and [busy][NetworkSettingsUiState.kernelBusy] gates concurrent picks.
     */
    fun selectKernel(id: String) {
        val busy = _kernelOperation.value
        if (busy is KernelOperation.Select || busy is KernelOperation.Install) return
        viewModelScope.launch {
            // A catalog fetch leaves the picker usable; wait for it instead of dropping the pick.
            kernelFetchJob?.join()
            if (_kernelOperation.value != null) return@launch
            _kernelOperation.value = KernelOperation.Select
            try {
                applyKernelSelection(id)
            } finally {
                _kernelOperation.value = null
            }
        }
    }

    private suspend fun applyKernelSelection(id: String) {
        val context = getApplication<Application>()
        val installed =
            withContext(Dispatchers.IO) {
                id == KernelManager.BUNDLED_ALPHA_ID || KernelManager.isInstalled(context, id)
            }
        if (installed) {
            activateKernel(id)
            return
        }
        val kernel = _kernels.value.firstOrNull { it.id == id }
        if (kernel == null) {
            // Neither in the fetched index nor on disk: publish the index so the list offers a
            // kernel that actually exists instead of retrying this pick.
            runCatchingCancellable { KernelManager.fetchIndex() }.onSuccess { _kernels.value = it.kernels }
            return
        }
        runCatchingCancellable {
            withContext(Dispatchers.IO) { KernelManager.install(context, kernel) }
        }
            .onSuccess {
                withContext(Dispatchers.IO) { KernelManager.activate(context, kernel.id) }
                refreshInstalledKernels()
                onKernelActivated(kernel.id)
            }
    }

    private suspend fun activateKernel(id: String) {
        val context = getApplication<Application>()
        runCatchingCancellable {
            withContext(Dispatchers.IO) { KernelManager.activate(context, id) }
        }
            .onSuccess { onKernelActivated(id) }
    }

    /** Pure probe: whether an eBPF kernel is installed and running. It never touches the config. */
    private suspend fun refreshEbpfAvailability() {
        _ebpfAvailable.value =
            _rootAvailable.value && withContext(Dispatchers.IO) { KernelManager.isEbpfKernelActive(getApplication()) }
    }

    /**
     * The configured mode is eBPF but nothing can run it: fall back to a mode this device supports. Only ever reached
     * from a kernel change, so merely opening settings cannot rewrite the stored run mode (and restart the runtime)
     * behind the user's back.
     */
    private suspend fun failOverFromEbpf() {
        if (_ebpfAvailable.value || runMode.value != RunMode.Ebpf) return
        controller.setRunMode(if (_rootAvailable.value) RunMode.Tun else RunMode.VpnService)
    }

    private suspend fun onKernelActivated(id: String) {
        val wasEbpf = runMode.value == RunMode.Ebpf
        _activeKernelId.value = id
        refreshEbpfAvailability()
        failOverFromEbpf()
        // A fallback away from eBPF is itself a mode change: the old process still runs the removed
        // kernel, so it must be restarted into the supported mode rather than left until the next
        // manual start.
        val fellBack = wasEbpf && runMode.value != RunMode.Ebpf
        if (!wasEbpf || _ebpfAvailable.value || fellBack) controller.requestRestartIfRunning()
    }

    /**
     * Reads what is installed once, off the main thread. This is the only source the UI consults: probing the kernel
     * directory reads (and ELF-scans) every candidate, which must not happen during composition or from a non-suspend
     * handler.
     */
    private suspend fun refreshInstalledKernels() {
        _installedKernels.value =
            withContext(Dispatchers.IO) {
                val context = getApplication<Application>()
                KernelManager.installedKernelIds(context).map { id ->
                    InstalledKernelUi(
                        id = id,
                        name = KernelManager.installedName(context, id),
                        commit = KernelManager.installedCommit(context, id),
                    )
                }
            }
    }
}

sealed interface KernelOperation {
    data object Fetch : KernelOperation

    data object Select : KernelOperation

    data class Install(val id: String, val position: Int, val total: Int) : KernelOperation
}

enum class KernelFailure {
    Fetch,
    Download,
}

/** An installed kernel as the settings list shows it: identity, display name, source commit. */
data class InstalledKernelUi(
    val id: String,
    val name: String,
    val commit: String?,
)

data class NetworkSettingsUiState(
    val network: NetworkSettingsSnapshot = NetworkSettingsSnapshot(),
    val rootAvailable: Boolean = false,
    val ebpfAvailable: Boolean = false,
    val kernels: List<KernelManager.Kernel> = emptyList(),
    val kernelOperation: KernelOperation? = null,
    val kernelFailure: KernelFailure? = null,
    val activeKernelId: String = KernelManager.BUNDLED_ALPHA_ID,
    val installedKernels: List<InstalledKernelUi> = emptyList(),
    override val isLoading: Boolean = false,
    override val error: String? = null,
    override val message: String? = null,
) : LoadableState<NetworkSettingsUiState> {
    val runMode: RunMode
        get() = network.runMode

    val disableAllOverride: Boolean
        get() = network.disableAllOverride

    val accessControlMode: AccessControlMode
        get() = network.accessControlMode

    val tun: TunOptionsSnapshot
        get() = network.tun

    val kernelBusy: Boolean
        get() = kernelOperation != null

    // A catalog fetch only reads the network; it must not grey out the active-kernel row. Only a
    // select/install touches the kernel directory.
    val kernelMutating: Boolean
        get() = kernelOperation is KernelOperation.Select || kernelOperation is KernelOperation.Install

    override fun withLoading(loading: Boolean): NetworkSettingsUiState = copy(isLoading = loading)

    override fun withError(error: String?): NetworkSettingsUiState = copy(error = error)

    override fun withMessage(message: String?): NetworkSettingsUiState = copy(message = message)
}

private data class KernelUiSelection(
    val kernels: List<KernelManager.Kernel>,
    val operation: KernelOperation?,
    val failure: KernelFailure?,
    val active: String,
    val installed: List<InstalledKernelUi>,
)
