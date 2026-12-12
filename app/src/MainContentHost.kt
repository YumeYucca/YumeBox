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

package com.github.yumeyucca.yumebox

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.TargetedFlingBehavior
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.PagerDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.unit.Dp
import com.arkivanov.decompose.extensions.compose.subscribeAsState
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.PaneRestingRoute
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.navigation.RouteStack
import com.github.yumeyucca.yumebox.presentation.navigation.RouteStackHost
import com.github.yumeyucca.yumebox.presentation.navigation.WindowLayoutMode
import com.github.yumeyucca.yumebox.presentation.screen.ProxyShellNodeDetail
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarContent
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarDestination
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarTabs
import com.github.yumeyucca.yumebox.presentation.shell.LocalBottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.shell.MainPagerState
import com.github.yumeyucca.yumebox.presentation.shell.rememberBottomBarReservedHeight
import com.github.yumeyucca.yumebox.presentation.shell.rememberMainPagerFlingBehavior
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalGlassBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.LocalOverlayBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.LocalRootOverlayBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.verticalBounceContentTransform
import com.github.yumeyucca.yumebox.screen.rules.RulesProvidersTab
import io.github.neoruaa.glasmio.glass.LocalBlurBackdrop
import io.github.neoruaa.glasmio.scaffold.rememberGlasmioNavigationScrollState
import io.github.neoruaa.glasmio.glass.glassBackdropSource
import io.github.neoruaa.glasmio.glass.rememberDetachedSharedGlassBackdrop
import io.github.neoruaa.glasmio.glass.rememberSharedGlassBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.trackBackdropPosition

/**
 * Hosts the main pager (and optional tablet dual-pane shell).
 *
 * Split shell: each pane owns a Scaffold root so sheets/dialogs stay pane-local and can cover the floating bottom bar
 * on the left without spanning the full window.
 */
@Composable
internal fun MainContentHost(
    windowLayoutMode: WindowLayoutMode,
    mainPagerState: MainPagerState,
    tabs: BottomBarTabs,
    bottomBarVisible: Boolean,
    home: MoeHomeFrame,
    detailStack: RouteStack,
    splitLeftFraction: Float,
    onSplitLeftFractionChange: (Float) -> Unit,
    onOpenPanel: () -> Unit,
) {
    val detailNavigator = detailStack.navigator
    val visibleBottomBarReservedHeight = rememberBottomBarReservedHeight()
    // The bar yields to the page that hides it, and the space it takes has to yield with it:
    // reserving a full bar's worth of padding while it is hidden left a dead band under every list.
    val bottomBarReservedHeight by
        animateDpAsState(
            targetValue = if (bottomBarVisible) visibleBottomBarReservedHeight else UiDp.dp0,
            // Matches the bar's own hide duration (BottomBar's exit translate): a longer tween
            // would keep
            // a strip of padding after the bar has already left the screen.
            animationSpec = tween(durationMillis = 220, easing = FastOutSlowInEasing),
            label = "main_bottom_bar_reserved_height",
        )
    val pagerFlingBehavior = rememberMainPagerFlingBehavior(mainPagerState.pagerState)
    // The split shell's left pane is only 280–420dp wide; rendering the phone Moe layout there
    // clips the rail clock and squeezes the panel against the divider (issue #151 items 1/3/8),
    // so the pager inside the pane always uses the tablet (card) home layout.
    val leftLayoutMode = WindowLayoutMode.RailSingle
    if (windowLayoutMode.usesSplitShell) {
        DualPaneLayout(
            left = {
                val surfaceColor = AppTheme.scheme.surface
                val leftOverlayBackdrop = rememberAppLayerBackdrop()
                CompositionLocalProvider(
                    LocalRootOverlayBackdrop provides leftOverlayBackdrop,
                    LocalOverlayBackdrop provides leftOverlayBackdrop,
                ) {
                    AppScaffold { leftPadding ->
                        Box(Modifier.fillMaxSize().appLayerBackdrop(leftOverlayBackdrop).background(surfaceColor)) {
                            MainPagerHost(
                                layoutMode = leftLayoutMode,
                                mainInnerPadding =
                                    paneInnerPadding(
                                        scaffoldPadding = leftPadding,
                                        reserveBottomBar = true,
                                        bottomBarReservedHeight = bottomBarReservedHeight,
                                        horizontalInset = PaneHorizontalInset.Start,
                                    ),
                                mainPagerState = mainPagerState,
                                pagerFlingBehavior = pagerFlingBehavior,
                                tabs = tabs,
                                bottomBarVisible = bottomBarVisible,
                                home = home,
                                onOpenPanel = onOpenPanel,
                            )
                        }
                    }
                }
            },
            right = {
                val surfaceColor = AppTheme.scheme.surface
                val rightOverlayBackdrop = rememberAppLayerBackdrop()
                CompositionLocalProvider(
                    LocalGlassBackdrop provides null,
                    LocalRootOverlayBackdrop provides rightOverlayBackdrop,
                    LocalOverlayBackdrop provides rightOverlayBackdrop,
                ) {
                    AppScaffold { rightPadding ->
                        val rightInnerPadding =
                            paneInnerPadding(
                                scaffoldPadding = rightPadding,
                                // The bar belongs to the shell's own bottom, not to this pane.
                                reserveBottomBar = false,
                                bottomBarReservedHeight = bottomBarReservedHeight,
                                horizontalInset = PaneHorizontalInset.End,
                            )
                        // The pane shows the node detail only while the stack still holds nothing
                        // but the
                        // placeholder root that the proxy tab resets to: anything the user opened
                        // (a deep
                        // link, the routing page) therefore always wins over the node pane.
                        // Remembered so the node pane keeps skipping: a fresh lambda would make it
                        // recompose every time this pane does.
                        val openRoutingInPane: () -> Unit =
                            remember(detailNavigator) {
                                { detailNavigator.push(Route.RulesAndProviders(RulesProvidersTab.Rules)) }
                            }
                        val detailChildStack by detailStack.value.subscribeAsState()
                        val showProxyNodes =
                            tabs.settled == BottomBarDestination.Proxy &&
                                detailChildStack.active.configuration == PaneRestingRoute
                        Box(Modifier.fillMaxSize().appLayerBackdrop(rightOverlayBackdrop).background(surfaceColor)) {
                            AnimatedContent(
                                targetState = showProxyNodes,
                                modifier = Modifier.fillMaxSize(),
                                transitionSpec = { verticalBounceContentTransform(forward = targetState) },
                                label = "split_shell_right_pane",
                            ) { nodesVisible ->
                                if (nodesVisible) {
                                    ProxyShellNodeDetail(
                                        mainInnerPadding = rightInnerPadding,
                                        onOpenRouting = openRoutingInPane,
                                    )
                                } else {
                                    RouteStackHost(stack = detailStack)
                                }
                            }
                        }
                    }
                }
            },
            initialLeftFraction = splitLeftFraction,
            minLeftWidth = UiDp.dp280,
            maxLeftWidth = UiDp.dp420,
            minRightWidth = UiDp.dp320,
            onLeftFractionChange = onSplitLeftFractionChange,
        )
    } else {
        val surfaceColor = AppTheme.scheme.surface
        val overlayBackdrop = rememberAppLayerBackdrop()
        CompositionLocalProvider(
            LocalRootOverlayBackdrop provides overlayBackdrop,
            LocalOverlayBackdrop provides overlayBackdrop,
        ) {
            AppScaffold { innerPadding ->
                Box(Modifier.fillMaxSize().appLayerBackdrop(overlayBackdrop).background(surfaceColor)) {
                    MainPagerHost(
                        layoutMode = windowLayoutMode,
                        mainInnerPadding =
                            paneInnerPadding(
                                scaffoldPadding = innerPadding,
                                reserveBottomBar = true,
                                bottomBarReservedHeight = bottomBarReservedHeight,
                                horizontalInset = PaneHorizontalInset.Both,
                            ),
                        mainPagerState = mainPagerState,
                        pagerFlingBehavior = pagerFlingBehavior,
                        tabs = tabs,
                        bottomBarVisible = bottomBarVisible,
                        home = home,
                        onOpenPanel = onOpenPanel,
                    )
                }
            }
        }
    }
}

/** Which screen edges a pane actually touches; the divider-facing edge has no system bar to clear. */
private enum class PaneHorizontalInset {
    Both,
    Start,
    End,
}

/**
 * Inner padding of a pager pane: the Scaffold's own insets plus the floating bottom bar's reserved height when the pane
 * draws the bar, and the system bars horizontally on whichever side the pane sits.
 */
@Composable
private fun paneInnerPadding(
    scaffoldPadding: PaddingValues,
    reserveBottomBar: Boolean,
    bottomBarReservedHeight: Dp,
    horizontalInset: PaneHorizontalInset,
): PaddingValues {
    val layoutDirection = LocalLayoutDirection.current
    val bottomExtra = bottomBarReservedHeight.takeIf { reserveBottomBar } ?: UiDp.dp0
    val systemBars = WindowInsets.systemBars.asPaddingValues()
    val startInset = systemBars.calculateStartPadding(layoutDirection)
    val endInset = systemBars.calculateEndPadding(layoutDirection)
    return PaddingValues(
        top = scaffoldPadding.calculateTopPadding(),
        bottom = maxOf(scaffoldPadding.calculateBottomPadding(), bottomExtra),
        start = startInset.takeIf { horizontalInset != PaneHorizontalInset.End } ?: UiDp.dp0,
        end = endInset.takeIf { horizontalInset != PaneHorizontalInset.Start } ?: UiDp.dp0,
    )
}

@Composable
private fun MainPagerHost(
    layoutMode: WindowLayoutMode,
    mainInnerPadding: PaddingValues,
    mainPagerState: MainPagerState,
    pagerFlingBehavior: TargetedFlingBehavior,
    tabs: BottomBarTabs,
    bottomBarVisible: Boolean,
    home: MoeHomeFrame,
    onOpenPanel: () -> Unit,
) {
    // The floating bar samples the live pager without replaying it: recording only, no reuse.
    val pagerBackdrop = rememberLayerBackdrop()
    val bottomBackdrop = rememberSharedGlassBackdrop(pagerBackdrop, pagerBackdrop)
    // Sheets and dialogs sample this instead of replaying the live pager display list on every frame of
    // their open/drag animation. The detached capture is off until a modal is up; while the pager is
    // parked its texture stays valid, and pages (the home clock included) draw rather than animate
    // RenderThread-only, so a parked frame means unchanged pixels.
    val modalActive = remember { mutableStateOf(false) }
    val pageBackdrop = rememberDetachedSharedGlassBackdrop(bottomBackdrop) { modalActive.value }
    // Releases the flag when the tab changes under an open modal, so a capture is never held over a
    // pager that is sliding.
    val pagerMotion = remember { mutableStateOf(false) }
    LaunchedEffect(mainPagerState.pagerState) {
        snapshotFlow { mainPagerState.pagerState.isScrollInProgress }.collect { pagerMotion.value = it }
    }
    LaunchedEffect(pagerMotion.value) {
        if (pagerMotion.value) modalActive.value = false
    }
    val surface = LocalBottomBarTrailingAction.current?.scrollSurface
    val navigationScroll = rememberGlasmioNavigationScrollState(scrollState = surface, enabled = bottomBarVisible)
    LaunchedEffect(surface, bottomBarVisible) {
        if (surface == null || !bottomBarVisible) navigationScroll.expand()
    }
    val pagerModifier =
        Modifier.fillMaxSize()
            .nestedScroll(navigationScroll.nestedScrollConnection)
            .glassBackdropSource(pagerBackdrop)
            .trackBackdropPosition(pagerBackdrop)
    Box(Modifier.fillMaxSize()) {
        HorizontalPager(
            modifier = pagerModifier,
            state = mainPagerState.pagerState,
            beyondViewportPageCount = (tabs.visible.size - 1).coerceAtLeast(0),
            flingBehavior = pagerFlingBehavior,
            userScrollEnabled = true,
            overscrollEffect = null,
            pageNestedScrollConnection =
                PagerDefaults.pageNestedScrollConnection(
                    state = mainPagerState.pagerState,
                    orientation = Orientation.Horizontal,
                ),
        ) { page ->
            val destination = tabs.destinationAt(page)
            // The dialog samples the recorded pager, not the bottom bar or its own window.
            LaunchedEffect(destination, pagerMotion.value) {
                modalActive.value = destination == tabs.settled && !pagerMotion.value
            }
            CompositionLocalProvider(LocalBlurBackdrop provides pageBackdrop) {
                MainRootPageContent(
                    state =
                        MainRootPageState(
                            destination = destination,
                            mainInnerPadding = mainInnerPadding,
                            home = home,
                            isActive = destination == tabs.settled,
                            windowLayoutMode = layoutMode,
                            onOpenPanel = onOpenPanel,
                        )
                )
            }
        }

        Column(
            modifier = Modifier.fillMaxSize(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Bottom,
        ) {
            AppGlassContent(bottomBackdrop) {
                BottomBarContent(navigationScroll, isVisible = bottomBarVisible, destinations = tabs.visible)
            }
        }
    }
}
