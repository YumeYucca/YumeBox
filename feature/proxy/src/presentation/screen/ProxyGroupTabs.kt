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
 */

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.nestedscroll.NestedScrollConnection
import androidx.compose.ui.input.nestedscroll.NestedScrollSource
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.presentation.theme.LocalTopBarBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.glass.GlassSegmentedTabRow

internal val ProxyTabBandInset = 66.dp

@Stable
internal class ProxyTabScrollState internal constructor() {
    private var distanceFromTopPx by mutableFloatStateOf(0f)

    val collapsedPx: Float
        get() = distanceFromTopPx

    val nestedScrollConnection =
        object : NestedScrollConnection {
            override fun onPostScroll(
                consumed: Offset,
                available: Offset,
                source: NestedScrollSource,
            ): Offset {
                if (consumed.y != 0f) {
                    distanceFromTopPx = (distanceFromTopPx - consumed.y).coerceAtLeast(0f)
                }
                return Offset.Zero
            }
        }

    fun syncContent(isAtTop: Boolean) {
        // The strip is a scrolling overlay, not a pinned header. A finite off-screen
        // distance keeps the translation safe when a different page becomes active.
        distanceFromTopPx = if (isAtTop) 0f else OffscreenPx
    }

    private companion object {
        const val OffscreenPx = 10_000f
    }
}

@Composable internal fun rememberProxyTabScrollState(): ProxyTabScrollState = remember { ProxyTabScrollState() }

@Composable
internal fun ProxyCollapsingTabs(
    tabs: List<String>,
    selectedTabIndex: Int,
    onTabSelected: (Int) -> Unit,
    topPadding: Dp,
    collapseState: ProxyTabScrollState,
) {
    val backdrop = LocalTopBarBackdrop.current
    if (tabs.isEmpty() || backdrop == null) return
    val density = LocalDensity.current
    val restTopPx = with(density) { topPadding.toPx() }

    Box(
        modifier =
            Modifier.fillMaxWidth()
                .graphicsLayer { translationY = restTopPx - collapseState.collapsedPx }
                .padding(start = UiDp.dp12, end = UiDp.dp12, bottom = UiDp.dp4)
    ) {
        GlassSegmentedTabRow(
            tabs = tabs,
            selectedIndex = selectedTabIndex.coerceIn(0, tabs.lastIndex),
            onSelect = onTabSelected,
            backdrop = backdrop,
            modifier = Modifier.fillMaxWidth(),
            shadow = null,
        )
    }
}
