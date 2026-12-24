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

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyGridState
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.remember
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.layout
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
import com.github.yumeyucca.yumebox.presentation.screen.node.LocalDelayTestState
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeCard
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeCardItems
import com.github.yumeyucca.yumebox.presentation.screen.node.nodeClickHandler
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarListLocator
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.KeepLazyGridTopAnchorOnReorder
import com.github.yumeyucca.yumebox.presentation.util.isAtTop
import com.github.yumeyucca.yumebox.presentation.viewmodel.DelayTestProgress
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.filter
import kotlin.math.roundToInt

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
    delayTestProgress: State<DelayTestProgress?>,
    locator: BottomBarListLocator,
) {
    AnimatedContent(
        targetState = state.activeGroup,
        contentKey = { it?.name },
        transitionSpec = { fadeIn() togetherWith fadeOut() },
        label = "ProxyNodesContent",
        modifier = Modifier.fillMaxSize(),
    ) { targetGroup ->
        ProxyNodesContent(
            state = state,
            group = targetGroup,
            sortMode = sortMode,
            contentPadding = contentPadding,
            scrollBehavior = scrollBehavior,
            proxyViewModel = proxyViewModel,
            delayTestProgress = delayTestProgress,
            locator = locator,
        )
    }
}

@Composable
private fun ProxyNodesContent(
    state: ProxyPageState,
    group: ProxyGroupInfo?,
    sortMode: ProxySortMode,
    contentPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
    proxyViewModel: ProxyViewModel,
    delayTestProgress: State<DelayTestProgress?>,
    locator: BottomBarListLocator,
) {
    val activeGroup = state.activeGroup
    val resolvedGroup = if (group?.name == activeGroup?.name) activeGroup else group
    val isActiveGroup = resolvedGroup?.name == activeGroup?.name
    val query = state.query
    val nodes = remember(resolvedGroup?.proxies, query) { group?.filterNodes(query).orEmpty() }
    val testProxyDelay = remember(proxyViewModel) { proxyViewModel::testProxyDelay }
    val cardModifier = remember { Modifier.fillMaxWidth().padding(vertical = ProxyRowInset) }
    val nodeClick =
        remember(resolvedGroup, proxyViewModel) {
            resolvedGroup?.let {
                nodeClickHandler(
                    group = it,
                    onSelectProxy = { name -> proxyViewModel.selectProxy(it.name, name) },
                    onTestDelay = { proxyViewModel.testDelay(it.name) },
                )
            }
        }
    val grid = state.pane == ProxyPageMode.SplitDetail
    val listState = if (isActiveGroup) state.nodeListState else remember { LazyListState() }
    val gridState = if (isActiveGroup) state.nodeGridState else remember { LazyGridState() }
    val delayTests = LocalDelayTestState.current
    val groupName = resolvedGroup?.name
    val testing by
        remember(delayTests, groupName) {
            derivedStateOf { groupName != null && groupName in delayTests.value.groupNames }
        }
    LaunchedEffect(groupName, grid, gridState, locator, isActiveGroup) {
        if (!isActiveGroup) return@LaunchedEffect
        snapshotFlow { testing }
            .filter { it }
            .collectLatest {
                if (grid) {
                    if (gridState.canScrollBackward) gridState.animateScrollToItem(0)
                } else if (!listState.isAtTop) {
                    locator.scrollToTop()
                }
            }
    }
    val header: @Composable () -> Unit = {
        Column {
            ScrollingTabSlot()
            DelayTestIndicator(visible = testing, progress = delayTestProgress)
        }
    }
    val keys =
        remember(nodes, query, testing, grid) {
            if (!testing && (grid || query.isBlank())) {
                buildList<Any>(nodes.size + 1) {
                    add(ProxyTabsKey)
                    nodes.mapTo(this, Proxy::name)
                }
            } else {
                emptyList()
            }
        }
    if (grid) {
        key(groupName) {
            KeepLazyGridTopAnchorOnReorder(
                gridState = gridState,
                itemKeys = keys,
                enabled = sortMode == ProxySortMode.BY_LATENCY && resolvedGroup != null && !testing,
                scrollToTopOnEnabled = true,
            )
        }
        LazyVerticalGrid(
            columns = GridCells.Fixed(2),
            state = gridState,
            contentPadding = contentPadding,
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp10),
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
                    isSelected = proxy.name == resolvedGroup?.now,
                    onClick = nodeClick,
                    onTestClick = testProxyDelay,
                    showCountryFlag = true,
                    compact = true,
                    modifier = cardModifier,
                )
            }
        }
    } else {
        if (query.isBlank() && !testing) {
            key(groupName) { KeepLazyListTopAnchorOnDataChange(listState, keys) }
        }
        ScreenLazyColumn(
            lazyListState = listState,
            scrollBehavior = scrollBehavior,
            innerPadding = contentPadding,
            contentPadding = contentPadding,
        ) {
            item(key = ProxyTabsKey) { header() }
            if (nodes.isEmpty() || resolvedGroup == null) {
                item { NoNodesState(query, Modifier.fillParentMaxHeight(.8f)) }
            } else {
                nodeCardItems(
                    proxies = nodes,
                    selectedProxyName = resolvedGroup.now,
                    onProxyClick = nodeClick,
                    onProxyTest = testProxyDelay,
                    itemVerticalPadding = ProxyRowInset,
                )
            }
        }
    }
}

@Composable
private fun DelayTestIndicator(visible: Boolean, progress: State<DelayTestProgress?>) {
    val reveal by
        animateFloatAsState(
            targetValue = if (visible) 1f else 0f,
            animationSpec =
                tween(
                    durationMillis = AnimationSpecs.Proxy.RefreshIndicatorDuration,
                    easing = AnimationSpecs.Legacy,
                ),
            label = "delay_refresh_reveal",
        )
    if (!visible && reveal == 0f) return
    val currentProgress = progress.value
    Box(
        modifier =
            Modifier
                .fillMaxWidth()
                .clipToBounds()
                .revealDown(reveal),
    ) {
        Column(
            modifier =
                Modifier
                    .fillMaxWidth()
                    .graphicsLayer { alpha = reveal }
                    .padding(vertical = UiDp.dp12),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(UiDp.dp6),
        ) {
            AppProgress()
            AppText(
                text =
                    currentProgress?.let { YumeTxt.Proxy.Testing.Progress.format(it.completed, it.total) }
                        ?: YumeTxt.Proxy.Testing.InProgress,
                style = AppTheme.type.subtitle,
                color = AppTheme.scheme.secondaryContent,
            )
        }
    }
}

private fun Modifier.revealDown(reveal: Float): Modifier =
    layout { measurable, constraints ->
        val placeable = measurable.measure(constraints)
        val height = (placeable.height * reveal).roundToInt().coerceIn(0, placeable.height)
        layout(placeable.width, height) { placeable.place(0, 0) }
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
