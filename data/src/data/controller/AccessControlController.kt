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

package com.github.yumeyucca.yumebox.data.controller

import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.data.model.AccessControlMode
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import timber.log.Timber

/** Merges a burst of package/mode edits into a single proxy restart. */
private const val AccessControlApplyDebounceMillis = 350L

class AccessControlController(
    private val store: NetworkSettingsStore,
    isRunning: () -> Boolean,
    private val resolveActiveMode: () -> RunMode?,
    private val restartProxy: suspend (RunMode) -> Unit,
    private val beforeRestart: suspend (RunMode) -> Unit = {},
) {
    private val _applyErrors = MutableSharedFlow<String>(extraBufferCapacity = 1)
    val applyErrors = _applyErrors.asSharedFlow()
    private val restarter =
        DebouncedProxyRestarter(
            debounceMillis = AccessControlApplyDebounceMillis,
            isRunning = isRunning,
        )

    fun setAccessControlMode(mode: AccessControlMode) {
        if (store.accessControlMode.value == mode) return
        store.accessControlMode.set(mode)
        scheduleApply()
    }

    fun applyPackages(packages: Set<String>) {
        if (store.accessControlPackages.value == packages) return
        store.accessControlPackages.set(packages)
        // Accept-all carries no UID list, so a package edit cannot change the running spec. A mode
        // change still schedules (the mode is already written when this runs, so a mode change and a
        // package edit inside one debounce window end up as one restart).
        if (store.accessControlMode.value == AccessControlMode.ALLOW_ALL) return
        scheduleApply()
    }

    private fun scheduleApply() {
        restarter.schedule {
            val targetMode = resolveActiveMode() ?: store.runMode.value
            try {
                beforeRestart(targetMode)
                restartProxy(targetMode)
            } catch (error: CancellationException) {
                throw error
            } catch (@Suppress("TooGenericExceptionCaught") error: Exception) {
                // Keep the existing session rather than applying a partial UID list; surface the failure to the UI.
                Timber.e(error, "Access control change could not be applied")
                _applyErrors.tryEmit(error.message ?: "Access control changes could not be applied.")
            }
        }
    }
}
