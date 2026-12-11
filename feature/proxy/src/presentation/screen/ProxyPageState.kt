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

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.grid.LazyGridState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.MutableState
import androidx.compose.runtime.Stable
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.isProxyGroup
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.isAtTop
import com.github.yumeyucca.yumebox.presentation.util.rememberSavedListState
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import com.github.yumeyucca.yumebox.runtime.client.ProxyGroupSyncSource

/**
 * 代理页的全部非渲染状态。
 *
 * 分组分区、tab 选择、节点搜索开关、列表滚动位置和选中项的派生值都收在这里,页面只读结果并渲染,不再自己摊开二十个 local。
 *
 * 实例每次重组都会重建:会随数据变化的值都在工厂里重新算(`remember` 的记忆化语义保持不变), 需要跨重组存活的那几个 `rememberSaveable` 值由工厂创建后以 [MutableState] 传入,
 * 所以换实例不会丢状态。
 */
@Stable
internal class ProxyPageState(
    private val proxyListTabIndexState: MutableState<Int>,
    private val nodeSearchQueryState: MutableState<String>,
    private val splitDetailGridState: MutableState<LazyGridState?>,
    private val proxyViewModel: ProxyViewModel,
    private val selectionController: SelectedGroupController,
    val twoColumnNodes: Boolean,
    val proxyListTabs: List<String>,
    val displayedProxyGroups: List<ProxyGroupInfo>,
    private val strategyProxyGroups: List<ProxyGroupInfo>,
    private val nodeOnlyProxyGroups: List<ProxyGroupInfo>,
    val selectedGroupName: String?,
    val selectedNodeGroup: ProxyGroupInfo?,
    val groupListState: LazyListState,
    val nodeGroupListState: LazyListState,
    val nodeListState: LazyListState,
    val tabCollapseState: ProxyTabScrollState,
    val activeScrollSurface: Any?,
    val activeIsAtTop: State<Boolean>,
    val categoryTabInset: Dp,
) {
    /** 策略页当前停在哪个 tab。 */
    val proxyListTabIndex: Int
        get() = proxyListTabIndexState.value

    /** Groups belonging to one category tab, including the tab that is sliding out. */
    fun groupsForTab(index: Int): List<ProxyGroupInfo> =
        when {
            proxyListTabs.isEmpty() -> displayedProxyGroups
            index == 0 -> strategyProxyGroups
            else -> nodeOnlyProxyGroups
        }

    fun listStateForTab(index: Int): LazyListState = if (index == 0) groupListState else nodeGroupListState

    var nodeSearchQuery: String
        get() = nodeSearchQueryState.value
        set(value) {
            nodeSearchQueryState.value = value
        }

    fun updateSplitDetailGridState(gridState: LazyGridState) {
        if (splitDetailGridState.value !== gridState) {
            splitDetailGridState.value = gridState
        }
    }

    /** 节点列表页里点 tab(含重按当前 tab)= 切换过滤并回到分组列表。 */
    fun selectProxyListTab(index: Int) {
        proxyListTabIndexState.value = index
        if (selectedGroupName != null) {
            selectionController.clear()
        }
    }

    /** 测当前选中分组的延迟;没有选中分组时无动作。 */
    fun testSelectedGroupDelay() {
        selectedGroupName?.let(proxyViewModel::testDelay)
    }
}

/**
 * [ProxyPageState] 的唯一构造入口。
 *
 * 它读页面自己的 `remember` / `rememberSaveable`,因此返回值只在本次组合内有效; 渲染侧对它的读取都发生在 `ProxyPageShell` 里,状态一变页面(以及这里)就重新执行。
 */
@Composable
internal fun rememberProxyPageState(
    pane: ProxyPageMode,
    isActive: Boolean,
    proxyViewModel: ProxyViewModel,
    proxyGroups: List<ProxyGroupInfo>,
    selectionController: SelectedGroupController,
): ProxyPageState {
    // zashboard 式拆分:策略组 = 成员里含其他分组;节点组 = 成员全是节点(典型如地域组)。
    // 两类同时存在时才出现 tab 切换,默认停留在策略;否则维持原有的单一分组列表。
    val (strategyProxyGroups, nodeOnlyProxyGroups) =
        remember(proxyGroups) {
            proxyGroups
                .filter { group -> group.proxies.isNotEmpty() }
                .partition { group -> group.proxies.any { it.isProxyGroup } }
        }
    val proxyListTabs =
        remember(strategyProxyGroups, nodeOnlyProxyGroups) {
            if (strategyProxyGroups.isNotEmpty() && nodeOnlyProxyGroups.isNotEmpty()) {
                listOf(YumeTxt.Proxy.Tab.Policy, YumeTxt.Proxy.Tab.NodeGroups)
            } else {
                emptyList()
            }
        }
    val proxyListTabIndexState = rememberSaveable { mutableStateOf(0) }
    val proxyListTabIndex = proxyListTabIndexState.value
    val displayedProxyGroups =
        when {
            proxyListTabs.isEmpty() -> proxyGroups
            proxyListTabIndex == 0 -> strategyProxyGroups
            else -> nodeOnlyProxyGroups
        }
    val groupSelection =
        rememberProxyGroupSelectionState(
            proxyGroups = proxyGroups,
            onRefreshGroup = proxyViewModel::refreshGroup,
            retainLastKnownGroup = true,
            controller = selectionController,
        )
    val selectedGroupName = groupSelection.selectedGroupName
    val selectedNodeGroup =
        groupSelection.selectedGroup
            ?: groupSelection.displayGroup
            ?: if (pane == ProxyPageMode.SplitDetail) proxyGroups.firstOrNull() else null
    val nodeSearchQueryState = rememberSaveable(selectedGroupName) { mutableStateOf("") }

    LaunchedEffect(pane, proxyGroups, selectedGroupName) {
        if (pane == ProxyPageMode.Compact || proxyGroups.isEmpty()) return@LaunchedEffect
        if (selectedGroupName == null || proxyGroups.none { it.name == selectedGroupName }) {
            selectionController.selectGroup(proxyGroups.first())
        }
    }

    val groupListState = rememberSavedListState("strategy")
    val nodeGroupListState = rememberSavedListState("node-groups")
    val nodeListState = rememberSavedListState(selectedGroupName)
    val splitDetailGridState = remember { mutableStateOf<LazyGridState?>(null) }
    val tabCollapseState = rememberProxyTabScrollState()
    LaunchedEffect(isActive, pane) {
        if (pane == ProxyPageMode.Compact && !isActive) {
            nodeSearchQueryState.value = ""
        }
    }

    BackHandler(enabled = pane == ProxyPageMode.Compact && isActive && selectedGroupName != null) {
        selectionController.clear()
    }

    val coreSource = if (pane == ProxyPageMode.SplitDetail) ProxyGroupSyncSource.Detail else ProxyGroupSyncSource.Page
    LaunchedEffect(proxyViewModel, isActive, coreSource) {
        proxyViewModel.ensureCoreLoaded(isActive, source = coreSource)
    }
    DisposableEffect(proxyViewModel, coreSource) {
        onDispose { proxyViewModel.ensureCoreLoaded(false, source = coreSource) }
    }

    // 手机单页固定单列,平板/大屏分栏右侧固定双列。
    val twoColumnNodes = pane == ProxyPageMode.SplitDetail
    val categoryTabInset = if (proxyListTabs.isEmpty()) UiDp.dp0 else ProxyTabBandInset
    val showsGroupList =
        pane == ProxyPageMode.SplitMaster || (pane == ProxyPageMode.Compact && selectedGroupName == null)
    val activeScrollSurface: Any? =
        when {
            showsGroupList ->
                if (proxyListTabs.isNotEmpty() && proxyListTabIndex != 0) nodeGroupListState else groupListState
            twoColumnNodes -> splitDetailGridState.value
            else -> nodeListState
        }
    val activeIsAtTop =
        remember(activeScrollSurface) {
            derivedStateOf {
                when (val surface = activeScrollSurface) {
                    is LazyListState -> surface.isAtTop
                    is LazyGridState -> surface.isAtTop
                    else -> true
                }
            }
        }
    LaunchedEffect(activeIsAtTop.value) { tabCollapseState.syncContent(activeIsAtTop.value) }

    return ProxyPageState(
        proxyListTabIndexState = proxyListTabIndexState,
        nodeSearchQueryState = nodeSearchQueryState,
        splitDetailGridState = splitDetailGridState,
        proxyViewModel = proxyViewModel,
        selectionController = selectionController,
        twoColumnNodes = twoColumnNodes,
        proxyListTabs = proxyListTabs,
        displayedProxyGroups = displayedProxyGroups,
        strategyProxyGroups = strategyProxyGroups,
        nodeOnlyProxyGroups = nodeOnlyProxyGroups,
        selectedGroupName = selectedGroupName,
        selectedNodeGroup = selectedNodeGroup,
        groupListState = groupListState,
        nodeGroupListState = nodeGroupListState,
        nodeListState = nodeListState,
        tabCollapseState = tabCollapseState,
        activeScrollSurface = activeScrollSurface,
        activeIsAtTop = activeIsAtTop,
        categoryTabInset = categoryTabInset,
    )
}
