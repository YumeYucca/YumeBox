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
import androidx.compose.animation.AnimatedContentTransitionScope
import androidx.compose.animation.ContentTransform
import androidx.compose.animation.core.EaseInOut
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.calculateEndPadding
import androidx.compose.foundation.layout.calculateStartPadding
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalLayoutDirection
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppScaffold
import com.github.yumeyucca.yumebox.presentation.component.rememberAppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.navigation.LocalDetailNavigator
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeSortSheet
import com.github.yumeyucca.yumebox.presentation.screen.node.ProvideProxyDelayFlows
import com.github.yumeyucca.yumebox.presentation.search.PageSearchLayout
import com.github.yumeyucca.yumebox.presentation.search.rememberPageSearchState
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import io.github.yumeyucca.lucide.Gauge
import io.github.yumeyucca.lucide.Lucide
import org.koin.androidx.compose.koinViewModel

/**
 * The search field filters node pages by proxy name; on the group list it filters the group names, so the bar's
 * search action is never inert.
 */
private fun List<ProxyGroupInfo>.matchingQuery(query: String): List<ProxyGroupInfo> {
    val normalized = query.trim()
    return if (normalized.isEmpty()) this else filter { it.name.contains(normalized, ignoreCase = true) }
}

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
    val scrollBehavior = rememberAppScrollBehavior(state.activeScrollSurface)
    val tabListState = if (state.proxyListTabs.isEmpty()) null else state.activeScrollSurface as? LazyListState
    val nodeName = state.nodePage?.group?.name
    val search = rememberPageSearchState()
    LaunchedEffect(nodeName) {
        if (nodeName != null) scrollBehavior.contentOffset = 0f
    }
    var sortSheetExpanded by remember { mutableStateOf(false) }
    // Only leaving the page closes search; keying the node name here collapsed it the moment a node page opened.
    LaunchedEffect(isActive) {
        if (!isActive) {
            search.close()
            state.nodeSearchQuery = ""
        }
    }
    LaunchedEffect(nodeName) { sortSheetExpanded = false }

    BottomBarTrailingAction(
        isActive = isActive && pane != ProxyPageMode.SplitDetail,
        scrollSurface = state.activeScrollSurface,
        onClick = { proxyViewModel.testDelay() },
        icon = Lucide.Gauge,
        contentDescription = YumeTxt.Proxy.Action.Test,
    )

    // The shell supplies only the system-bar edges belonging to this pane. Inset the whole
    // page once so the title, anchored menu, search field, tabs and rows share those edges.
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
                        searchEnabled = state.nodePage != null,
                        scrollBehavior = scrollBehavior,
                        onResourcesClick = onOpenRouting,
                        onSortClick = { sortSheetExpanded = true },
                        search = search,
                    )
                },
            ) { scaffoldPadding ->
                val contentPadding =
                    proxyPagePadding(
                        scaffoldPadding = scaffoldPadding,
                        mainPadding = mainInnerPadding,
                        hasTabs = tabListState != null,
                        searching = search.isActive,
                    )
                // Only the body moves. Keep the title, actions and category row in the scaffold.
                AnimatedContent(
                    targetState = state.nodePage,
                    contentKey = { it?.group?.name },
                    modifier = Modifier.fillMaxSize(),
                    transitionSpec = {
                        val forward =
                            if (pane == ProxyPageMode.SplitDetail) {
                                val from = initialState?.group?.name
                                val to = targetState?.group?.name
                                proxyGroups.indexOfFirst { it.name == to } >= proxyGroups.indexOfFirst { it.name == from }
                            } else {
                                targetState != null
                            }
                        proxyGroupContentTransform(forward)
                    },
                    label = "proxy_content_slide",
                ) { page ->
                    Box(Modifier.fillMaxSize()) {
                        if (page != null) {
                            ProxyNodePage(
                                page = page,
                                sortMode = sortMode,
                                delayTests = delayTests,
                                contentPadding = contentPadding,
                                scrollBehavior = scrollBehavior,
                                showCategoryTabs = tabListState != null,
                                proxyViewModel = proxyViewModel,
                            )
                        } else if (pane != ProxyPageMode.SplitDetail && proxyGroups.isNotEmpty()) {
                            ProxyCategoryPager(
                                pageCount = state.proxyListTabs.size.coerceAtLeast(1),
                                selectedPage = state.proxyListTabIndex,
                            ) { index ->
                                ProxyContent(
                                    proxyGroups = state.groupsForTab(index).matchingQuery(state.nodeSearchQuery),
                                    scrollBehavior = scrollBehavior,
                                    contentPadding = contentPadding,
                                    testingGroupNames = delayTests.groupNames,
                                    onGroupClick = selectionController::selectGroup,
                                    onGroupTest = { group -> proxyViewModel.testDelay(group.name) },
                                    listState = state.listStateForTab(index),
                                    showCategoryTabs = tabListState != null,
                                    // The pager keeps every page mounted, so the chosen tab only takes over the
                                    // scroll once the slide is over; anchoring on sibling disposal keeps the card
                                    // under the finger instead of letting the new page jump to its own scroll.
                                    anchoredPages = state.proxyListTabs.size > 1,
                                )
                            }
                        }
                    }
                }
                if (tabListState != null) {
                    ProxyGroupTabs(
                        labels = state.proxyListTabs,
                        selectedIndex = state.proxyListTabIndex,
                        onSelect = state::selectProxyListTab,
                        listState = tabListState,
                        scrollBehavior = scrollBehavior,
                    )
                }
            }
            NodeSortSheet(
                show = sortSheetExpanded,
                sortMode = sortMode,
                onSortSelected = proxyViewModel::setSortMode,
                onDismiss = { sortSheetExpanded = false },
            )
            if (state.nodePage != null) search.PageSearchLayout(
                query = state.nodeSearchQuery,
                onQueryChange = { state.nodeSearchQuery = it },
                placeholder = YumeTxt.Component.Editor.Action.Search,
                // Consume the shell inset so IME and navigation padding add only the uncovered portion.
                modifier = Modifier.windowInsetsPadding(WindowInsets(bottom = mainInnerPadding.calculateBottomPadding())),
            )
        }
    }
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
        // A second tap can cancel a slide before the nearest page changes.
        if (pagerState.currentPage != page || pagerState.currentPageOffsetFraction != 0f) {
            pagerState.animateScrollToPage(page, animationSpec = tween(durationMillis = 300, easing = EaseInOut))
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

/** Match the route stack's fade, slide and scale without putting either pane on a second back stack. */
private fun AnimatedContentTransitionScope<*>.proxyGroupContentTransform(forward: Boolean): ContentTransform {
    val direction =
        if (forward) AnimatedContentTransitionScope.SlideDirection.Start
        else AnimatedContentTransitionScope.SlideDirection.End
    return (slideIntoContainer(direction, tween(400)) + fadeIn(tween(300)) + scaleIn(tween(500), initialScale = 0.95f))
        .togetherWith(
            slideOutOfContainer(direction, tween(400)) + fadeOut(tween(300)) + scaleOut(tween(500), targetScale = 0.95f)
        )
}
