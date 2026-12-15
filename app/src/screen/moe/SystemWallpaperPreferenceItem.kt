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

package com.github.yumeyucca.yumebox.screen.moe

import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.runtime.api.startActivitySafely
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioSwitch

@Composable
internal fun SystemWallpaperPreferenceItem(
    checked: Boolean,
    onCheckedChange: (Boolean) -> Unit,
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val currentOnCheckedChange by rememberUpdatedState(onCheckedChange)
    var waitingForAccess by rememberSaveable { mutableStateOf(false) }

    DisposableEffect(lifecycleOwner, waitingForAccess) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME && waitingForAccess && SystemWallpaperAccess.isGranted()) {
                waitingForAccess = false
                currentOnCheckedChange(true)
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    var switchSession by remember { mutableIntStateOf(0) }
    val toggle: (Boolean) -> Unit = { enabled ->
        if (!enabled || SystemWallpaperAccess.isGranted()) {
            waitingForAccess = false
            onCheckedChange(enabled)
        } else {
            switchSession++
            waitingForAccess = context.startActivitySafely(SystemWallpaperAccess.settingsIntent(context))
        }
    }
    GlasmioListRow(
        title = YumeTxt.AppSettings.Interface.SystemWallpaperTitle,
        showTopSeparator = false,
        onClick = { toggle(!checked) },
        trailing = { key(switchSession) { GlasmioSwitch(checked = checked, onCheckedChange = toggle) } },
    )
}
