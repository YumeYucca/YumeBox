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
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.EmptyScene
import com.github.yumeyucca.yumebox.presentation.component.EmptyState
import com.github.yumeyucca.yumebox.presentation.component.KeepLazyListTopAnchorOnDataChange
import com.github.yumeyucca.yumebox.presentation.component.ScreenLazyColumn
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeGroupItems
import com.github.yumeyucca.yumebox.presentation.search.SearchClearance
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

// Node and provider keys are strings. A numeric header key cannot collide with a user-supplied name.
internal const val ProxyTabsKey = 0
internal val ProxyRowInset = UiDp.dp3

/** Keep the viewport behind the glass title and inset the scrolling content, not the list itself. */
@Composable
internal fun proxyListPadding(
    scaffoldPadding: PaddingValues,
    mainPadding: PaddingValues,
    searching: Boolean,
): PaddingValues {
    val spacing = AppTheme.spacing
    val navigation = WindowInsets.navigationBars.asPaddingValues()
    val ime = if (searching) WindowInsets.ime.asPaddingValues() else null
    return remember(scaffoldPadding, mainPadding, spacing, navigation, ime, searching) {
        object : PaddingValues {
            override fun calculateLeftPadding(layoutDirection: LayoutDirection): Dp = spacing.screenHorizontal

            override fun calculateRightPadding(layoutDirection: LayoutDirection): Dp = spacing.screenHorizontal

            // No gutter of its own: the page's expandedListPadding already carries the gap under the title.
            override fun calculateTopPadding(): Dp = scaffoldPadding.calculateTopPadding()

            // The floating bar already includes its gesture margin. In the split pane there is no bar; there the system
            // navigation inset (or the open keyboard) is the lower bound. The docked search pill floats over the list,
            // so the last row needs room to scroll clear of it.
            override fun calculateBottomPadding(): Dp {
                val shell = maxOf(mainPadding.calculateBottomPadding(), scaffoldPadding.calculateBottomPadding())
                val system = maxOf(navigation.calculateBottomPadding(), ime?.calculateBottomPadding() ?: UiDp.dp0)
                val pill = if (searching) SearchClearance else UiDp.dp0
                return maxOf(shell, system) + spacing.space24 - ProxyRowInset + pill
            }
        }
    }
}

/**
 * The split shell's master pane: every group as a vertical card list, the one the detail pane is showing marked. The
 * page query filters group names here, mirroring the node filter on the detail side.
 */
@Composable
internal fun ProxyGroupListPage(
    groups: List<ProxyGroupInfo>,
    allGroups: List<ProxyGroupInfo>,
    query: String,
    selectedGroupName: String?,
    listState: LazyListState,
    contentPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
    onGroupClick: (ProxyGroupInfo) -> Unit,
    modifier: Modifier = Modifier,
) {
    val normalizedQuery = query.trim()
    val visibleGroups =
        remember(groups, normalizedQuery) {
            if (normalizedQuery.isEmpty()) {
                groups
            } else {
                groups.filter { group -> group.name.contains(normalizedQuery, ignoreCase = true) }
            }
        }
    if (visibleGroups.isEmpty()) {
        val filtered = normalizedQuery.isNotEmpty()
        EmptyState(
            scene = if (filtered) EmptyScene.Search else EmptyScene.Inbox,
            title = if (filtered) YumeTxt.Proxy.Empty.NoResults else YumeTxt.Proxy.Empty.NoNodes,
            description = if (filtered) null else YumeTxt.Proxy.Empty.Hint,
            modifier = modifier.padding(contentPadding),
            verticalBias = 0f,
        )
        return
    }
    // Oldest headers sit under the title while their rows are gone.
    KeepLazyListTopAnchorOnDataChange(
        listState = listState,
        itemKeys = remember(visibleGroups) { visibleGroups.map { group -> "${group.type}:${group.name}" } },
    )
    ScreenLazyColumn(
        modifier = modifier,
        lazyListState = listState,
        scrollBehavior = scrollBehavior,
        innerPadding = contentPadding,
        contentPadding = contentPadding,
    ) {
        nodeGroupItems(
            groups = visibleGroups,
            allGroups = allGroups,
            onGroupClick = onGroupClick,
            selectedGroupName = selectedGroupName,
            itemVerticalPadding = ProxyRowInset,
        )
    }
}
