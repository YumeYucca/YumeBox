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

@file:Suppress("UnusedSymbol", "FunctionName")

package com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel

import android.content.Context
import androidx.lifecycle.viewModelScope
import com.github.yumeyucca.yumebox.core.model.ConnectionInfo
import com.github.yumeyucca.yumebox.core.model.ConnectionSnapshot
import com.github.yumeyucca.yumebox.core.util.PollingTimerSpecs
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.displayTarget
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.stringOrEmpty
import com.github.yumeyucca.yumebox.presentation.base.ContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import com.github.yumeyucca.yumebox.runtime.api.RuntimeCoreGateway
import com.github.yumeyucca.yumebox.runtime.client.session.ConnectionHistoryManager
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.*
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import timber.log.Timber

enum class ConnectionSort {
    Time,
    Upload,
    Download,
    Host,
}

enum class ConnectionTab {
    ACTIVE,
    CLOSED,
}

data class ConnectionState(
    val snapshot: ConnectionSnapshot? = null,
    override val isLoading: Boolean = true,
    val searchQuery: String = "",
    val sortBy: ConnectionSort = ConnectionSort.Time,
    val selectedTab: ConnectionTab = ConnectionTab.ACTIVE,
    override val error: String? = null,
    override val message: String? = null,
) : LoadableState<ConnectionState> {
    override fun withLoading(loading: Boolean): ConnectionState = copy(isLoading = loading)

    override fun withError(error: String?): ConnectionState = copy(error = error)

    override fun withMessage(message: String?): ConnectionState = copy(message = message)
}

class ConnectionViewModel(
    private val gateway: RuntimeCoreGateway,
    private val connectionHistoryManager: ConnectionHistoryManager,
    private val pollingTimers: PollingTimers,
) :
    ContractStateViewModel<ConnectionState, Unit>(ConnectionState()) {
    private var pollingJob: Job? = null

    fun startPolling() {
        if (pollingJob?.isActive == true) return

        pollingJob = viewModelScope.launch {
            pollOnce()
            pollingTimers.ticks(PollingTimerSpecs.ConnectionsPolling).collect { pollOnce() }
        }
    }

    /** One poll tick; a failure is reported through the state instead of killing the loop. */
    @Suppress("TooGenericExceptionCaught")
    private suspend fun pollOnce() {
        try {
            refreshConnections()
        } catch (error: Exception) {
            if (error is CancellationException) throw error
            Timber.w(error, "Failed to poll connections")
            _uiState.update { it.copy(error = error.message) }
        }
    }

    fun stopPolling() {
        pollingJob?.cancel()
        pollingJob = null
    }

    fun setSearchQuery(query: String) {
        _uiState.update { it.copy(searchQuery = query) }
    }

    fun setSortBy(sort: ConnectionSort) {
        _uiState.update { it.copy(sortBy = sort) }
    }

    fun setTab(tab: ConnectionTab) {
        _uiState.update { it.copy(selectedTab = tab) }
    }

    fun clearError() {
        _uiState.update { it.copy(error = null) }
    }

    suspend fun closeConnection(id: String): Boolean =
        withContext(Dispatchers.IO) {
                runCatching { gateway.core().closeConnection(id) }
                    .onFailure { error ->
                        if (error is CancellationException) throw error
                        Timber.w(error, "Failed to close connection: %s", id)
                        _uiState.update { it.copy(error = error.message) }
                    }
                    .getOrDefault(false)
            }
            .also { refreshConnections() }

    @Suppress("TooGenericExceptionCaught")
    private suspend fun refreshConnections() {
        withContext(Dispatchers.IO) {
            try {
                val snapshot = gateway.core().queryConnections()
                _uiState.update {
                    it.copy(
                        snapshot = snapshot,
                        error = null,
                        isLoading = false,
                    )
                }
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                Timber.w(error, "Failed to query connections")
                _uiState.update { it.copy(error = error.message, isLoading = false) }
            }
        }
    }

    override fun onCleared() {
        stopPolling()
    }
}

/** Search/sort projection of [currentState]; kept out of the state holder so it cannot disagree with the snapshot. */
fun buildFilteredConnections(
    currentState: ConnectionState,
    closedConnections: () -> List<ConnectionInfo>,
): List<ConnectionInfo> {
    val connections =
        when (currentState.selectedTab) {
            ConnectionTab.ACTIVE -> currentState.snapshot?.connections ?: emptyList()
            ConnectionTab.CLOSED -> closedConnections()
        }

    val filtered =
        if (currentState.searchQuery.isEmpty()) {
            connections
        } else {
            val query = currentState.searchQuery
            connections.filter { conn ->
                conn.displayTarget().contains(query, ignoreCase = true) ||
                    conn.metadata.stringOrEmpty("process").contains(query, ignoreCase = true) ||
                    conn.chains.any { chain -> chain.contains(query, ignoreCase = true) } ||
                    conn.rule.contains(query, ignoreCase = true)
            }
        }

    val sorted =
        if (currentState.selectedTab == ConnectionTab.ACTIVE) {
            when (currentState.sortBy) {
                ConnectionSort.Time -> filtered.sortedByDescending { it.start }
                ConnectionSort.Upload -> filtered.sortedByDescending { it.upload }
                ConnectionSort.Download -> filtered.sortedByDescending { it.download }
                ConnectionSort.Host ->
                    filtered
                        .map { it to it.displayTarget() }
                        .sortedWith(compareBy(String.CASE_INSENSITIVE_ORDER) { it.second })
                        .map { it.first }
            }
        } else {
            filtered
        }
    return sorted
}
