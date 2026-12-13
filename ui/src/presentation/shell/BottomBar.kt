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

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.EnterExitState
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.AnimationSpec
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.gestures.TargetedFlingBehavior
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.captionBar
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.pager.PagerDefaults
import androidx.compose.foundation.pager.PagerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.graphics.BlurEffect
import androidx.compose.ui.graphics.TileMode
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.layer.drawLayer
import androidx.compose.ui.graphics.rememberGraphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.layout
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.lerp
import com.github.yumeyucca.yumebox.core.locale.YumeLocaleManager
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.core.LocalGlassColors
import io.github.neoruaa.glasmio.glass.BottomNavigationContact
import io.github.neoruaa.glasmio.glass.GlassSurfaceStyle
import io.github.neoruaa.glasmio.glass.LocalGlassBackdrop as GlasmioGlassBackdrop
import io.github.neoruaa.glasmio.glass.createAnimatedBlurComposeRenderEffect
import io.github.neoruaa.glasmio.scaffold.GlasmioNavigationScrollState
import io.github.neoruaa.glasmio.scaffold.glasmioNavigationScrollHint
import io.github.neoruaa.glasmio.ui.CompactBottomControlIconSize
import io.github.neoruaa.glasmio.ui.CompactBottomControlSize
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.GlasmioNavigationBar
import io.github.neoruaa.glasmio.ui.GlasmioTabItem
import io.github.neoruaa.glasmio.ui.NavigationBarSurfaceHeight
import io.github.yumeyucca.lucide.ArrowDownUp
import io.github.yumeyucca.lucide.House
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.PackageCheck
import kotlin.math.PI
import kotlin.math.pow
import kotlin.math.roundToInt

object MainBottomBarDefaults {
    // The demo caps four destinations at 344dp; retain that per-item width for smaller tab sets.
    val MaxWidthPerTab = UiDp.dp86
    val MinBottomInset = UiDp.dp12
    val BottomMargin = UiDp.dp8
    val AccessoryReservation = CompactBottomControlSize + UiDp.dp8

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

/**
 * Miuix `navShowHide`: critically damped with a 0.3 s response, so the bar settles instead of
 * snapping.
 */
private val BarVisibilitySpec =
    spring<Float>(
        dampingRatio = 1f,
        stiffness = (2 * PI / 0.3).pow(2).toFloat(),
    )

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
    return maxOf(MainBottomBarDefaults.MinBottomInset, systemBottomInset) +
        MainBottomBarDefaults.BottomMargin
}

/** Floating navigation with the settled page's [BottomBarTrailingAction] beside the tabs. */
@Composable
fun BottomBarContent(
    navigationScroll: GlasmioNavigationScrollState,
    isVisible: Boolean = true,
    destinations: List<BottomBarDestination> = BottomBarDestination.entries,
    inlineAccessory: Boolean = false,
) {
    val mainPagerState = LocalMainPagerState.current
    val pagerState = mainPagerState.pagerState
    // Tabs exclude Home: the home page owns its chrome and the bar is hidden there anyway, so the
    // pager's page 0 has no tab. Tab index = pager page index - 1 throughout the math below.
    val tabs = remember(destinations) { destinations.filter { it != BottomBarDestination.Home } }
    if (tabs.isEmpty()) return
    // Follow the target on a tap and the physical page on a swipe. Home has no tab during exit.
    val page =
        if (mainPagerState.isNavigating) mainPagerState.selectedPage else pagerState.currentPage
    val selectedTabIndex = (page - 1).coerceIn(0, tabs.lastIndex)
    val onItemClick = LocalHandlePageChange.current
    val actions = LocalBottomBarTrailingAction.current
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
    GlasmioBottomBar(
        navigationScroll = navigationScroll,
        tabs = tabs,
        selected = tabs[selectedTabIndex],
        onSelect = onItemClick,
        isVisible = isVisible,
        capsuleWidth = capsuleWidth,
        accessory = actions?.accessory,
        inlineAccessory = inlineAccessory,
        trailingAction = actions?.action,
    )
}

@Composable
private fun GlasmioBottomBar(
    navigationScroll: GlasmioNavigationScrollState,
    tabs: List<BottomBarDestination>,
    selected: BottomBarDestination,
    onSelect: (BottomBarDestination) -> Unit,
    isVisible: Boolean,
    capsuleWidth: Dp,
    accessory: BottomBarAccessorySlot?,
    inlineAccessory: Boolean,
    trailingAction: BottomBarAction?,
) {
    AnimatedVisibility(
        visible = isVisible,
        enter =
            scaleIn(initialScale = 0.6f, animationSpec = BarVisibilitySpec) +
                fadeIn(animationSpec = BarVisibilitySpec),
        exit =
            scaleOut(targetScale = 0.6f, animationSpec = BarVisibilitySpec) +
                fadeOut(animationSpec = BarVisibilitySpec),
    ) {
        // Miuix faded, scaled and defocused the bar on the same spring; keep that motion instead of
        // a slide.
        val visibility by
            transition.animateFloat(
                transitionSpec = { BarVisibilitySpec },
                label = "bottom_bar_visibility",
            ) { state ->
                if (state == EnterExitState.Visible) 1f else 0f
            }
        val items =
            remember(tabs, YumeLocaleManager.activeStrings) {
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
        val compactProgress = navigationScroll.compactProgress
        val onExpand = remember(navigationScroll) { navigationScroll::expand }
        val backdrop = GlasmioGlassBackdrop.current
        // The shared hint pivots around the whole regular allocation, even with the accessory
        // inline.
        Box(
            contentAlignment = Alignment.BottomCenter,
            modifier =
                Modifier.fillMaxWidth()
                    .padding(horizontal = UiDp.dp16)
                    .glasmioNavigationScrollHint(navigationScroll.scrollHintProgress)
                    .padding(bottom = bottomBarMargin())
                    .graphicsLayer {
                        val blurPx = (1f - visibility) * 18.dp.toPx()
                        renderEffect =
                            if (blurPx > 0.5f) BlurEffect(blurPx, blurPx, TileMode.Decal) else null
                    },
        ) {
            BottomNavigationContact(backdrop = backdrop) {
                Box(Modifier.weight(1f).padding(end = UiDp.dp8)) {
                    GlasmioNavigationBar(
                        items = items,
                        selectedKey = selected,
                        onSelected = onSelect,
                        onReselect = onSelect,
                        onExpand = onExpand,
                        compactProgress = compactProgress,
                        compactSize = CompactBottomControlSize,
                        modifier = Modifier.width(capsuleWidth),
                    )
                }
                // Reuse one glass surface across page changes. Only its symbol changes in place.
                BottomControlTransition(trailingAction, contentKey = { it != null }) { action ->
                    Box(
                        Modifier.size(NavigationBarSurfaceHeight),
                        contentAlignment = Alignment.Center,
                    ) {
                        GlasmioIconButton(
                            onClick = action.onClick,
                            enabled = trailingAction != null,
                            backdrop = backdrop,
                            style = GlassSurfaceStyle.Navigation,
                            nativeNavigationFlex = true,
                            morphProgress = compactProgress,
                            morphCaptureWidth = NavigationBarSurfaceHeight,
                            modifier =
                                Modifier.layout { measurable, constraints ->
                                    val side =
                                        lerp(
                                                NavigationBarSurfaceHeight,
                                                CompactBottomControlSize,
                                                compactProgress.value,
                                            )
                                            .roundToPx()
                                            .coerceIn(0, constraints.maxWidth)
                                    val button =
                                        measurable.measure(
                                            androidx.compose.ui.unit.Constraints.fixed(side, side)
                                        )
                                    layout(side, side) { button.placeRelative(0, 0) }
                                },
                        ) {
                            BottomControlTransition(action.icon()) { icon ->
                                AppIcon(
                                    imageVector = icon,
                                    contentDescription = action.contentDescription(),
                                    modifier =
                                        Modifier.size(CompactBottomControlIconSize).graphicsLayer {
                                            val p = compactProgress.value.coerceIn(0f, 1f)
                                            scaleX = 1f - .18f * p
                                            scaleY = scaleX
                                        },
                                    tint = LocalGlassColors.current.content,
                                )
                            }
                        }
                    }
                }
            }
            // Reopening during an exit replaces the slot instead of mounting two group capsules.
            BottomControlTransition(accessory, contentKey = { it != null }) { slot ->
                BottomAccessorySurface(slot, navigationScroll, capsuleWidth, inlineAccessory)
            }
        }
    }
}

/**
 * Keep outgoing controls mounted until their spring finishes, without animating the bar's
 * allocation.
 */
@Composable
internal fun <T : Any> BottomControlTransition(
    target: T?,
    modifier: Modifier = Modifier,
    contentKey: (T?) -> Any? = { it },
    content: @Composable (T) -> Unit,
) {
    AnimatedContent(
        targetState = target,
        contentKey = contentKey,
        modifier = modifier,
        contentAlignment = Alignment.BottomCenter,
        transitionSpec = { (EnterTransition.None togetherWith ExitTransition.None) using null },
        label = "bottom_control",
    ) { item ->
        if (item == null) return@AnimatedContent
        val progress =
            transition.animateFloat(
                transitionSpec = { AnimationSpecs.TopBar.ActionSpring },
                label = "bottom_control_presence",
            ) {
                if (it == EnterExitState.Visible) 1f else 0f
            }
        val layer = rememberGraphicsLayer()
        Box(
            Modifier.graphicsLayer {
                    val p = progress.value.coerceIn(0f, 1f)
                    alpha = p * p
                    scaleX = .24f + .92f * p - .16f * p * p
                    scaleY = scaleX
                }
                .drawWithContent {
                    val blur = UiDp.dp10.toPx() * (1f - progress.value.coerceIn(0f, 1f))
                    if (blur <= .01f) {
                        drawContent()
                    } else {
                        // Only record during the transition. Pad the clipped layer for the blur
                        // halo.
                        val pad = UiDp.dp32.roundToPx()
                        layer.clip = true
                        layer.record(
                            size =
                                IntSize(
                                    size.width.roundToInt() + pad * 2,
                                    size.height.roundToInt() + pad * 2,
                                )
                        ) {
                            translate(pad.toFloat(), pad.toFloat()) {
                                this@drawWithContent.drawContent()
                            }
                        }
                        layer.renderEffect = createAnimatedBlurComposeRenderEffect(blur)
                        translate(-pad.toFloat(), -pad.toFloat()) { drawLayer(layer) }
                    }
                }
        ) {
            content(item)
        }
    }
}

enum class BottomBarDestination(val icon: ImageVector) {
    Home(Lucide.House),
    Proxy(Lucide.ArrowDownUp),
    Config(Lucide.PackageCheck);

    val label: String
        get() =
            when (this) {
                Home -> YumeTxt.Component.BottomBar.Home
                Proxy -> YumeTxt.Component.BottomBar.Proxy
                Config -> YumeTxt.Component.BottomBar.Config
            }
}
