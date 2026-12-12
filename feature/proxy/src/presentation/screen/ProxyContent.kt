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

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.KeepLazyListTopAnchorOnDataChange
import com.github.yumeyucca.yumebox.presentation.component.ScreenLazyColumn
import com.github.yumeyucca.yumebox.presentation.search.SearchClearance
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeGroupItems
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

// Each card contributes half the inter-row spacing on either side, including at the page edges.
internal val ProxyRowInset = UiDp.dp5

/** Read the live scaffold padding during measurement, in the same frame as the collapsing title. */
@Composable
internal fun proxyPagePadding(
    scaffoldPadding: PaddingValues,
    mainPadding: PaddingValues,
    hasTabs: Boolean,
    searching: Boolean,
): PaddingValues {
    val spacing = AppTheme.spacing
    val navigation = WindowInsets.navigationBars.asPaddingValues()
    val ime = if (searching) WindowInsets.ime.asPaddingValues() else null
    return remember(scaffoldPadding, mainPadding, spacing, hasTabs, navigation, ime, searching) {
        object : PaddingValues {
            override fun calculateLeftPadding(layoutDirection: LayoutDirection): Dp = spacing.screenHorizontal

            override fun calculateRightPadding(layoutDirection: LayoutDirection): Dp = spacing.screenHorizontal

            override fun calculateTopPadding(): Dp =
                scaffoldPadding.calculateTopPadding() + spacing.space12 - if (hasTabs) UiDp.dp0 else ProxyRowInset

            // The floating bar already includes its gesture margin. The detail pane has no bar;
            // there the system navigation inset (or the open keyboard) is the lower bound.
            override fun calculateBottomPadding(): Dp {
                val shell = maxOf(mainPadding.calculateBottomPadding(), scaffoldPadding.calculateBottomPadding())
                val system = maxOf(navigation.calculateBottomPadding(), ime?.calculateBottomPadding() ?: UiDp.dp0)
                // The docked search pill floats over the list, so the last row needs room to scroll clear of it.
                val pill = if (searching) SearchClearance else UiDp.dp0
                return maxOf(shell, system) + spacing.space24 - ProxyRowInset + pill
            }
        }
    }
}

@Composable
internal fun ProxyContent(
    proxyGroups: List<ProxyGroupInfo>,
    scrollBehavior: AppScrollBehavior,
    contentPadding: PaddingValues,
    onGroupClick: (ProxyGroupInfo) -> Unit,
    onGroupTest: (ProxyGroupInfo) -> Unit,
    testingGroupNames: Set<String>,
    listState: LazyListState,
    showCategoryTabs: Boolean,
    anchoredPages: Boolean,
) {
    if (anchoredPages) {
        val groupKeys =
            remember(proxyGroups, showCategoryTabs) {
                buildList {
                    if (showCategoryTabs) add(ProxyTabsKey)
                    proxyGroups.forEach { add("${it.type}:${it.name}") }
                }
            }
        KeepLazyListTopAnchorOnDataChange(listState = listState, itemKeys = groupKeys)
    }
    ScreenLazyColumn(
        lazyListState = listState,
        scrollBehavior = scrollBehavior,
        innerPadding = contentPadding,
        contentPadding = contentPadding,
    ) {
        if (showCategoryTabs) proxyTabsSlot()
        nodeGroupItems(
            groups = proxyGroups,
            onGroupClick = onGroupClick,
            onGroupTest = onGroupTest,
            testingGroupNames = testingGroupNames,
            itemVerticalPadding = ProxyRowInset,
        )
    }
}
