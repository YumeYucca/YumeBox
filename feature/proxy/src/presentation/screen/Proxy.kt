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

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.ContentTransform
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.ProxySortMode
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.BottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.component.GlassScaffold
import com.github.yumeyucca.yumebox.presentation.component.LocalDetailNavigator
import com.github.yumeyucca.yumebox.presentation.component.SearchBarOverlay
import com.github.yumeyucca.yumebox.presentation.component.rememberSearchPagerState
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.Speed
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeActionsMenu
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeMenuActions
import com.github.yumeyucca.yumebox.presentation.screen.node.ProvideProxyDelayFlows
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.rememberSavedGridState
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import kotlinx.coroutines.flow.first
import org.koin.androidx.compose.koinViewModel
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.basic.MiuixScrollBehavior
import top.yukonga.miuix.kmp.basic.ScrollBehavior
import top.yukonga.miuix.kmp.glass.rememberGlassPopupAnchor
import top.yukonga.miuix.kmp.theme.MiuixTheme

internal enum class ProxyPageMode {
    Compact,
    SplitMaster,
    SplitDetail,
}

@Composable
fun ProxyPager(
    mainInnerPadding: PaddingValues,
    isActive: Boolean,
    onOpenRouting: (() -> Unit)? = null,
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
        onOpenRouting = onOpenRouting,
    )
}

/** Proxy page as rendered in the split shell's right pane. */
@Composable
fun ProxyShellNodeDetail(
    mainInnerPadding: PaddingValues,
    onOpenRouting: (() -> Unit)? = null,
) {
    ProxyPageShell(
        pane = ProxyPageMode.SplitDetail,
        mainInnerPadding = mainInnerPadding,
        isActive = true,
        onOpenRouting = onOpenRouting,
    )
}

@Composable
private fun ProxyPageShell(
    pane: ProxyPageMode,
    mainInnerPadding: PaddingValues,
    isActive: Boolean,
    onOpenRouting: (() -> Unit)? = null,
) {
    val proxyViewModel = koinViewModel<ProxyViewModel>()
    val proxyGroups by proxyViewModel.sortedProxyGroups.collectAsState()
    val delayTests by proxyViewModel.delayTests.collectAsState()
    val sortMode by proxyViewModel.sortMode.collectAsState()
    val uiSelectedGroupName by proxyViewModel.uiSelectedGroupName.collectAsState()
    val scrollBehavior = MiuixScrollBehavior(snapAnimationSpec = null)

    // Which selection the page uses is decided by pane: the phone split keeps its own,
    // while the split shell shares it with the left side through the ViewModel.
    // The local holder always stays in composition, so switching back to the phone
    // split restores the previous selection.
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
            proxyGroups = proxyGroups,
            selectionController = selectionController,
        )
    val activeScrollSurface = state.activeScrollSurface
    val activeIsAtTop = state.activeIsAtTop
    val density = LocalDensity.current
    LaunchedEffect(isActive, scrollBehavior, activeScrollSurface) {
        if (!isActive) return@LaunchedEffect
        scrollBehavior.syncFromScrollSurface(
            atTop = activeIsAtTop.value,
            rampPx = with(density) { UiDp.dp32.toPx() },
        )
    }

    val tabs = if (pane == ProxyPageMode.SplitDetail) emptyList() else state.proxyListTabs
    val selectedTabIndex = state.proxyListTabIndex
    val searchAvailable =
        when (pane) {
            ProxyPageMode.SplitDetail -> state.selectedNodeGroup != null
            ProxyPageMode.Compact -> state.selectedGroupName != null
            ProxyPageMode.SplitMaster -> false
        }
    // What can appear in the "More" menu is decided once, here; the top bar only
    // lays it out and owns the anchor.
    val nodeMenuActions =
        buildNodeMenuActions(
            sortMode = sortMode,
            onSortSelected = proxyViewModel::setSortMode,
            onOpenRouting = onOpenRouting,
        )
    // Glass search mode: the top bar's search button opens it on a node page; leaving the node page closes it.
    val search = rememberSearchPagerState()
    LaunchedEffect(searchAvailable) { if (!searchAvailable) search.collapse() }
    // Speed-testing is the page's own command, so it lives in the navigation bar's trailing
    // slot; the top bar keeps only its menu.
    val testAllNodes: () -> Unit = { proxyViewModel.testDelay() }
    // The menu lives at the page root, the way Miuix composes its own: the bar clips its
    // contents and the panel layers are page-sized.
    var menuExpanded by remember { mutableStateOf(false) }
    val menuAnchor = rememberGlassPopupAnchor()

    BottomBarTrailingAction(isActive = isActive && pane != ProxyPageMode.SplitDetail, onClick = testAllNodes) {
        Icon(
            imageVector = Yume.Speed,
            contentDescription = YumeTxt.Proxy.Action.Test,
            modifier = Modifier.size(UiDp.dp24),
            tint = MiuixTheme.colorScheme.onSurface,
        )
    }

    ProvideProxyDelayFlows(proxyViewModel) {
        Box(modifier = Modifier.fillMaxSize()) {
            GlassScaffold(
                topBar = {
                    ProxyTopBar(
                        title = YumeTxt.Proxy.Title,
                        scrollBehavior = scrollBehavior,
                        menuAnchor = menuAnchor,
                        onMenuClick = { menuExpanded = !menuExpanded },
                        search = search.takeIf { searchAvailable },
                    )
                },
                contentOverlay = { scaffoldPadding ->
                    if (tabs.isNotEmpty()) {
                        ProxyTabsOverlay(
                            tabs = tabs,
                            selectedTabIndex = selectedTabIndex,
                            tabCollapseState = state.tabCollapseState,
                            topPadding = scaffoldPadding.calculateTopPadding() + UiDp.dp20,
                            onTabSelected = state::selectProxyListTab,
                        )
                    }
                },
                pageOverlay = {
                    NodeActionsMenu(
                        show = menuExpanded,
                        onDismiss = { menuExpanded = false },
                        actions = nodeMenuActions,
                        anchor = menuAnchor,
                    )
                },
            ) { scaffoldPadding ->
                // The strategy page (split left side) and the phone split's group page render
                // the same list. Tab changes scroll the whole page sideways instead of
                // crossfading two stacked lists.
                val groupListContent: @Composable () -> Unit = {
                    ProxyCategoryPager(
                        pageCount = tabs.size.coerceAtLeast(1),
                        selectedPage = selectedTabIndex,
                    ) { page ->
                        ProxyContent(
                            proxyGroups = state.groupsForTab(page),
                            scrollBehavior = scrollBehavior,
                            innerPadding = scaffoldPadding,
                            mainInnerPadding = mainInnerPadding,
                            testingGroupNames = delayTests.groupNames,
                            onGroupClick = selectionController::selectGroup,
                            onGroupTest = { group -> proxyViewModel.testDelay(group.name) },
                            listState = state.listStateForTab(page),
                            topOverlayInset = state.categoryTabInset,
                        )
                    }
                }
                // Values shared by the node-page hosts; each call site copies only the entries
                // it changes.
                val nodePage =
                    ProxyNodePageState(
                        sortMode = sortMode,
                        testingGroupNames = delayTests.groupNames,
                        testingProxyNames = delayTests.proxyNames,
                        mainInnerPadding = mainInnerPadding,
                        outerInnerPadding = scaffoldPadding,
                        scrollBehavior = scrollBehavior,
                        listState = state.nodeListState,
                        gridState = null,
                        twoColumnNodes = state.twoColumnNodes,
                        searchQuery = state.nodeSearchQuery,
                    )
                Box(modifier = Modifier.fillMaxSize().nestedScroll(state.tabCollapseState.nestedScrollConnection)) {
                    when (pane) {
                        ProxyPageMode.SplitMaster -> {
                            if (proxyGroups.isNotEmpty()) {
                                groupListContent()
                            }
                        }

                        ProxyPageMode.Compact -> {
                            ProxyCompactNodesPane(
                                state = state,
                                proxyGroups = proxyGroups,
                                groupListContent = groupListContent,
                                nodePage = nodePage,
                                proxyViewModel = proxyViewModel,
                            )
                        }

                        ProxyPageMode.SplitDetail -> {
                            ProxySplitDetailNodesPane(
                                state = state,
                                proxyGroups = proxyGroups,
                                nodePage = nodePage,
                                proxyViewModel = proxyViewModel,
                            )
                        }
                    }
                }
            }
            search.SearchBarOverlay(
                label = YumeTxt.Component.Editor.Action.Search,
                query = state.nodeSearchQuery,
                onQueryChange = { state.nodeSearchQuery = it },
            )
        }
    }
}

/**
 * Collapsing category-tab overlay. The call site decides whether the slot emits at all, so an empty [tabs] list never
 * gets here.
 */
@Composable
private fun ProxyTabsOverlay(
    tabs: List<String>,
    selectedTabIndex: Int,
    tabCollapseState: ProxyTabScrollState,
    topPadding: Dp,
    onTabSelected: (Int) -> Unit,
) {
    ProxyCollapsingTabs(
        tabs = tabs,
        selectedTabIndex = selectedTabIndex,
        onTabSelected = onTabSelected,
        topPadding = topPadding,
        collapseState = tabCollapseState,
    )
}

/**
 * Category tabs (strategy / node groups) as full-width pages. Only the tab row moves the pager, and it scrolls the
 * outgoing page all the way off while the incoming page comes in from the other side.
 */
@Composable
private fun ProxyCategoryPager(
    pageCount: Int,
    selectedPage: Int,
    content: @Composable (page: Int) -> Unit,
) {
    val pagerState = rememberPagerState(initialPage = selectedPage.coerceIn(0, pageCount - 1)) { pageCount }
    LaunchedEffect(selectedPage, pageCount) {
        val page = selectedPage.coerceIn(0, pageCount - 1)
        if (pagerState.currentPage != page) {
            pagerState.animateScrollToPage(
                page,
                animationSpec = tween(durationMillis = 360, easing = AnimationSpecs.Legacy),
            )
        }
    }
    HorizontalPager(
        state = pagerState,
        modifier = Modifier.fillMaxSize(),
        beyondViewportPageCount = (pageCount - 1).coerceAtLeast(0),
        userScrollEnabled = false,
    ) { page ->
        content(page)
    }
}

/**
 * Phone split host: slides between the group list and the selected group's node page, and stops on its own saved scroll
 * state while the node page is shown.
 */
@Composable
private fun ProxyCompactNodesPane(
    state: ProxyPageState,
    proxyGroups: List<ProxyGroupInfo>,
    groupListContent: @Composable () -> Unit,
    nodePage: ProxyNodePageState,
    proxyViewModel: ProxyViewModel,
) {
    AnimatedContent(
        targetState = state.selectedGroupName,
        transitionSpec = { proxyGroupContentTransform(forward = targetState != null) },
        label = "proxy_content_slide",
    ) { targetGroupName ->
        if (targetGroupName == null) {
            if (proxyGroups.isNotEmpty()) {
                groupListContent()
            }
        } else {
            // The transition needs an opaque background so it can cover the group list
            // underneath.
            Box(modifier = Modifier.fillMaxSize().background(MiuixTheme.colorScheme.surface)) {
                ProxyNodePage(
                    page =
                        nodePage.copy(
                            group = state.selectedNodeGroup,
                            topOverlayInset = state.categoryTabInset,
                        ),
                    proxyViewModel = proxyViewModel,
                    onTestDelay = state::testSelectedGroupDelay,
                )
            }
        }
    }
}

/** Split shell right-pane host: switches node pages by group, animating in the direction the group order moved. */
@Composable
private fun ProxySplitDetailNodesPane(
    state: ProxyPageState,
    proxyGroups: List<ProxyGroupInfo>,
    nodePage: ProxyNodePageState,
    proxyViewModel: ProxyViewModel,
) {
    val activeGroupName = state.selectedGroupName ?: proxyGroups.firstOrNull()?.name
    AnimatedContent(
        targetState = activeGroupName,
        modifier = Modifier.fillMaxSize(),
        transitionSpec = {
            val fromIndex = initialState?.let { name -> proxyGroups.indexOfFirst { it.name == name } } ?: -1
            val toIndex = targetState?.let { name -> proxyGroups.indexOfFirst { it.name == name } } ?: -1
            proxyGroupContentTransform(forward = toIndex >= fromIndex)
        },
        label = "proxy_shell_group_switch",
    ) { groupName ->
        val pageGroup =
            groupName?.let { name -> proxyGroups.firstOrNull { it.name == name } } ?: state.selectedNodeGroup
        // The selected layout owns the real scroll surface on the shell right pane.
        // Keyed on the group actually rendered: [groupName] is null while the
        // shell has not selected one, and keying on that would let every group
        // share one saved scroll position.
        val pageGridState = rememberSavedGridState(pageGroup?.name)
        LaunchedEffect(activeGroupName, groupName, pageGridState) {
            if (groupName == activeGroupName) {
                state.updateSplitDetailGridState(pageGridState)
            }
        }
        ProxyNodePage(
            page =
                nodePage.copy(
                    group = pageGroup,
                    gridState = pageGridState,
                ),
            proxyViewModel = proxyViewModel,
            onTestDelay = { pageGroup?.let { group -> proxyViewModel.testDelay(group.name) } },
        )
    }
}

/**
 * Contents of the "More" menu: routing (when the host offers it) and sorting. It is a function so the shell is left
 * with wiring only — reading this one expression tells you what the menu holds.
 */
private fun buildNodeMenuActions(
    sortMode: ProxySortMode,
    onSortSelected: (ProxySortMode) -> Unit,
    onOpenRouting: (() -> Unit)?,
): NodeMenuActions =
    NodeMenuActions(
        sortMode = sortMode,
        onSortSelected = onSortSelected,
        routing = onOpenRouting,
    )

/** Horizontal group ↔ node transition used by the phone and split-shell proxy pages. */
private fun proxyGroupContentTransform(forward: Boolean): ContentTransform {
    val enterMillis = if (forward) 380 else 340
    val exitMillis = if (forward) 340 else 380
    return (slideInHorizontally(
        animationSpec = tween(durationMillis = enterMillis, easing = AnimationSpecs.Legacy),
        initialOffsetX = { width -> if (forward) width else -width / 3 },
    ) + fadeIn(animationSpec = tween(durationMillis = 180, easing = AnimationSpecs.Legacy))) togetherWith
        (slideOutHorizontally(
            animationSpec = tween(durationMillis = exitMillis, easing = AnimationSpecs.Legacy),
            targetOffsetX = { width -> if (forward) -width / 3 else width },
        ) + fadeOut(animationSpec = tween(durationMillis = 160, easing = AnimationSpecs.Legacy)))
}

private suspend fun ScrollBehavior.syncFromScrollSurface(
    atTop: Boolean,
    rampPx: Float,
) {
    if (atTop) {
        state.contentOffset = 0f
        state.heightOffset = 0f
        return
    }
    state.contentOffset = minOf(state.contentOffset, -rampPx)
    val heightLimit = snapshotFlow { state.heightOffsetLimit }.first { it < 0f && it > -Float.MAX_VALUE }
    state.heightOffset = heightLimit
}
