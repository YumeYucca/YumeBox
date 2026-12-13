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
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.isProxyGroup
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.util.rememberSavedGridState
import com.github.yumeyucca.yumebox.presentation.util.rememberSavedListState
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import com.github.yumeyucca.yumebox.runtime.client.ProxyGroupSyncSource

/** One titled block of the group picker: policies first, node groups second. */
@Stable
internal data class ProxyGroupSection(
    val title: String,
    val groups: List<ProxyGroupInfo>,
)

/**
 * 代理页的全部非渲染状态。
 *
 * 页面只有一个可滚动表面:分栏左侧的分组列表,或其余两种形态下的节点列表。分组切换是原地换数据,不再有第二级页面、横滑 pager 或整页转场, 因此这里也不再保存"当前打开的是哪个分组的页面"。
 */
@Stable
internal class ProxyPageState(
    val pane: ProxyPageMode,
    private val queryState: MutableState<String>,
    private val selectionController: SelectedGroupController,
    val groups: List<ProxyGroupInfo>,
    val sections: List<ProxyGroupSection>,
    val activeGroup: ProxyGroupInfo?,
    val groupListState: LazyListState,
    val nodeListState: LazyListState,
    val nodeGridState: LazyGridState,
) {
    var query: String
        get() = queryState.value
        set(value) {
            queryState.value = value
        }

    /** The one surface the top bar and the floating bottom action follow. */
    val activeSurface: ScrollableState
        get() =
            when (pane) {
                ProxyPageMode.SplitMaster -> groupListState
                ProxyPageMode.SplitDetail -> nodeGridState
                ProxyPageMode.Compact -> nodeListState
            }

    fun selectGroup(group: ProxyGroupInfo) {
        selectionController.selectGroup(group)
    }
}

/**
 * [ProxyPageState] 的唯一构造入口。
 *
 * 它读页面自己的 `remember` / `rememberSaved*State`,因此返回值只在本次组合内有效;状态一变页面(以及这里)就重新执行。 每次重组都会重建实例,需要跨重组存活的值都由工厂创建后传入。
 */
@Composable
internal fun rememberProxyPageState(
    pane: ProxyPageMode,
    isActive: Boolean,
    proxyViewModel: ProxyViewModel,
    visibleProxyGroups: List<ProxyGroupInfo>,
    selectionController: SelectedGroupController,
): ProxyPageState {
    // An empty group has nothing to show and nothing to pick; only when every group is empty does the page still show
    // them, so its "no nodes" state has a reason to exist behind the switcher.
    val groups =
        remember(visibleProxyGroups) {
            visibleProxyGroups.filter { group -> group.proxies.isNotEmpty() }.ifEmpty { visibleProxyGroups }
        }
    val activeGroup = rememberActiveProxyGroup(groups, selectionController)
    // zashboard 式拆分:策略组 = 成员里含其他分组;节点组 = 成员全是节点(典型如地域组)。
    val sections =
        remember(groups) {
            val (policies, nodeGroups) = groups.partition { group -> group.proxies.any { it.isProxyGroup } }
            buildList {
                if (policies.isNotEmpty()) add(ProxyGroupSection(YumeTxt.Proxy.Tab.Policy, policies))
                if (nodeGroups.isNotEmpty()) add(ProxyGroupSection(YumeTxt.Proxy.Tab.NodeGroups, nodeGroups))
            }
        }
    val queryState = remember { mutableStateOf("") }
    val groupListState = rememberSavedListState("proxy-groups")
    val nodeListState = rememberSavedListState("proxy-nodes")
    val nodeGridState = rememberSavedGridState("proxy-nodes-grid")

    LaunchedEffect(activeGroup?.name) {
        activeGroup?.let { group -> proxyViewModel.refreshGroup(group.name) }
    }
    // A new group starts at its top with a clean node filter. Only a live switch resets: a restored composition
    // keeps the scroll position saved by the page's own state, and the split master's query filters groups.
    val currentGroupName = activeGroup?.name
    val previousGroupName = remember { mutableStateOf(currentGroupName) }
    LaunchedEffect(pane, currentGroupName) {
        val previous = previousGroupName.value
        previousGroupName.value = currentGroupName
        if (pane == ProxyPageMode.SplitMaster || previous == null || previous == currentGroupName) {
            return@LaunchedEffect
        }
        queryState.value = ""
        nodeListState.scrollToItem(0)
        nodeGridState.scrollToItem(0)
    }
    val coreSource = if (pane == ProxyPageMode.SplitDetail) ProxyGroupSyncSource.Detail else ProxyGroupSyncSource.Page
    LaunchedEffect(proxyViewModel, isActive, coreSource) {
        proxyViewModel.ensureCoreLoaded(isActive, source = coreSource)
    }
    DisposableEffect(proxyViewModel, coreSource) {
        onDispose { proxyViewModel.ensureCoreLoaded(false, source = coreSource) }
    }

    return remember(
        pane,
        queryState,
        selectionController,
        groups,
        sections,
        activeGroup,
        groupListState,
        nodeListState,
        nodeGridState,
    ) {
        ProxyPageState(
            pane = pane,
            queryState = queryState,
            selectionController = selectionController,
            groups = groups,
            sections = sections,
            activeGroup = activeGroup,
            groupListState = groupListState,
            nodeListState = nodeListState,
            nodeGridState = nodeGridState,
        )
    }
}
