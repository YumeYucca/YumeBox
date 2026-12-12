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
import top.yukonga.miuix.kmp.material.GlassShadows
import top.yukonga.miuix.kmp.theme.MiuixTheme

@Composable
fun SegmentedTabRow(
    tabs: List<String>,
    selectedTabIndex: Int,
    onTabSelected: (Int) -> Unit,
    modifier: Modifier = Modifier,
    tabHeight: Dp = GlassSegmentedTabRowDefaults.Height,
    backdrop: AppLayerBackdrop? = null,
    showShadow: Boolean = true,
) {
    if (tabs.isEmpty()) return

    Box(modifier = modifier.fillMaxWidth()) {
        // A sticky header is inside the page capture. Sample a sibling instead of its own ancestor.
        val trackBackdrop = backdrop ?: rememberSurfaceBackdrop(AppTheme.scheme.surface)
        if (backdrop == null) {
            Spacer(Modifier.matchParentSize().appLayerBackdrop(trackBackdrop))
        }
        GlassSegmentedTabRow(
            tabs = tabs,
            selectedIndex = selectedTabIndex,
            onSelect = onTabSelected,
            backdrop = trackBackdrop.delegate,
            modifier = Modifier.fillMaxWidth(),
            shadow = if (showShadow) GlassShadows.Float else null,
            height = tabHeight,
        )
    }
}

/**
 * Pins a segmented row to the top of a lazy list. The surface-coloured band is load-bearing: the tab row's gutter is
 * transparent, so rows scrolling underneath would otherwise show through it.
 */
fun LazyListScope.stickySegmentedTabs(
    key: Any,
    tabs: List<String>,
    selectedTabIndex: Int,
    onTabSelected: (Int) -> Unit,
    tabHeight: Dp = GlassSegmentedTabRowDefaults.Height,
    // Horizontal inset of the row itself; pass [UiDp.dp0] for a full-bleed row.
    tabRowPadding: Dp = UiDp.dp12,
) {
    stickyHeader(key = key) {
        Box(
            modifier = Modifier.fillMaxWidth().background(MiuixTheme.colorScheme.surface).padding(vertical = UiDp.dp4)
        ) {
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
