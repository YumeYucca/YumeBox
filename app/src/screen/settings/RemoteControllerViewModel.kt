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

package com.github.yumeyucca.yumebox.screen.settings

import androidx.lifecycle.viewModelScope
import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.core.model.RemoteProtocol
import com.github.yumeyucca.yumebox.core.util.stateInWhileSubscribed
import com.github.yumeyucca.yumebox.data.store.RemoteControllerStore
import com.github.yumeyucca.yumebox.presentation.base.ContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import com.github.yumeyucca.yumebox.runtime.client.ProxyFacade
import kotlinx.coroutines.flow.*

class RemoteControllerViewModel(
    private val store: RemoteControllerStore,
    private val proxyFacade: ProxyFacade,
) :
    ContractStateViewModel<RemoteControllerViewModel.SectionState, Unit>(
        SectionState(
            controllerEnabled = store.controllerEnabled.value,
            backends = store.backends.value,
            activeBackendId = store.activeBackendId.value,
        )
    ) {
    data class SectionState(
        val controllerEnabled: Boolean = false,
        val backends: List<RemoteBackend> = emptyList(),
        val activeBackendId: String = "",
        override val isLoading: Boolean = false,
        override val error: String? = null,
        override val message: String? = null,
    ) : LoadableState<SectionState> {
        override fun withLoading(loading: Boolean): SectionState = copy(isLoading = loading)

        override fun withError(error: String?): SectionState = copy(error = error)

        override fun withMessage(message: String?): SectionState = copy(message = message)
    }

    override val uiState: StateFlow<SectionState> =
        combine(
                store.controllerEnabled.state,
                store.backends.state,
                store.activeBackendId.state,
            ) { enabled, list, activeId ->
                SectionState(
                    controllerEnabled = enabled,
                    backends = list,
                    activeBackendId = activeId,
                )
            }
            .stateInWhileSubscribed(
                viewModelScope,
                SectionState(
                    controllerEnabled = store.controllerEnabled.value,
                    backends = store.backends.value,
                    activeBackendId = store.activeBackendId.value,
                ),
            )

    fun setEnabled(enabled: Boolean) {
        // The section always renders the first backend when the id is blank; select it so
        // isWanted() agrees.
        if (enabled && store.activeBackendId.value.isBlank()) {
            store.backends.value.firstOrNull()?.let { store.activeBackendId.set(it.id) }
        }
        store.controllerEnabled.set(enabled)
        proxyFacade.applyRemoteControllerState()
    }

    fun addBackend(
        name: String,
        host: String,
        port: Int,
        secret: String,
    ) {
        val backend =
            RemoteBackend(
                id = RemoteBackend.newId(),
                name = name.trim(),
                host = host.trim(),
                port = port,
                secret = secret.trim(),
            )
        store.backends.set(store.backends.value + backend)
        if (store.activeBackendId.value.isBlank()) {
            store.activeBackendId.set(backend.id)
            proxyFacade.applyRemoteControllerState()
        }
    }

    fun updateBackend(updated: RemoteBackend) {
        store.backends.set(store.backends.value.map { if (it.id == updated.id) updated else it })
        if (updated.id == store.activeBackendId.value) {
            proxyFacade.applyRemoteControllerState()
        }
    }

    fun setProtocol(
        id: String,
        protocol: RemoteProtocol,
    ) {
        store.backends.set(store.backends.value.map { if (it.id == id) it.copy(protocol = protocol) else it })
        if (id == store.activeBackendId.value) {
            proxyFacade.applyRemoteControllerState()
        }
    }

    fun deleteBackend(id: String) {
        val wasActive = store.activeBackendId.value == id
        val remaining = store.backends.value.filterNot { it.id == id }
        store.backends.set(remaining)
        if (wasActive) {
            // Keep the toggle and isWanted() in sync: fall through to the next backend, or turn the
            // mode off.
            val nextId = remaining.firstOrNull()?.id.orEmpty()
            store.activeBackendId.set(nextId)
            if (nextId.isBlank()) store.controllerEnabled.set(false)
            proxyFacade.applyRemoteControllerState()
        }
    }

    fun setActive(id: String) {
        store.activeBackendId.set(id)
        proxyFacade.applyRemoteControllerState()
    }
}
