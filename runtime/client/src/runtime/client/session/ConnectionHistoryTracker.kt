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

import com.github.yumeyucca.yumebox.core.util.PollingTimerSpecs
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.runtime.api.AppVisibilityTracker
import com.github.yumeyucca.yumebox.runtime.api.RuntimeCoreGateway
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch
import timber.log.Timber

/**
 * The single writer of [ConnectionHistoryManager]: the connection list is read through the routed controller, so remote
 * mode records the remote connections instead of probing the local socket.
 *
 * Polling stays foreground-only and is idle while no runtime serves traffic. The connection screen reads the active
 * list from its own view model; this tracker only maintains the closed history that the screen shows when it opens.
 */
internal class ConnectionHistoryTracker(
    private val scope: CoroutineScope,
    private val gateway: RuntimeCoreGateway,
    private val isRunning: () -> Boolean,
    private val appVisibilityTracker: AppVisibilityTracker,
    private val pollingTimers: PollingTimers,
    private val connectionHistoryManager: ConnectionHistoryManager,
) {
    private var job: Job? = null

    fun start() {
        if (job?.isActive == true) return
        job =
            scope.launch(Dispatchers.IO) {
                appVisibilityTracker.isForeground.collectLatest { foreground ->
                    if (!foreground) return@collectLatest
                    pollingTimers.ticks(PollingTimerSpecs.SessionConnectionTracking).collect {
                        if (!isRunning()) return@collect
                        runCatching {
                            val snapshot = gateway.core().queryConnections()
                            connectionHistoryManager.updateConnections(snapshot.connections)
                        }
                            .onFailure { error ->
                                if (error is CancellationException) throw error
                                Timber.d(error, "Connection history poll failed")
                            }
                    }
                }
            }
    }

    fun stop() {
        job?.cancel()
        job = null
    }
}
