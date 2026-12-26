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

package com.github.yumeyucca.yumebox.core.runtime

import kotlinx.coroutines.*
import timber.log.Timber

class StartupTaskCoordinator {
    private data class Warmup(val enabled: () -> Boolean, val task: Deferred<Unit>)

    @Volatile private var warmup: Warmup? = null

    @Suppress("TooGenericExceptionCaught")
    fun prepareWarmup(scope: CoroutineScope, enabled: () -> Boolean, block: suspend () -> Unit) {
        if (warmup != null) return
        synchronized(this) {
            if (warmup != null) return
            val task = scope.async(start = CoroutineStart.LAZY) {
                try {
                    block()
                } catch (error: Throwable) {
                    if (error is CancellationException) throw error
                    Timber.e(error, "Runtime warmup failed")
                    throw error
                }
            }
            warmup = Warmup(enabled, task)
            if (enabled()) task.start()
        }
    }

    suspend fun awaitWarmup() {
        val (enabled, task) = warmup ?: return
        if (enabled()) task.await()
    }
}
