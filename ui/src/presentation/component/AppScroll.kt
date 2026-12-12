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

import androidx.compose.animation.core.AnimationSpec
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.remember
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.input.nestedscroll.NestedScrollConnection
import kotlinx.coroutines.flow.first
import top.yukonga.miuix.kmp.basic.MiuixScrollBehavior
import top.yukonga.miuix.kmp.basic.ScrollBehavior

/** Coordinates a route's scrollable content and collapsing top bar. Offsets are in pixels. */
@Stable
class AppScrollBehavior internal constructor(internal val delegate: ScrollBehavior) {
    val nestedScrollConnection: NestedScrollConnection
        get() = delegate.nestedScrollConnection

    var contentOffset: Float
        get() = delegate.state.contentOffset
        set(value) {
            delegate.state.contentOffset = value
        }

    internal val collapsedFraction: Float
        get() = delegate.state.collapsedFraction

    /** Match the top bar to a newly active scroll surface, even before the first layout has measured the bar. */
    suspend fun syncFromScrollSurface(atTop: Boolean, rampPx: Float) {
        val state = delegate.state
        if (atTop) {
            state.contentOffset = 0f
            state.heightOffset = 0f
            return
        }
        state.contentOffset = minOf(state.contentOffset, -rampPx)
        state.heightOffset = snapshotFlow { state.heightOffsetLimit }.first { it < 0f && it > -Float.MAX_VALUE }
    }
}

@Composable
fun rememberAppScrollBehavior(): AppScrollBehavior {
    val behavior = MiuixScrollBehavior()
    return remember(behavior) { AppScrollBehavior(behavior) }
}

/** Scroll behaviour that snaps with a custom spec instead of the default spring. */
@Composable
fun rememberAppScrollBehavior(snapAnimationSpec: AnimationSpec<Float>?): AppScrollBehavior {
    val behavior = MiuixScrollBehavior(snapAnimationSpec = snapAnimationSpec)
    return remember(behavior) { AppScrollBehavior(behavior) }
}
