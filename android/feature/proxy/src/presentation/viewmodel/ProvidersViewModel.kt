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
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * The one identity of a provider: type plus name. The list key and the "being updated" set must agree, so both are
 * derived from this instead of repeating the concatenation.
 */
internal fun providerKey(provider: Provider): String = "${provider.type}_${provider.name}"

class ProvidersViewModel(
    private val proxyFacade: ProxyFacade,
    private val providersRepository: ProvidersController,
) : ContractStateViewModel<ProvidersViewModel.ProvidersUiState, Unit>(ProvidersUiState()) {
    private val runtime = proxyFacade.runtimeSnapshot

    private fun RuntimeSnapshot.sameProviderSession(other: RuntimeSnapshot): Boolean =
        running == other.running &&
            owner == other.owner &&
            generation == other.generation &&
            profileUuid == other.profileUuid

    private suspend fun isCurrent(requested: RuntimeSnapshot): Boolean =
        currentCoroutineContext().isActive && requested.sameProviderSession(runtime.value)

    // Don't show the previous session's rows while the page schedules its next refresh.
    override val uiState: StateFlow<ProvidersUiState> =
        combine(_uiState, runtime) { base, snapshot ->
                if (base.runtime.sameProviderSession(snapshot)) base.copy(runtime = snapshot)
                else ProvidersUiState(runtime = snapshot)
            }
            .stateIn(
                viewModelScope,
                SharingStarted.WhileSubscribed(5_000),
                ProvidersUiState(runtime = runtime.value),
            )

    private var refreshJob: Job? = null

    fun refreshProviders() {
        refreshJob?.cancel()
        val requested = runtime.value
        refreshJob = viewModelScope.launch {
            if (!isCurrent(requested)) return@launch
            if (!requested.running || !requested.sameProviderSession(_uiState.value.runtime)) {
                _uiState.value = ProvidersUiState(runtime = requested)
            }
            if (!requested.running) return@launch

            val firstLoad = _uiState.value.providers.isEmpty()
            if (firstLoad) _uiState.update { it.copy(isLoading = true) }
            try {
                val result = providersRepository.queryProviders()
                if (!isCurrent(requested)) return@launch
                result
                    .onSuccess { providerList ->
                        val sorted =
                            if (providerList.size < 2) providerList
                            else withContext(Dispatchers.Default) { providerList.sorted() }
                        if (!isCurrent(requested)) return@launch
                        _uiState.update { it.copy(providers = sorted, hasLoaded = true) }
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
                if (firstLoad && isCurrent(requested)) _uiState.update { it.copy(isLoading = false) }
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
        val requested = _uiState.value.runtime
        if (!requested.sameProviderSession(runtime.value)) return
        if (key in _uiState.value.updatingProviders) return
        viewModelScope.launch {
            _uiState.update { it.copy(updatingProviders = it.updatingProviders + key) }
            try {
                val result = request()
                if (!isCurrent(requested)) return@launch
                result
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
                _uiState.update {
                    if (requested.sameProviderSession(it.runtime)) it.copy(updatingProviders = it.updatingProviders - key)
                    else it
                }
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
        val state = _uiState.value
        val requested = state.runtime
        if (state.updatingProviders.isNotEmpty() || !requested.sameProviderSession(runtime.value)) return
        viewModelScope.launch {
            val httpProviders = state.providers.filter { it.vehicleType == Provider.VehicleType.HTTP }
            if (httpProviders.isEmpty()) return@launch

            val providerKeys = httpProviders.map(::providerKey).toSet()
            _uiState.update {
                it.copy(
                    isUpdatingAll = true,
                    updatingProviders = it.updatingProviders + providerKeys,
                )
            }

            try {
                val result = providersRepository.updateAllProviders(httpProviders)
                if (!isCurrent(requested)) return@launch
                result
                    .onSuccess { updateResult ->
                        refreshProviders()
                        if (updateResult.failedProviders.isEmpty()) {
                            _uiState.update { it.copy(message = YumeTxt.Providers.Message.AllUpdated) }
                        } else {
                            val failed = updateResult.failedProviders.joinToString(", ")
                            _uiState.update { it.copy(error = YumeTxt.Providers.Message.UpdateFailed.format(failed)) }
                        }
                    }
                    .onFailure { error ->
                        val reason = error.message ?: YumeTxt.Util.Error.UnknownError
                        _uiState.update { it.copy(error = YumeTxt.Providers.Message.UpdateFailed.format(reason)) }
                    }
            } finally {
                _uiState.update {
                    if (!requested.sameProviderSession(it.runtime)) return@update it
                    it.copy(isUpdatingAll = false, updatingProviders = it.updatingProviders - providerKeys)
                }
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
