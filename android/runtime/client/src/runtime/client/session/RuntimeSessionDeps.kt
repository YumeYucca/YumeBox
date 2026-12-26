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

import android.content.Context
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.runtime.api.AppVisibilityTracker
import com.github.yumeyucca.yumebox.runtime.api.RuntimeControl
import com.github.yumeyucca.yumebox.runtime.api.RuntimeCoreGateway
import com.github.yumeyucca.yumebox.runtime.api.RuntimePreferences
import com.github.yumeyucca.yumebox.runtime.api.RuntimeRoute
import kotlinx.coroutines.CoroutineScope

/** Construction bag for [RuntimeSession]. Keeps the session entry free of long argument lists. */
internal data class RuntimeSessionDeps(
    val context: Context,
    val appVisibilityTracker: AppVisibilityTracker,
    val pollingTimers: PollingTimers,
    val scope: CoroutineScope,
    val preferences: RuntimePreferences,
    /** Synchronous route answer owned by the runtime coordinator; avoids a second remote-active resolver. */
    val route: () -> RuntimeRoute,
    val control: RuntimeControl,
    val gateway: RuntimeCoreGateway,
    val queryTrafficNowAction: suspend () -> Long = { 0L },
    val queryTrafficTotalAction: suspend () -> Long = { 0L },
    val onAfterRunning: suspend () -> Unit = {},
    val onAfterIdle: suspend () -> Unit = {},
    val onGroupTick: suspend () -> Unit = {},
    val onTrafficTickExtra: suspend (tick: Int, nowRead: Boolean, totalRead: Boolean) -> Unit = { _, _, _ -> },
    val onClearGroups: (Boolean) -> Unit = {},
)
