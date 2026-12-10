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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.AnimationSpec
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.gestures.TargetedFlingBehavior
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.captionBar
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.pager.PagerDefaults
import androidx.compose.foundation.pager.PagerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ArrowDownUp
import com.github.yumeyucca.yumebox.presentation.icon.yume.House
import com.github.yumeyucca.yumebox.presentation.icon.yume.PackageCheck
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.LocalGlassBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.glass.GlassIconButton
import top.yukonga.miuix.kmp.glass.GlassMotion
import top.yukonga.miuix.kmp.glass.GlassNavigationBar
import top.yukonga.miuix.kmp.glass.GlassNavigationBarDefaults
import top.yukonga.miuix.kmp.glass.GlassNavigationItem
import top.yukonga.miuix.kmp.material.GlassShadows

object MainBottomBarDefaults {
    // The demo caps four destinations at 344dp; retain that per-item width for smaller tab sets.
    val MaxWidthPerTab = 86.dp
    val MinBottomMargin = UiDp.dp24
    val BarHeight = GlassNavigationBarDefaults.Height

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

@Composable
fun rememberMainPagerFlingBehavior(pagerState: PagerState): TargetedFlingBehavior =
    PagerDefaults.flingBehavior(
        state = pagerState,
        snapAnimationSpec = MainBottomBarDefaults.PagerAnimationSpec,
    )

/** Height reserved for the bar and Miuix's default bottom inset. */
@Composable
fun rememberBottomBarReservedHeight(): Dp {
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
    return remember(systemBottomInset) {
        MainBottomBarDefaults.BarHeight + maxOf(MainBottomBarDefaults.MinBottomMargin, systemBottomInset)
    }
}

/**
 * The main navigation: Miuix's floating glass [GlassNavigationBar] — capsule, indicator, item metrics, show/hide and
 * the space it keeps from the trailing action are the library's — with the settled page's own action beside it.
 *
 * [trailingAction] comes from whichever page registered one through [BottomBarTrailingAction], which is what keeps the
 * top bar's action slot for page chrome instead of page commands.
 */
@Composable
fun BottomBarContent(
    isVisible: Boolean = true,
    destinations: List<BottomBarDestination> = BottomBarDestination.entries,
) {
    val bottomBarScrollBehavior = LocalBottomBarScrollBehavior.current
    val mainPagerState = LocalMainPagerState.current
    val pagerState = mainPagerState.pagerState
    // Tabs exclude Home: the home page owns its chrome and the bar is hidden there anyway, so the
    // pager's page 0 has no tab. Tab index = pager page index - 1 throughout the math below.
    val tabs = remember(destinations) { destinations.filter { it != BottomBarDestination.Home } }
    if (tabs.isEmpty()) return
    // Selection and indicator must share the pager's physical position. selectedPage is updated
    // optimistically before navigation starts, so the settled page wins until the pager moves.
    val selectedTabIndex =
        (if (mainPagerState.isNavigating) mainPagerState.selectedPage else pagerState.currentPage) - 1
    val bottomBarVisible = isVisible && (bottomBarScrollBehavior?.isBottomBarVisible ?: true)
    // Taps go straight to the pager: it owns the "this page is already showing" rule.
    val onItemClick: (BottomBarDestination) -> Unit = LocalHandlePageChange.current
    val items = remember(tabs) { tabs.map { GlassNavigationItem(icon = it.icon, label = it.label) } }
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
    val actionWidth by
        animateDpAsState(
            targetValue =
                if (trailingAction != null) {
                    MainBottomBarDefaults.BarHeight + GlassNavigationBarDefaults.ActionSpacing
                } else {
                    0.dp
                },
            animationSpec = GlassMotion.navShowHide(),
            label = "bottom_bar_action_width",
        )

    Box(
        modifier = Modifier.fillMaxWidth().padding(horizontal = UiDp.dp24),
        contentAlignment = Alignment.Center,
    ) {
        GlassNavigationBar(
            items = items,
            selectedIndex = selectedTabIndex.coerceIn(0, tabs.lastIndex),
            onSelect = { index -> tabs.getOrNull(index)?.let(onItemClick) },
            backdrop = LocalGlassBackdrop.current,
            visible = bottomBarVisible,
            modifier = Modifier.widthIn(max = capsuleWidth + actionWidth),
            trailingAction =
                if (trailingAction != null) {
                    {
                        GlassIconButton(
                            onClick = trailingAction.onClick,
                            backdrop = LocalGlassBackdrop.current,
                            size = GlassNavigationBarDefaults.Height,
                            shadow = GlassShadows.Float,
                        ) {
                            AnimatedContent(
                                targetState = trailingAction,
                                transitionSpec = { fadeIn(tween(180)) togetherWith fadeOut(tween(180)) },
                                label = "bottom_bar_action",
                            ) { action ->
                                Box(
                                    modifier = if (action === trailingAction) Modifier else Modifier.clearAndSetSemantics { },
                                ) { action.content() }
                            }
                        }
                    }
                } else {
                    null
                },
        )
    }
}

enum class BottomBarDestination(val icon: ImageVector) {
    Home(Yume.House),
    Proxy(Yume.ArrowDownUp),
    Config(Yume.PackageCheck);

    val label: String
        get() =
            when (this) {
                Home -> YumeTxt.Component.BottomBar.Home
                Proxy -> YumeTxt.Component.BottomBar.Proxy
                Config -> YumeTxt.Component.BottomBar.Config
            }
}
