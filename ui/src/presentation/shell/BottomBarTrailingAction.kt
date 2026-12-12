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

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.presentation.shell

import androidx.compose.foundation.gestures.ScrollableState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.vector.ImageVector

/** The independent command beside the navigation capsule, owned by whichever page is settled. */
@Stable
class BottomBarTrailingActionState {
    internal var action: BottomBarAction? by mutableStateOf(null)
    val scrollSurface: ScrollableState?
        get() = action?.scrollSurface?.invoke()
}

internal class BottomBarAction(
    val onClick: () -> Unit,
    val icon: () -> ImageVector,
    val contentDescription: () -> String,
    val scrollSurface: () -> ScrollableState?,
)

val LocalBottomBarTrailingAction = staticCompositionLocalOf<BottomBarTrailingActionState?> { null }

/**
 * Offers [icon] as the bar's trailing item while this page is the settled one.
 *
 * Only the settled page registers: neighbours in the pager stay composed, and two registrations would race for the one
 * slot. The action reads [icon] and [contentDescription] through [rememberUpdatedState], so a page whose state changes
 * rebuilds it without re-registering.
 */
@Composable
fun BottomBarTrailingAction(
    isActive: Boolean,
    onClick: () -> Unit,
    icon: ImageVector,
    contentDescription: String,
    scrollSurface: ScrollableState?,
) {
    val state = LocalBottomBarTrailingAction.current ?: return
    val latestIcon by rememberUpdatedState(icon)
    val latestDescription by rememberUpdatedState(contentDescription)
    val latestClick by rememberUpdatedState(onClick)
    val latestSurface by rememberUpdatedState(scrollSurface)
    val action =
        remember(state) {
            BottomBarAction(
                onClick = { latestClick() },
                icon = { latestIcon },
                contentDescription = { latestDescription },
                scrollSurface = { latestSurface },
            )
        }
    DisposableEffect(state, isActive, action) {
        if (isActive) state.action = action
        onDispose { if (isActive && state.action === action) state.action = null }
    }
}
