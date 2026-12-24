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

package com.github.yumeyucca.yumebox.data.store

import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.runtime.api.PausedLocalRuntime
import com.github.yumeyucca.yumebox.runtime.api.RuntimePreferences
import kotlinx.coroutines.flow.StateFlow

/** Adapts the two MMKV stores to the single preference seam consumed by `runtime:client`. */
class RuntimePreferencesStore(
    private val networkSettings: NetworkSettingsStore,
    private val remoteController: RemoteControllerStore,
) : RuntimePreferences {
    override val runMode: StateFlow<RunMode> = networkSettings.runMode.state

    override val remoteControllerEnabled: StateFlow<Boolean> = remoteController.controllerEnabled.state

    override val controllerAttached: StateFlow<Boolean> = remoteController.controllerAttached.state

    override fun setControllerAttached(attached: Boolean) = remoteController.controllerAttached.set(attached)

    override fun isRemoteControllerWanted(): Boolean = remoteController.isWanted()

    override fun activeRemoteBackend(): RemoteBackend? = remoteController.activeBackend()

    override fun rememberPausedLocal(
        ownerName: String,
        modeName: String,
    ) = remoteController.rememberPausedLocal(ownerName, modeName)

    override fun takePausedLocal(): PausedLocalRuntime? = remoteController.takePausedLocal()
}
