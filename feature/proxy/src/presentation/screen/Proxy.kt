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

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.calculateEndPadding
import androidx.compose.foundation.layout.calculateStartPadding
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalLayoutDirection
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppScaffold
import com.github.yumeyucca.yumebox.presentation.component.ScrollingTabPager
import com.github.yumeyucca.yumebox.presentation.component.expandedListPadding
import com.github.yumeyucca.yumebox.presentation.component.rememberListHeaderScrollBehavior
import com.github.yumeyucca.yumebox.presentation.navigation.LocalDetailNavigator
import com.github.yumeyucca.yumebox.presentation.screen.node.ProvideProxyDelayFlows
import com.github.yumeyucca.yumebox.presentation.search.PageSearchLayout
import com.github.yumeyucca.yumebox.presentation.search.rememberPageSearchState
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarAccessory
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarListLocator
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProvidersViewModel
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import io.github.yumeyucca.lucide.Gauge
import io.github.yumeyucca.lucide.Lucide
import org.koin.androidx.compose.koinViewModel

internal enum class ProxyPageMode {
    Compact,
    SplitMaster,
    SplitDetail,
}

private enum class ProxyPageTab {
    Nodes,
    Resources,
}

@Composable
fun ProxyPage(
    mainInnerPadding: PaddingValues,
    isActive: Boolean,
) {
    val pane =
        if (LocalDetailNavigator.current != null) {
            ProxyPageMode.SplitMaster
        } else {
            ProxyPageMode.Compact
        }
    ProxyPageShell(
        pane = pane,
        mainInnerPadding = mainInnerPadding,
        isActive = isActive,
    )
}

/** Proxy page as rendered in the split shell's right pane. */
@Composable
fun ProxyShellNodeDetail(mainInnerPadding: PaddingValues) {
    ProxyPageShell(
        pane = ProxyPageMode.SplitDetail,
        mainInnerPadding = mainInnerPadding,
        isActive = true,
    )
}

/** Only the pane hosting the main navigation publishes the group accessory and delay test. */
@Composable
private fun ProxyPageShell(
    pane: ProxyPageMode,
    mainInnerPadding: PaddingValues,
    isActive: Boolean,
) {
    val proxyViewModel = koinViewModel<ProxyViewModel>()
    val proxyGroups by proxyViewModel.sortedProxyGroups.collectAsState()
    val delayTests by proxyViewModel.delayTests.collectAsState()
    val sortMode by proxyViewModel.sortMode.collectAsState()
    val uiSelectedGroupName by proxyViewModel.uiSelectedGroupName.collectAsState()

    // Which selection the page uses is decided by pane: the phone page keeps its own, while the
    // split shell shares it
    // with the other side through the ViewModel. The local holder always stays in composition, so
    // switching back to
    // the phone page restores the previous selection.
    val localSelection = rememberSelectedGroupController()
    val selectionController =
        if (pane == ProxyPageMode.Compact) {
            localSelection
        } else {
            rememberSelectedGroupController(uiSelectedGroupName, proxyViewModel::selectUiGroup)
        }
    val state =
        rememberProxyPageState(
            pane = pane,
            isActive = isActive,
            proxyViewModel = proxyViewModel,
            visibleProxyGroups = proxyGroups,
            selectionController = selectionController,
        )
    val search = rememberPageSearchState()
    var selectedPageTab by rememberSaveable { mutableStateOf(ProxyPageTab.Nodes) }
    val resources = pane != ProxyPageMode.SplitMaster && selectedPageTab == ProxyPageTab.Resources
    val providerListState = rememberLazyListState()
    val surface = if (resources) providerListState else state.activeSurface
    val scrollBehavior = rememberListHeaderScrollBehavior(surface)
    val providers = koinViewModel<ProvidersViewModel>()
    var showGroupPicker by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(state.activeGroup?.name) {
        if (state.activeGroup == null) showGroupPicker = false
    }
    LaunchedEffect(isActive, resources) {
        if (!isActive || resources) {
            showGroupPicker = false
            search.close()
            state.query = ""
        }
    }

    val ownsBar = isActive && pane != ProxyPageMode.SplitDetail
    val master = pane == ProxyPageMode.SplitMaster
    val list = if (master) state.groupListState else state.nodeListState
    val locator = remember(list) { BottomBarListLocator(list) }
    val activeGroup = state.activeGroup
    if (ownsBar && !resources && !search.isActive && activeGroup != null) {
        BottomBarAccessory(
            item = rememberProxyGroupBarItem(activeGroup, state.groups, master),
            onClick = { showGroupPicker = true },
            locator = locator,
            locateDescription = YumeTxt.Proxy.Action.LocateSelection,
        ) { item, compactProgress ->
            ProvideProxyDelayFlows(proxyViewModel) {
                ProxyGroupBar(item, compactProgress)
            }
        }
    }
    BottomBarTrailingAction(
        isActive = ownsBar,
        scrollSurface = surface,
        onClick = { proxyViewModel.testDelay() },
        icon = Lucide.Gauge,
        contentDescription = YumeTxt.Proxy.Action.Test,
    )

    // The shell supplies only the system-bar edges belonging to this pane. Inset the whole
    // page once so the title, anchored menu, search field and rows share those edges.
    val direction = LocalLayoutDirection.current
    ProvideProxyDelayFlows(proxyViewModel) {
        Box(
            Modifier.fillMaxSize()
                .padding(
                    start = mainInnerPadding.calculateStartPadding(direction),
                    end = mainInnerPadding.calculateEndPadding(direction),
                )
        ) {
            AppScaffold(
                topBar = {
                    ProxyTopBar(
                        title = YumeTxt.Proxy.Title,
                        searchEnabled = !resources && state.groups.isNotEmpty(),
                        providers = if (resources) providers else null,
                        scrollBehavior = scrollBehavior,
                        sortMode = sortMode,
                        onSortSelected = proxyViewModel::setSortMode,
                        search = search,
                    )
                }
            ) { scaffoldPadding ->
                val contentPadding =
                    proxyListPadding(
                        scaffoldPadding = scrollBehavior.expandedListPadding(scaffoldPadding),
                        mainPadding = mainInnerPadding,
                        searching = search.isActive,
                    )
                if (pane == ProxyPageMode.SplitMaster) {
                    ProxyGroupListPage(
                        groups = state.groups,
                        allGroups = state.groups,
                        query = state.query,
                        selectedGroupName = state.activeGroup?.name,
                        listState = state.groupListState,
                        contentPadding = contentPadding,
                        scrollBehavior = scrollBehavior,
                        onGroupClick = state::selectGroup,
                        modifier = locator.modifier,
                    )
                } else {
                    ScrollingTabPager(
                        tabs = listOf(YumeTxt.Proxy.Tab.Nodes, YumeTxt.Providers.Title),
                        selected = selectedPageTab.ordinal,
                        onSelect = { selectedPageTab = ProxyPageTab.entries[it] },
                        scrollBehavior = scrollBehavior,
                        contentPadding = contentPadding,
                        modifier = if (pane == ProxyPageMode.Compact && !resources) locator.modifier else Modifier,
                    ) { page ->
                        if (page == ProxyPageTab.Resources.ordinal) {
                            ProvidersPageContent(
                                viewModel = providers,
                                listState = providerListState,
                                contentPadding = contentPadding,
                                scrollBehavior = scrollBehavior,
                            )
                        } else {
                            ProxyNodesPage(
                                state = state,
                                sortMode = sortMode,
                                delayTests = delayTests,
                                contentPadding = contentPadding,
                                scrollBehavior = scrollBehavior,
                                proxyViewModel = proxyViewModel,
                                locator = locator,
                            )
                        }
                    }
                }
            }
            // Always composed: its own dismiss path clears the query after the exit animation, so
            // the list cannot swap
            // back under the disappearing field.
            search.PageSearchLayout(
                query = state.query,
                onQueryChange = { state.query = it },
                placeholder =
                    if (pane == ProxyPageMode.SplitMaster) {
                        YumeTxt.Component.Editor.Action.Search
                    } else {
                        YumeTxt.Proxy.Action.SearchNodes
                    },
                // The search field replaces the accessory, so it only needs the navigation
                // clearance.
                modifier =
                    if (search.isActive) {
                        Modifier.windowInsetsPadding(
                            WindowInsets(bottom = mainInnerPadding.calculateBottomPadding())
                        )
                    } else Modifier,
            )
            ProxyGroupSheet(
                show = showGroupPicker && state.activeGroup != null,
                sections = state.sections,
                activeGroupName = state.activeGroup?.name,
                onSelect = { group ->
                    state.selectGroup(group)
                    showGroupPicker = false
                },
                onDismiss = { showGroupPicker = false },
            )
        }
    }
}
