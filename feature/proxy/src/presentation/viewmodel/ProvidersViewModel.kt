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

package com.github.yumeyucca.yumebox.presentation.viewmodel

import android.net.Uri
import androidx.lifecycle.viewModelScope
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Provider
import com.github.yumeyucca.yumebox.data.controller.ProvidersController
import com.github.yumeyucca.yumebox.presentation.base.ContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import com.github.yumeyucca.yumebox.runtime.api.RuntimeSnapshot
import com.github.yumeyucca.yumebox.runtime.client.ProxyFacade
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/**
 * The one identity of a provider: type plus name. The list key and the "being updated" set must agree, so both are
 * derived from this instead of repeating the concatenation.
 */
internal fun providerKey(provider: Provider): String = "${provider.type}_${provider.name}"

class ProvidersViewModel(
    private val proxyFacade: ProxyFacade,
    private val providersRepository: ProvidersController,
) : ContractStateViewModel<ProvidersViewModel.ProvidersUiState, Unit>(ProvidersUiState()) {
    private val _providers = MutableStateFlow<List<Provider>>(emptyList())

    private val runtime = proxyFacade.runtimeSnapshot

    /** Providers, runtime snapshot, and the base feedback state as one screen state. */
    override val uiState: StateFlow<ProvidersUiState> =
        combine(_uiState, _providers, runtime) { base, providers, snapshot ->
                base.copy(providers = providers, runtime = snapshot)
            }
            .stateIn(
                viewModelScope,
                SharingStarted.WhileSubscribed(5_000),
                ProvidersUiState(providers = _providers.value, runtime = runtime.value),
            )

    private var refreshJob: Job? = null

    fun refreshProviders() {
        refreshJob?.cancel()
        refreshJob = viewModelScope.launch {
            if (!runtime.value.running) {
                _providers.value = emptyList()
                _uiState.update { it.copy(hasLoaded = false, isLoading = false) }
                return@launch
            }

            // Keep cached cards mounted on refresh.
            val firstLoad = _providers.value.isEmpty()
            if (firstLoad) _uiState.update { it.copy(isLoading = true) }
            try {
                providersRepository
                    .queryProviders()
                    .onSuccess { providerList ->
                        _providers.value = providerList.sorted()
                        _uiState.update { it.copy(hasLoaded = true) }
                    }
                    .onFailure { error ->
                        _uiState.update {
                            it.copy(
                                hasLoaded = true,
                                error =
                                    YumeTxt.Providers.Message.FetchFailed.format(
                                        error.message ?: YumeTxt.Util.Error.UnknownError
                                    ),
                            )
                        }
                    }
            } finally {
                // Cancellation can arrive between the query and its result; the spinner must not
                // outlive it.
                if (firstLoad) _uiState.update { it.copy(isLoading = false) }
            }
        }
    }

    /**
     * One provider, one request: mark it busy, run it, refresh on success with a message, report the failure message on
     * error, clear the mark either way. Only the request and the two texts differ between "update" and "upload", so
     * they are arguments instead of a second copy of the flow.
     */
    private fun runProviderUpdate(
        provider: Provider,
        successMessage: () -> String,
        failureMessage: (String) -> String,
        request: suspend () -> Result<Unit>,
    ) {
        val key = providerKey(provider)
        if (key in _uiState.value.updatingProviders) return
        viewModelScope.launch {
            _uiState.update { it.copy(updatingProviders = it.updatingProviders + key) }
            try {
                request()
                    .onSuccess {
                        refreshProviders()
                        _uiState.update { it.copy(message = successMessage()) }
                    }
                    .onFailure { error ->
                        _uiState.update {
                            it.copy(error = failureMessage(error.message ?: YumeTxt.Util.Error.UnknownError))
                        }
                    }
            } finally {
                _uiState.update { it.copy(updatingProviders = it.updatingProviders - key) }
            }
        }
    }

    fun updateProvider(provider: Provider) {
        runProviderUpdate(
            provider = provider,
            successMessage = { YumeTxt.Providers.Message.UpdateSuccess.format(provider.name) },
            failureMessage = { YumeTxt.Providers.Message.UpdateFailed.format(it) },
            request = { providersRepository.updateProvider(provider) },
        )
    }

    fun updateAllProviders() {
        if (_uiState.value.updatingProviders.isNotEmpty()) return
        viewModelScope.launch {
            val httpProviders = _providers.value.filter { it.vehicleType == Provider.VehicleType.HTTP }
            if (httpProviders.isEmpty()) return@launch

            val providerKeys = httpProviders.map(::providerKey).toSet()
            _uiState.update {
                it.copy(
                    isUpdatingAll = true,
                    updatingProviders = it.updatingProviders + providerKeys,
                )
            }

            val result = providersRepository.updateAllProviders(httpProviders)
            result
                .onSuccess { updateResult ->
                    refreshProviders()
                    if (updateResult.failedProviders.isEmpty()) {
                        _uiState.update { it.copy(message = YumeTxt.Providers.Message.AllUpdated) }
                    } else {
                        _uiState.update {
                            it.copy(
                                error =
                                    YumeTxt.Providers.Message.UpdateFailed.format(
                                        updateResult.failedProviders.joinToString(", ")
                                    )
                            )
                        }
                    }
                }
                .onFailure { error ->
                    _uiState.update {
                        it.copy(
                            error =
                                YumeTxt.Providers.Message.UpdateFailed.format(
                                    error.message ?: YumeTxt.Util.Error.UnknownError
                                )
                        )
                    }
                }

            // Merge instead of clearing: a single-provider update started before (or during) the
            // batch may still be in flight and owns its own key.
            _uiState.update {
                it.copy(
                    isUpdatingAll = false,
                    updatingProviders = it.updatingProviders - providerKeys,
                )
            }
        }
    }

    fun clearMessage() {
        _uiState.update { it.copy(message = null) }
    }

    fun clearError() {
        _uiState.update { it.copy(error = null) }
    }

    fun uploadProviderFile(provider: Provider, uri: Uri) {
        runProviderUpdate(
            provider = provider,
            successMessage = { YumeTxt.Providers.Message.UploadSuccess.format(provider.name) },
            failureMessage = { YumeTxt.Providers.Message.UploadFailed.format(it) },
            request = { providersRepository.uploadProviderFile(provider, uri) },
        )
    }

    data class ProvidersUiState(
        val providers: List<Provider> = emptyList(),
        val runtime: RuntimeSnapshot = RuntimeSnapshot(),
        /** False until the first completed query, so loading is distinct from an empty list. */
        val hasLoaded: Boolean = false,
        override val isLoading: Boolean = false,
        val isUpdatingAll: Boolean = false,
        val updatingProviders: Set<String> = emptySet(),
        override val message: String? = null,
        override val error: String? = null,
    ) : LoadableState<ProvidersUiState> {
        override fun withLoading(loading: Boolean): ProvidersUiState = copy(isLoading = loading)

        override fun withError(error: String?): ProvidersUiState = copy(error = error)

        override fun withMessage(message: String?): ProvidersUiState = copy(message = message)
    }
}
