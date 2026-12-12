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

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.grid.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Proxy
import com.github.yumeyucca.yumebox.data.model.ProxySortMode
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.EmptyScene
import com.github.yumeyucca.yumebox.presentation.component.EmptyState
import com.github.yumeyucca.yumebox.presentation.component.KeepLazyListTopAnchorOnDataChange
import com.github.yumeyucca.yumebox.presentation.component.ScreenLazyColumn
import com.github.yumeyucca.yumebox.presentation.component.appPageScroll
import com.github.yumeyucca.yumebox.presentation.screen.node.GroupDelayRefreshIndicator
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeCard
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeClickHandler
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeGridItems
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.KeepLazyGridTopAnchorOnReorder
import com.github.yumeyucca.yumebox.presentation.viewmodel.DelayTestState
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel

private fun ProxyGroupInfo.filterNodes(query: String): List<Proxy> {
    val normalizedQuery = query.trim()
    if (normalizedQuery.isEmpty()) return proxies
    return proxies.filter { proxy ->
        proxy.name.contains(normalizedQuery, ignoreCase = true) ||
            proxy.title.contains(normalizedQuery, ignoreCase = true) ||
            proxy.subtitle.contains(normalizedQuery, ignoreCase = true)
    }
}

@Composable
private fun NoMatchingNodes() {
    EmptyState(scene = EmptyScene.Search, title = YumeTxt.Proxy.Empty.NoResults)
}

@Composable
internal fun ProxyNodePage(
    page: ProxyNodePageState,
    sortMode: ProxySortMode,
    delayTests: DelayTestState,
    contentPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
    showCategoryTabs: Boolean,
    proxyViewModel: ProxyViewModel,
) {
    val group = page.group
    val searchQuery = page.query.value
    val testingGroupNames = delayTests.groupNames
    val testingProxyNames = delayTests.proxyNames
    val delayTestProgress = proxyViewModel.delayTestProgress
    val onTestProxyDelay = proxyViewModel::testProxyDelay
    val visibleProxies = remember(group.proxies, searchQuery) { group.filterNodes(searchQuery) }
    val noMatches = visibleProxies.isEmpty() && searchQuery.isNotBlank()
    val hasTabs = showCategoryTabs && page is ProxyNodePageState.ListPage
    val anchoredItemKeys =
        remember(visibleProxies, hasTabs) {
            buildList {
                if (hasTabs) add(ProxyTabsKey)
                add("__refresh_indicator__")
                visibleProxies.forEach { add(it.name) }
            }
        }
    val nodeClick =
        remember(group, proxyViewModel) {
            nodeClickHandler(
                group = group,
                onSelectProxy = { name -> proxyViewModel.selectProxy(group.name, name) },
                onTestDelay = { proxyViewModel.testDelay(group.name) },
            )
        }
    val anchorOnReorder = sortMode == ProxySortMode.BY_LATENCY && group.name !in testingGroupNames
    val listState =
        when (page) {
            is ProxyNodePageState.ListPage -> page.surface
            is ProxyNodePageState.GridPage -> {
                KeepLazyGridTopAnchorOnReorder(
                    gridState = page.surface,
                    itemKeys = anchoredItemKeys,
                    enabled = anchorOnReorder,
                    scrollToTopOnEnabled = true,
                )
                LazyVerticalGrid(
                    columns = GridCells.Fixed(2),
                    state = page.surface,
                    contentPadding = contentPadding,
                    horizontalArrangement = Arrangement.spacedBy(UiDp.dp8),
                    modifier = Modifier.fillMaxSize().appPageScroll(scrollBehavior, page.surface),
                    overscrollEffect = null,
                ) {
                    // Keep the zero-height indicator out of the row spacing when the test ends.
                    item(key = "__refresh_indicator__", span = { GridItemSpan(maxLineSpan) }) {
                        GroupDelayRefreshIndicator(
                            groupName = group.name,
                            testingGroupNames = testingGroupNames,
                            progress = delayTestProgress,
                        )
                    }
                    if (noMatches) {
                        item(span = { GridItemSpan(maxLineSpan) }) { NoMatchingNodes() }
                    }
                    items(visibleProxies, key = { it.name }) { proxy ->
                        NodeCard(
                            proxy = proxy,
                            isSelected = proxy.name == group.now,
                            onClick = nodeClick,
                            onTestClick = onTestProxyDelay,
                            isDelayTesting = testingProxyNames.contains(proxy.name),
                            showCountryFlag = true,
                            compact = true,
                            modifier = Modifier.fillMaxWidth().animateItem().padding(vertical = ProxyRowInset),
                        )
                    }
                }
                return
            }
        }
    // Unfiltered the top card follows a latency re-sort; filtered, the typed query may leave nothing behind it, so the
    // list keeps the reader's position instead of jumping.
    if (searchQuery.isBlank()) {
        KeepLazyListTopAnchorOnDataChange(listState = listState, itemKeys = anchoredItemKeys)
    }
    ScreenLazyColumn(
        lazyListState = listState,
        scrollBehavior = scrollBehavior,
        innerPadding = contentPadding,
        contentPadding = contentPadding,
    ) {
        if (hasTabs) proxyTabsSlot()
        item(key = "__refresh_indicator__") {
            GroupDelayRefreshIndicator(
                groupName = group.name,
                testingGroupNames = testingGroupNames,
                progress = delayTestProgress,
            )
        }
        if (noMatches) {
            item { NoMatchingNodes() }
        }
        nodeGridItems(
            proxies = visibleProxies,
            selectedProxyName = group.now,
            onProxyClick = nodeClick,
            onProxyTest = onTestProxyDelay,
            testingProxyNames = testingProxyNames,
            itemVerticalPadding = ProxyRowInset,
        )
    }
}
