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

package com.github.yumeyucca.yumebox.runtime.api

import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.core.model.RunMode
import kotlinx.coroutines.flow.StateFlow

/** Local runtime that was paused so the app could attach to an external controller. */
data class PausedLocalRuntime(
    val ownerName: String,
    val modeName: String,
)

/**
 * The runtime's view of persisted preferences. `runtime:client` consumes this seam instead of the MMKV stores, so the
 * client module does not depend on `:data`.
 */
interface RuntimePreferences {
    val runMode: StateFlow<RunMode>

    /** User preference for remote-controller takeover. */
    val remoteControllerEnabled: StateFlow<Boolean>

    /** True only while the session is attached to a reachable remote backend. */
    val controllerAttached: StateFlow<Boolean>

    fun setControllerAttached(attached: Boolean)

    /** Preference is on and a backend is selected; does not mean the controller is reachable. */
    fun isRemoteControllerWanted(): Boolean

    fun activeRemoteBackend(): RemoteBackend?

    fun rememberPausedLocal(
        ownerName: String,
        modeName: String,
    )

    fun takePausedLocal(): PausedLocalRuntime?
}
