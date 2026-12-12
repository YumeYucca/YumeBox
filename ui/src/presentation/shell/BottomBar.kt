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

@file:Suppress("UnusedSymbol", "FunctionName")

package com.github.yumeyucca.yumebox.presentation.shell
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.AnimationSpec
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.gestures.TargetedFlingBehavior
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.captionBar
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.pager.PagerDefaults
import androidx.compose.foundation.pager.PagerState
import androidx.compose.material3.LocalContentColor
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.core.locale.YumeLocaleManager
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.glass.BottomNavigationContact
import io.github.neoruaa.glasmio.glass.LocalGlassBackdrop as GlasmioGlassBackdrop
import io.github.neoruaa.glasmio.scaffold.GlasmioNavigationBarWithTrailingItem
import io.github.neoruaa.glasmio.ui.CompactBottomControlSize
import io.github.neoruaa.glasmio.ui.GlasmioNavigationBar
import io.github.neoruaa.glasmio.ui.GlasmioTabItem
import io.github.neoruaa.glasmio.ui.NavigationBarSurfaceHeight
import io.github.yumeyucca.lucide.House
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.SlidersHorizontal
import io.github.yumeyucca.lucide.Waypoints


object MainBottomBarDefaults {
    // The demo caps four destinations at 344dp; retain that per-item width for smaller tab sets.
    val MaxWidthPerTab = UiDp.dp86
    val MinBottomInset = UiDp.dp12
    val BottomMargin = UiDp.dp8

    private const val PagerNavigationDurationMillis = 360

    val PagerAnimationSpec: AnimationSpec<Float> =
        spring(
            stiffness = Spring.StiffnessMediumLow,
            visibilityThreshold = 1f,
        )

    fun pagerNavigationAnimationSpec(pageHops: Int): AnimationSpec<Float> {
        val hops = pageHops.coerceAtLeast(1)
        val durationMillis =
            if (hops <= 2) {
                PagerNavigationDurationMillis
            } else {
                PagerNavigationDurationMillis * hops / 2
            }
        return tween(durationMillis = durationMillis, easing = AnimationSpecs.Legacy)
    }
}

private const val BarWidthDurationMillis = 380
private const val BarVisibilityDurationMillis = 220

@Composable
fun rememberMainPagerFlingBehavior(pagerState: PagerState): TargetedFlingBehavior =
    PagerDefaults.flingBehavior(
        state = pagerState,
        snapAnimationSpec = MainBottomBarDefaults.PagerAnimationSpec,
    )

/** The pager reserves the same space as the floating surface and its safe bottom margin. */
@Composable
fun rememberBottomBarReservedHeight(): Dp = NavigationBarSurfaceHeight + bottomBarMargin()

@Composable
private fun bottomBarMargin(): Dp {
    val density = LocalDensity.current
    val systemBottomInset =
        with(density) {
            maxOf(
                    WindowInsets.navigationBars.getBottom(this),
                    WindowInsets.displayCutout.getBottom(this),
                    WindowInsets.captionBar.getBottom(this),
                )
                .toDp()
        }
    return maxOf(MainBottomBarDefaults.MinBottomInset, systemBottomInset) + MainBottomBarDefaults.BottomMargin
}

/** Floating navigation with the settled page's [BottomBarTrailingAction] beside the tabs. */
@Composable
fun BottomBarContent(
    isVisible: Boolean = true,
    destinations: List<BottomBarDestination> = BottomBarDestination.entries,
) {
    val mainPagerState = LocalMainPagerState.current
    val pagerState = mainPagerState.pagerState
    // Tabs exclude Home: the home page owns its chrome and the bar is hidden there anyway, so the
    // pager's page 0 has no tab. Tab index = pager page index - 1 throughout the math below.
    val tabs = remember(destinations) { destinations.filter { it != BottomBarDestination.Home } }
    if (tabs.isEmpty()) return
    // Follow the target on a tap and the physical page on a swipe. Home has no tab during exit.
    val page = if (mainPagerState.isNavigating) mainPagerState.selectedPage else pagerState.currentPage
    val selectedTabIndex = (page - 1).coerceIn(0, tabs.lastIndex)
    val onItemClick = LocalHandlePageChange.current
    val trailingAction = LocalBottomBarTrailingAction.current?.action
    val capsuleWidth by
        animateDpAsState(
            targetValue = MainBottomBarDefaults.MaxWidthPerTab * tabs.size,
            animationSpec =
                tween(
                    durationMillis = BarWidthDurationMillis,
                    easing = AnimationSpecs.EmphasizedDecelerate,
                ),
            label = "bottom_bar_capsule_width",
        )
    Box(
        modifier = Modifier.fillMaxWidth().padding(horizontal = UiDp.dp20),
        contentAlignment = Alignment.Center,
    ) {
        GlasmioBottomBar(
            tabs = tabs,
            selected = tabs[selectedTabIndex],
            onSelect = onItemClick,
            isVisible = isVisible,
            capsuleWidth = capsuleWidth,
            trailingAction = trailingAction,
        )
    }
}

@Composable
private fun GlasmioBottomBar(
    tabs: List<BottomBarDestination>,
    selected: BottomBarDestination,
    onSelect: (BottomBarDestination) -> Unit,
    isVisible: Boolean,
    capsuleWidth: Dp,
    trailingAction: BottomBarAction?,
) {
    AnimatedVisibility(
        visible = isVisible,
        enter = slideInVertically(tween(BarVisibilityDurationMillis)) { it } + fadeIn(tween(BarVisibilityDurationMillis)),
        exit = slideOutVertically(tween(BarVisibilityDurationMillis)) { it } + fadeOut(tween(BarVisibilityDurationMillis)),
    ) {
        val items = remember(tabs, YumeLocaleManager.activeStrings) {
            tabs.map { destination ->
                GlasmioTabItem<BottomBarDestination>(
                    key = destination,
                    label = destination.label,
                    iconContent = { iconModifier, iconSize, tint ->
                        AppIcon(
                            imageVector = destination.icon,
                            contentDescription = destination.label,
                            modifier = iconModifier.then(Modifier.size(iconSize)),
                            tint = tint,
                        )
                    },
                )
            }
        }
        // This pager keeps its tabs expanded; the adjacent command is not a search destination.
        val compactProgress = remember { mutableFloatStateOf(0f) }
        val gap = UiDp.dp8
        val actionWidth = if (trailingAction == null) UiDp.dp0 else gap + NavigationBarSurfaceHeight
        val barModifier =
            Modifier.padding(bottom = bottomBarMargin()).widthIn(max = capsuleWidth + actionWidth)
        if (trailingAction == null) {
            BottomNavigationContact(backdrop = GlasmioGlassBackdrop.current, modifier = barModifier) {
                GlasmioNavigationBar(
                    items = items,
                    selectedKey = selected,
                    onSelected = onSelect,
                    onReselect = onSelect,
                    onExpand = { compactProgress.floatValue = 0f },
                    compactProgress = compactProgress,
                    compactSize = CompactBottomControlSize,
                    modifier = Modifier.weight(1f),
                )
            }
        } else {
            val trailingKey = remember(trailingAction) { Any() }
            val trailingItem =
                remember(trailingAction, trailingKey) {
                    GlasmioTabItem<Any>(
                        key = trailingKey,
                        label = "",
                        iconContent = { iconModifier, iconSize, tint ->
                            Box(iconModifier.then(Modifier.size(iconSize))) {
                                CompositionLocalProvider(LocalContentColor provides tint) {
                                    trailingAction.content()
                                }
                            }
                        },
                    )
                }
            val mainItems =
                remember(items) {
                    items.map {
                        GlasmioTabItem<Any>(
                            key = it.key,
                            label = it.label,
                            contentDescription = it.contentDescription,
                            iconContent = it.iconContent,
                        )
                    }
                }
            GlasmioNavigationBarWithTrailingItem(
                items = mainItems,
                trailingItem = trailingItem,
                selectedKey = selected,
                onSelected = { key ->
                    if (key === trailingKey) trailingAction.onClick() else onSelect(key as BottomBarDestination)
                },
                onReselect = null,
                onExpand = { compactProgress.floatValue = 0f },
                compactProgress = compactProgress,
                compactSize = CompactBottomControlSize,
                backdrop = GlasmioGlassBackdrop.current,
                modifier = barModifier,
            )
        }
    }
}

enum class BottomBarDestination(val icon: ImageVector) {
    Home(Lucide.House),
    Proxy(Lucide.Waypoints),
    Config(Lucide.SlidersHorizontal);

    val label: String
        get() =
            when (this) {
                Home -> YumeTxt.Component.BottomBar.Home
                Proxy -> YumeTxt.Component.BottomBar.Proxy
                Config -> YumeTxt.Component.BottomBar.Config
            }
}
