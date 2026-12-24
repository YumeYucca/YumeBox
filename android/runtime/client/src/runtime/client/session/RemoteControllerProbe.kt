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

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.withTimeoutOrNull
import timber.log.Timber

/**
 * One probe per watchdog tick. Retrying inside a tick would multiply the worst case, and the switch already debounces
 * consecutive misses; 1500 ms covers a cold DNS + TCP + TLS handshake on a WAN backend.
 */
internal object RemoteControllerProbe {
    private const val ATTEMPT_TIMEOUT_MS = 1_500L

    suspend fun isReachable(probe: suspend () -> Boolean): Boolean =
        try {
            withTimeoutOrNull(ATTEMPT_TIMEOUT_MS) { probe() } == true
        } catch (error: CancellationException) {
            throw error
        } catch (error: Exception) {
            Timber.d(error, "Remote controller probe skipped")
            false
        }
}
