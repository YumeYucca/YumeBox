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

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.glass.GlassSegmentedTabRow
import top.yukonga.miuix.kmp.glass.GlassSegmentedTabRowDefaults
import top.yukonga.miuix.kmp.theme.MiuixTheme

@Composable
fun SegmentedTabRow(
    tabs: List<String>,
    selectedTabIndex: Int,
    onTabSelected: (Int) -> Unit,
    modifier: Modifier = Modifier,
    tabHeight: Dp = GlassSegmentedTabRowDefaults.Height,
) {
    if (tabs.isEmpty()) return

    Box(modifier = modifier.fillMaxWidth()) {
        // A sticky header is inside the page capture. Sample a sibling instead of its own ancestor.
        val trackBackdrop = rememberSurfaceBackdrop(AppTheme.scheme.surface)
        Spacer(Modifier.matchParentSize().appLayerBackdrop(trackBackdrop))
        GlassSegmentedTabRow(
            tabs = tabs,
            selectedIndex = selectedTabIndex,
            onSelect = onTabSelected,
            backdrop = trackBackdrop.delegate,
            modifier = Modifier.fillMaxWidth(),
            // No shadow anywhere: the row sits on the page, not above it.
            shadow = null,
            height = tabHeight,
        )
    }
}

/** Vertical band padding of a pinned segmented row, so rows scrolling underneath never reach the row itself. */
private val SegmentedTabBandPadding: Dp = UiDp.dp4

/**
 * The surface band a pinned row sits in. The tab row's gutter is transparent and the row casts no shadow, so the band
 * is what hides the rows scrolling underneath it; [bottomPadding] adds clearance under the band for content docked
 * right beneath it.
 */
@Composable
private fun segmentedTabsBand(bottomPadding: Dp = UiDp.dp0): Modifier =
    Modifier.fillMaxWidth()
        .background(MiuixTheme.colorScheme.surface)
        .padding(top = SegmentedTabBandPadding, bottom = SegmentedTabBandPadding + bottomPadding)

/**
 * Pins a segmented row to the top of a lazy list. The surface-coloured band is load-bearing: the tab row's gutter is
 * transparent, so rows scrolling underneath would otherwise show through it.
 *
 * [bottomPadding] adds clearance under the band for content docked directly beneath it instead of following the row in
 * the list: a spacer row ahead of such a plugin would scroll away while the tab row stays pinned.
 */
fun LazyListScope.stickySegmentedTabs(
    key: Any,
    tabs: List<String>,
    selectedTabIndex: Int,
    onTabSelected: (Int) -> Unit,
    tabHeight: Dp = GlassSegmentedTabRowDefaults.Height,
    // Horizontal inset of the row itself; pass [UiDp.dp0] for a full-bleed row.
    tabRowPadding: Dp = UiDp.dp12,
    bottomPadding: Dp = UiDp.dp0,
) {
    stickyHeader(key = key) {
        Box(modifier = segmentedTabsBand(bottomPadding)) {
            SegmentedTabRow(
                tabs = tabs,
                selectedTabIndex = selectedTabIndex,
                onTabSelected = onTabSelected,
                modifier = Modifier.padding(horizontal = tabRowPadding),
                tabHeight = tabHeight,
            )
        }
    }
}
