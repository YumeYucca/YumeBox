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
import androidx.compose.foundation.gestures.ScrollableState
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.grid.LazyGridState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.MutableState
import androidx.compose.runtime.Stable
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.isProxyGroup
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.util.rememberSavedGridState
import com.github.yumeyucca.yumebox.presentation.util.rememberSavedListState
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import com.github.yumeyucca.yumebox.runtime.client.ProxyGroupSyncSource

/** Keep the group and its scroll position together for the lifetime of each animated page. */
internal sealed interface ProxyNodePageState {
    val group: ProxyGroupInfo
    val surface: ScrollableState
    val query: MutableState<String>

    data class ListPage(
        override val group: ProxyGroupInfo,
        override val surface: LazyListState,
        override val query: MutableState<String>,
    ) : ProxyNodePageState

    data class GridPage(
        override val group: ProxyGroupInfo,
        override val surface: LazyGridState,
        override val query: MutableState<String>,
    ) : ProxyNodePageState
}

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
    private val selectionController: SelectedGroupController,
    val proxyListTabs: List<String>,
    private val allProxyGroups: List<ProxyGroupInfo>,
    private val strategyProxyGroups: List<ProxyGroupInfo>,
    private val nodeOnlyProxyGroups: List<ProxyGroupInfo>,
    val selectedGroupName: String?,
    val nodePage: ProxyNodePageState?,
    private val groupListState: LazyListState,
    private val nodeGroupListState: LazyListState,
) {
    /** 策略页当前停在哪个 tab。 */
    val proxyListTabIndex: Int
        get() = proxyListTabIndexState.value

    /** Groups belonging to one category tab, including the tab that is sliding out. */
    fun groupsForTab(index: Int): List<ProxyGroupInfo> =
        when {
            proxyListTabs.isEmpty() -> allProxyGroups
            index == 0 -> strategyProxyGroups
            else -> nodeOnlyProxyGroups
        }

    fun listStateForTab(index: Int): LazyListState = if (index == 0) groupListState else nodeGroupListState

    var nodeSearchQuery: String
        get() = nodeSearchQueryState.value
        set(value) {
            nodeSearchQueryState.value = value
        }

    val activeScrollSurface: ScrollableState
        get() = nodePage?.surface ?: listStateForTab(if (proxyListTabs.isEmpty()) 0 else proxyListTabIndex)

    /** 节点列表页里点 tab(含重按当前 tab)= 切换过滤并回到分组列表。 */
    fun selectProxyListTab(index: Int) {
        proxyListTabIndexState.value = index
        if (nodePage != null) selectionController.clear()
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
    val groupSelection =
        rememberProxyGroupSelectionState(
            proxyGroups = proxyGroups,
            onRefreshGroup = proxyViewModel::refreshGroup,
            retainLastKnownGroup = true,
            controller = selectionController,
        )
    val selectedGroupName = groupSelection.selectedGroupName
    val selectedNodeGroup =
        when (pane) {
            ProxyPageMode.SplitMaster -> null
            ProxyPageMode.Compact -> groupSelection.displayGroup.takeIf { selectedGroupName != null }
            ProxyPageMode.SplitDetail ->
                groupSelection.selectedGroup ?: proxyGroups.firstOrNull() ?: groupSelection.displayGroup
        }
    val nodeSearchQueryState = rememberSaveable(selectedNodeGroup?.name) { mutableStateOf("") }
    val nodePage =
        selectedNodeGroup?.let { group ->
            if (pane == ProxyPageMode.SplitDetail) {
                val grid = rememberSavedGridState(group.name)
                remember(group, grid, nodeSearchQueryState) {
                    ProxyNodePageState.GridPage(group, grid, nodeSearchQueryState)
                }
            } else {
                val list = rememberSavedListState(group.name)
                remember(group, list, nodeSearchQueryState) {
                    ProxyNodePageState.ListPage(group, list, nodeSearchQueryState)
                }
            }
        }

    LaunchedEffect(pane, proxyGroups, selectedGroupName) {
        if (pane == ProxyPageMode.Compact || proxyGroups.isEmpty()) return@LaunchedEffect
        if (selectedGroupName == null || proxyGroups.none { it.name == selectedGroupName }) {
            selectionController.selectGroup(proxyGroups.first())
        }
    }

    val groupListState = rememberSavedListState("strategy")
    val nodeGroupListState = rememberSavedListState("node-groups")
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

    return ProxyPageState(
        proxyListTabIndexState = proxyListTabIndexState,
        nodeSearchQueryState = nodeSearchQueryState,
        selectionController = selectionController,
        proxyListTabs = proxyListTabs,
        allProxyGroups = proxyGroups,
        strategyProxyGroups = strategyProxyGroups,
        nodeOnlyProxyGroups = nodeOnlyProxyGroups,
        selectedGroupName = selectedGroupName,
        nodePage = nodePage,
        groupListState = groupListState,
        nodeGroupListState = nodeGroupListState,
    )
}
