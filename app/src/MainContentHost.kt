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
import androidx.compose.foundation.gestures.TargetedFlingBehavior
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.input.nestedscroll.NestedScrollConnection
import androidx.compose.ui.input.nestedscroll.NestedScrollSource
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.Velocity
import androidx.compose.ui.unit.dp
import com.arkivanov.decompose.extensions.compose.subscribeAsState
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.LocalRouteTransitionSettled
import com.github.yumeyucca.yumebox.presentation.navigation.PaneRestingRoute
import com.github.yumeyucca.yumebox.presentation.navigation.RouteStack
import com.github.yumeyucca.yumebox.presentation.navigation.RouteStackHost
import com.github.yumeyucca.yumebox.presentation.navigation.WindowLayoutMode
import com.github.yumeyucca.yumebox.presentation.screen.ProxyShellNodeDetail
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarContent
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarDestination
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarTabs
import com.github.yumeyucca.yumebox.presentation.shell.LocalBottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.shell.MainBottomBarDefaults
import com.github.yumeyucca.yumebox.presentation.shell.MainPagerState
import com.github.yumeyucca.yumebox.presentation.shell.rememberBottomBarReservedHeight
import com.github.yumeyucca.yumebox.presentation.shell.rememberMainPagerFlingBehavior
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.verticalBounceContentTransform
import io.github.neoruaa.glasmio.glass.rememberSharedGlassBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.layerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberCanvasBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.trackBackdropPosition
import io.github.neoruaa.glasmio.scaffold.GlasmioNavigationScrollState
import io.github.neoruaa.glasmio.scaffold.rememberGlasmioNavigationScrollState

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
                AppScaffold { leftPadding ->
                    Box(Modifier.fillMaxSize().background(surfaceColor)) {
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
            },
            right = {
                val surfaceColor = AppTheme.scheme.surface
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
                    // but the placeholder root that the proxy tab resets to: anything the user
                    // opened therefore always wins over the node pane.
                    val detailChildStack by detailStack.value.subscribeAsState()
                    val showProxyNodes =
                        tabs.settled == BottomBarDestination.Proxy &&
                            detailChildStack.active.configuration == PaneRestingRoute
                    Box(Modifier.fillMaxSize().background(surfaceColor)) {
                        AnimatedContent(
                            targetState = showProxyNodes,
                            modifier = Modifier.fillMaxSize(),
                            transitionSpec = {
                                verticalBounceContentTransform(forward = targetState)
                            },
                            label = "split_shell_right_pane",
                        ) { nodesVisible ->
                            if (nodesVisible) {
                                AppPageBackdrop {
                                    ProxyShellNodeDetail(mainInnerPadding = rightInnerPadding)
                                }
                            } else {
                                RouteStackHost(stack = detailStack)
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
        AppScaffold { innerPadding ->
            Box(Modifier.fillMaxSize().background(surfaceColor)) {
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

/**
 * The pager is the only horizontal gesture owner on a page. A child that leaves horizontal velocity behind — a
 * horizontally scrollable row, a nested pager — must not turn that leftover fling into a page snap, or the page
 * moves on its own after a drag that was never a page swipe.
 */
private val PagerOwnsHorizontalGestures = object : NestedScrollConnection {}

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
    // The bar samples both pages at their live positions. Page-local glass still reads its own body,
    // and the floating controls are siblings of the recording so they never sample themselves.
    val pagerBackdrop = rememberLayerBackdrop()
    val base = rememberCanvasBackdrop(AppTheme.scheme.surface)
    val bottomBackdrop = rememberSharedGlassBackdrop(base, pagerBackdrop)
    val controls = LocalBottomBarTrailingAction.current
    val surface = controls?.scrollSurface
    val navigationScroll = rememberGlasmioNavigationScrollState(scrollState = surface, enabled = bottomBarVisible)
    LaunchedEffect(surface, bottomBarVisible) {
        if (surface == null || !bottomBarVisible) navigationScroll.expand()
    }
    val hasAccessory = bottomBarVisible && controls?.hasAccessory == true
    val scrollConnection =
        if (hasAccessory) rememberAccessoryScrollConnection(navigationScroll)
        else navigationScroll.nestedScrollConnection
    BoxWithConstraints(Modifier.fillMaxSize()) {
        // Only a short, wide pane has enough room between the *expanded* tabs and the test button.
        val inline = maxWidth > maxHeight && maxHeight < 600.dp && maxWidth >= 480.dp
        val proxyPadding =
            if (hasAccessory && !inline) {
                // Only the proxy list reads the changing clearance; don't recompose the pager on
                // spring frames.
                remember(mainInnerPadding, navigationScroll) {
                    object : PaddingValues by mainInnerPadding {
                        override fun calculateBottomPadding(): Dp {
                            val visible = (1f - navigationScroll.compactProgress.value).coerceIn(0f, 1f)
                            return mainInnerPadding.calculateBottomPadding() +
                                MainBottomBarDefaults.AccessoryReservation * visible
                        }
                    }
                }
            } else mainInnerPadding
        val routeSettled = LocalRouteTransitionSettled.current
        HorizontalPager(
            modifier =
                Modifier.fillMaxSize()
                    .layerBackdrop(pagerBackdrop, reuseContent = true)
                    .trackBackdropPosition(pagerBackdrop)
                    .nestedScroll(scrollConnection),
            state = mainPagerState.pagerState,
            beyondViewportPageCount = if (routeSettled) (tabs.visible.size - 1).coerceAtLeast(0) else 0,
            flingBehavior = pagerFlingBehavior,
            userScrollEnabled = true,
            overscrollEffect = null,
            pageNestedScrollConnection = PagerOwnsHorizontalGestures,
        ) { page ->
            // While Proxy is being inserted, the old and new slots can briefly both resolve to
            // Config.
            if (tabs.isTransitioning && page >= tabs.previous.size) return@HorizontalPager
            val destination = tabs.destinationAt(page)
            AppPageBackdrop {
                MainRootPageContent(
                    state =
                        MainRootPageState(
                            destination = destination,
                            mainInnerPadding =
                                if (destination == BottomBarDestination.Proxy) proxyPadding else mainInnerPadding,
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
                BottomBarContent(
                    navigationScroll,
                    isVisible = bottomBarVisible,
                    destinations = tabs.visible,
                    inlineAccessory = inline,
                )
            }
        }
    }
}

/** Glasmio reveals at the list boundary. Also reveal the accessory on a deliberate reverse scroll mid-list. */
@Composable
private fun rememberAccessoryScrollConnection(navigation: GlasmioNavigationScrollState): NestedScrollConnection {
    val threshold = with(LocalDensity.current) { 64.dp.toPx() }
    val driver = navigation.nestedScrollConnection
    return remember(navigation, threshold) {
        object : NestedScrollConnection by driver {
            private var reverse = 0f
            private var dragging = false
            private var flinging = false

            override fun onPreScroll(available: Offset, source: NestedScrollSource): Offset {
                if (source == NestedScrollSource.UserInput && available.y != 0f && !dragging) {
                    dragging = true
                    flinging = false
                    reverse = 0f
                }
                return driver.onPreScroll(available, source)
            }

            override fun onPostScroll(
                consumed: Offset,
                available: Offset,
                source: NestedScrollSource,
            ): Offset {
                val result = driver.onPostScroll(consumed, available, source)
                if (!navigation.isCompact) {
                    reverse = 0f
                } else if (source == NestedScrollSource.UserInput || flinging) {
                    reverse = (reverse + consumed.y).coerceAtLeast(0f)
                    if (reverse >= threshold) {
                        navigation.expand()
                        reverse = 0f
                    }
                }
                return result
            }

            override suspend fun onPreFling(available: Velocity): Velocity {
                flinging = dragging && available.y != 0f
                dragging = false
                return driver.onPreFling(available)
            }

            override suspend fun onPostFling(consumed: Velocity, available: Velocity): Velocity {
                flinging = false
                return driver.onPostFling(consumed, available)
            }
        }
    }
}
