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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.gestures.ScrollableState
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.grid.LazyGridState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import kotlin.math.roundToInt
import top.yukonga.miuix.kmp.basic.MiuixScrollBehavior
import top.yukonga.miuix.kmp.basic.ScrollBehavior
import top.yukonga.miuix.kmp.utils.overScrollVertical
import top.yukonga.miuix.kmp.utils.scrollEndHaptic

/** Only the visible list or grid may drive the bar while two pager pages are composed. */
@Stable
class AppScrollBehavior
internal constructor(
    internal val delegate: ScrollBehavior,
    internal val surface: ScrollableState?,
    internal val followsLayout: Boolean = false,
) {
    var contentOffset: Float
        get() = delegate.state.contentOffset
        set(value) {
            delegate.state.contentOffset = value
        }

    internal val collapsedFraction: Float
        get() = delegate.state.collapsedFraction

    val overscrollOffset: Float
        get() = delegate.state.overscrollOffset

    /** How far the collapsing title has moved up; banded chrome anchored under it follows this. */
    val headerOffset: Float
        get() = delegate.state.heightOffset

    val isContentScrolled by derivedStateOf {
        (surface?.canScrollBackward ?: (contentOffset < -1f)) || overscrollOffset < -1f
    }

    internal val onOverscroll: (Float) -> Unit = { delegate.state.overscrollOffset = it }

    /** Displacement of the tab slot from its expanded position, or null once it leaves the viewport. */
    internal val firstRowOffset: Int?
        get() =
            when (surface) {
                is LazyListState -> surface.layoutInfo.visibleItemsInfo.firstOrNull()?.takeIf { it.index == 0 }?.offset
                is LazyGridState ->
                    surface.layoutInfo.visibleItemsInfo.firstOrNull()?.takeIf { it.index == 0 }?.offset?.y
                else -> null
            }
}

/** A restored list or a programmatic scroll can change position without dispatching nested scroll deltas. */
@Composable
fun rememberAppScrollBehavior(surface: ScrollableState? = null): AppScrollBehavior {
    val behavior = MiuixScrollBehavior()
    if (surface != null) {
        LaunchedEffect(behavior, surface) {
            val state = behavior.state
            snapshotFlow {
                when {
                    surface.isScrollInProgress -> null
                    !surface.canScrollBackward -> 0f
                    // Miuix starts with an unbounded limit until the first top bar measurement.
                    else -> state.heightOffsetLimit.takeIf { it > -Float.MAX_VALUE }
                }
            }
                .collect { target ->
                    if (target == null) return@collect
                    if (target == 0f) state.contentOffset = 0f
                    state.heightOffset = target
                }
        }
    }
    return remember(behavior, surface) { AppScrollBehavior(behavior, surface) }
}

/** A scrolling tab row drives the title from its measured position, including the overscroll spring. */
@Composable
fun rememberListHeaderScrollBehavior(surface: ScrollableState): AppScrollBehavior {
    val delegate = MiuixScrollBehavior()
    val behavior = remember(delegate, surface) { AppScrollBehavior(delegate, surface, followsLayout = true) }
    LaunchedEffect(behavior) {
        val state = delegate.state
        snapshotFlow {
            val limit = state.heightOffsetLimit
            if (limit == -Float.MAX_VALUE) return@snapshotFlow 0f
            val first = behavior.firstRowOffset ?: return@snapshotFlow if (surface.canScrollBackward) limit else 0f
            (first + state.overscrollOffset).coerceIn(limit, 0f)
        }
            .collect { state.heightOffset = it }
    }
    return behavior
}

/** Keep the list's top inset constant as the scaffold shrinks with the title. */
@Composable
fun AppScrollBehavior.expandedListPadding(scaffold: PaddingValues): PaddingValues {
    val density = LocalDensity.current
    val gap = AppTheme.spacing.space12
    return remember(this, scaffold, density, gap) {
        object : PaddingValues by scaffold {
            override fun calculateTopPadding(): Dp =
                with(density) {
                    scaffold.calculateTopPadding() - headerOffset.roundToInt().toDp() + gap
                }
        }
    }
}

fun Modifier.appPageScroll(behavior: AppScrollBehavior, surface: ScrollableState): Modifier {
    if (behavior.surface != null && behavior.surface !== surface) return this
    val scroll = scrollEndHaptic().overScrollVertical(onOffsetChanged = behavior.onOverscroll)
    // A layout-following title already sees the gesture through the first row. Do not consume it twice.
    return if (behavior.followsLayout) scroll else scroll.nestedScroll(behavior.delegate.nestedScrollConnection)
}
