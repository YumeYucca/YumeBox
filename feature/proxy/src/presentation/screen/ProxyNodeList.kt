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

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.remember
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Proxy
import com.github.yumeyucca.yumebox.data.model.ProxySortMode
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppProgress
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.EmptyScene
import com.github.yumeyucca.yumebox.presentation.component.EmptyState
import com.github.yumeyucca.yumebox.presentation.component.KeepLazyListTopAnchorOnDataChange
import com.github.yumeyucca.yumebox.presentation.component.ScreenLazyColumn
import com.github.yumeyucca.yumebox.presentation.component.ScrollingTabSlot
import com.github.yumeyucca.yumebox.presentation.component.appPageScroll
import com.github.yumeyucca.yumebox.presentation.screen.node.LocalDelayTestStateFlow
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeCard
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeCardItems
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeClickHandler
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarListLocator
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.KeepLazyGridTopAnchorOnReorder
import com.github.yumeyucca.yumebox.presentation.util.isAtTop
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.flow.map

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
internal fun ProxyNodesPage(
    state: ProxyPageState,
    sortMode: ProxySortMode,
    contentPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
    proxyViewModel: ProxyViewModel,
    locator: BottomBarListLocator,
) {
    val group = state.activeGroup
    val query = state.query
    val nodes = remember(group?.proxies, query) { group?.filterNodes(query).orEmpty() }
    val nodeClick =
        remember(group, proxyViewModel) {
            group?.let {
                nodeClickHandler(
                    group = it,
                    onSelectProxy = { name -> proxyViewModel.selectProxy(it.name, name) },
                    onTestDelay = { proxyViewModel.testDelay(it.name) },
                )
            }
        }
    val grid = state.pane == ProxyPageMode.SplitDetail
    val gridState = state.nodeGridState
    val listState = state.nodeListState
    val delayTestsFlow = LocalDelayTestStateFlow.current
    val groupName = group?.name
    val testing by
        remember(delayTestsFlow, groupName) {
            delayTestsFlow.map { groupName != null && groupName in it.groupNames }.distinctUntilChanged()
        }
            .collectAsState(initial = false)
    LaunchedEffect(group?.name, grid, gridState, locator) {
        // Only a batch start moves the list. Individual results must not restart the trip.
        snapshotFlow { testing }.filter { it }.collectLatest {
            if (grid) {
                if (gridState.canScrollBackward) gridState.animateScrollToItem(0)
            } else if (!listState.isAtTop) {
                locator.scrollToTop()
            }
        }
    }
    // The tab slot and progress indicator occupy one item so the locator always counts one header.
    val header: @Composable () -> Unit = {
        Column {
            ScrollingTabSlot()
            DelayTestIndicator(visible = testing, viewModel = proxyViewModel)
        }
    }
    val keys =
        remember(nodes) {
            buildList<Any>(nodes.size + 1) {
                add(ProxyTabsKey)
                nodes.mapTo(this, Proxy::name)
            }
        }
    if (grid) {
        key(group?.name) {
            KeepLazyGridTopAnchorOnReorder(
                gridState = gridState,
                itemKeys = keys,
                enabled = sortMode == ProxySortMode.BY_LATENCY && group != null && !testing,
                scrollToTopOnEnabled = true,
            )
        }
        LazyVerticalGrid(
            columns = GridCells.Fixed(2),
            state = gridState,
            contentPadding = contentPadding,
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp8),
            modifier = Modifier.fillMaxSize().appPageScroll(scrollBehavior, gridState),
            overscrollEffect = null,
        ) {
            item(key = ProxyTabsKey, span = { GridItemSpan(maxLineSpan) }) { header() }
            if (nodes.isEmpty()) {
                item(span = { GridItemSpan(maxLineSpan) }) {
                    NoNodesState(query, Modifier.padding(top = UiDp.dp24))
                }
            }
            items(nodes, key = { it.name }) { proxy ->
                NodeCard(
                    proxy = proxy,
                    isSelected = proxy.name == group?.now,
                    onClick = nodeClick,
                    onTestClick = proxyViewModel::testDelay,
                    showCountryFlag = true,
                    compact = true,
                    modifier = Modifier.fillMaxWidth().animateItem().padding(vertical = ProxyRowInset),
                )
            }
        }
    } else {
        if (query.isBlank() && !testing) {
            key(group?.name) { KeepLazyListTopAnchorOnDataChange(listState, keys) }
        }
        ScreenLazyColumn(
            lazyListState = listState,
            scrollBehavior = scrollBehavior,
            innerPadding = contentPadding,
            contentPadding = contentPadding,
        ) {
            item(key = ProxyTabsKey) { header() }
            if (nodes.isEmpty() || group == null) {
                item { NoNodesState(query, Modifier.fillParentMaxHeight(.8f)) }
            } else {
                nodeCardItems(
                    proxies = nodes,
                    selectedProxyName = group.now,
                    onProxyClick = nodeClick,
                    onProxyTest = proxyViewModel::testDelay,
                    itemVerticalPadding = ProxyRowInset,
                )
            }
        }
    }
}

@Composable
private fun DelayTestIndicator(visible: Boolean, viewModel: ProxyViewModel) {
    val duration = AnimationSpecs.Proxy.RefreshIndicatorDuration
    AnimatedVisibility(
        visibleState = remember { MutableTransitionState(false) }.apply { targetState = visible },
        enter =
            expandVertically(
                tween(duration, easing = AnimationSpecs.EmphasizedDecelerate),
                expandFrom = Alignment.Top,
            ) + fadeIn(tween(duration)),
        exit =
            shrinkVertically(
                tween(duration, easing = AnimationSpecs.EmphasizedAccelerate),
                shrinkTowards = Alignment.Top,
            ) + fadeOut(tween(duration)),
    ) {
        Column(
            modifier = Modifier.fillMaxWidth().padding(vertical = UiDp.dp12),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(UiDp.dp6),
        ) {
            AppProgress()
            val progress by viewModel.delayTestProgress.collectAsState()
            AppText(
                text = progress?.let { YumeTxt.Proxy.Testing.Progress.format(it.completed, it.total) }
                    ?: YumeTxt.Proxy.Testing.InProgress,
                style = AppTheme.type.subtitle,
                color = AppTheme.scheme.secondaryContent,
            )
        }
    }
}

@Composable
private fun NoNodesState(query: String, modifier: Modifier) {
    val filtered = query.isNotBlank()
    EmptyState(
        scene = if (filtered) EmptyScene.Search else EmptyScene.Inbox,
        title = if (filtered) YumeTxt.Proxy.Empty.NoResults else YumeTxt.Proxy.Empty.NoNodes,
        description = if (filtered) null else YumeTxt.Proxy.Empty.Hint,
        modifier = modifier,
        verticalBias = 0f,
    )
}
