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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import io.github.neoruaa.glasmio.core.LocalGlassDimensions
import io.github.neoruaa.glasmio.glass.GlasmioToolbarActionGroup
import io.github.neoruaa.glasmio.glass.GlasmioToolbarActionHost
import io.github.neoruaa.glasmio.glass.GlasmioToolbarActionStyle
import io.github.neoruaa.glasmio.glass.GlassSurfaceStyle
import io.github.neoruaa.glasmio.glass.LocalGlasmioTopBarAnchorSide
import io.github.neoruaa.glasmio.glass.LocalGlassSurfaceBrightness
import io.github.neoruaa.glasmio.glass.LocalGlassSurfaceStyle
import io.github.neoruaa.glasmio.glass.render.backdrops.LayerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberCanvasBackdrop
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import kotlin.math.roundToInt
import top.yukonga.miuix.kmp.basic.ScrollBehavior
import top.yukonga.miuix.kmp.blur.Backdrop
import top.yukonga.miuix.kmp.glass.GlassTopAppBar
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.theme.LocalContentColor

/**
 * Every route samples the page layer recorded by [AppScaffold] / [recordAppPageBody]: the band through a Miuix adapter,
 * the action capsules through Glasmio. [GlassTopAppBar] supplies its own fading surface when the recording or shader is
 * unavailable. Glass actions inherit the bar's material.
 */
@Composable
fun TopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    modifier: Modifier = Modifier,
    navigationIcon: @Composable () -> Unit = {},
    actions: @Composable RowScope.() -> Unit = {},
    // Replaces the default merged action group when a screen owns its own animated group.
    actionsContent: (@Composable () -> Unit)? = null,
    expandable: Boolean = true,
    isContentScrolled: Boolean = scrollBehavior.isContentScrolled,
    titleAlpha: () -> Float = { 1f },
    bottomContent: @Composable () -> Unit = {},
) {
    val resolvedTitleAlpha = titleAlpha
    val pageBackdrop = LocalPageBackdrop.current
    val bandBackdrop = rememberMiuixBackdrop(pageBackdrop)
    Column(modifier.fillMaxWidth()) {
        AppGlassContent(pageBackdrop ?: rememberCanvasBackdrop(AppTheme.scheme.surface)) {
            PageTopBar(
                title = title,
                backgroundColor = AppTheme.scheme.surface,
                backdrop = bandBackdrop,
                behavior = if (expandable) scrollBehavior.delegate else null,
                scrolled = isContentScrolled,
                titleAlpha = resolvedTitleAlpha,
                navigation = navigationIcon,
                actions = actions,
                actionsContent = actionsContent,
            )
        }
        bottomContent()
    }
}

/** The editor owns the only recording; its header never participates in page collapse. */
@Composable
fun EditorTopBar(
    title: String,
    backgroundColor: Color,
    backdrop: LayerBackdrop,
    navigation: @Composable () -> Unit,
    actions: @Composable RowScope.() -> Unit,
    modifier: Modifier = Modifier,
) {
    val bandBackdrop = rememberMiuixBackdrop(backdrop)
    CompositionLocalProvider(io.github.neoruaa.glasmio.glass.LocalGlassBackdrop provides backdrop) {
        PageTopBar(
            title = title,
            backgroundColor = backgroundColor,
            backdrop = bandBackdrop,
            behavior = null,
            scrolled = true,
            modifier = modifier,
            navigation = navigation,
            actions = actions,
        )
    }
}

@Composable
private fun PageTopBar(
    title: String,
    backgroundColor: Color,
    backdrop: Backdrop?,
    behavior: ScrollBehavior?,
    scrolled: Boolean,
    modifier: Modifier = Modifier,
    contentModifier: Modifier = Modifier,
    titleAlpha: () -> Float = { 1f },
    navigation: @Composable () -> Unit,
    actions: @Composable RowScope.() -> Unit,
    actionsContent: (@Composable () -> Unit)? = null,
) {
    Box(modifier.fillMaxWidth()) {
        // Only the foreground controls collapse and consumes the top inset. The band follows its measured size.
        GlassTopAppBar(
            title = "",
            expandable = false,
            isContentScrolled = scrolled,
            progressiveBlur = backdrop != null,
            backdrop = backdrop,
            modifier = Modifier.matchParentSize().clearAndSetSemantics {},
            contentModifier = Modifier.fillMaxSize(),
            bandBrush = GlassTopAppBarDefaults.bandBrush(backgroundColor),
            defaultWindowInsetsPadding = false,
        )
        MiuixTopAppBarLayout(
            title = title,
            behavior = behavior,
            modifier = contentModifier,
            titleAlpha = titleAlpha,
            navigation = {
                AppBarActionGroup(Modifier.padding(start = 4.dp).offset(y = 1.dp)) {
                    CompositionLocalProvider(LocalGlasmioTopBarAnchorSide provides Alignment.Start) {
                        navigation()
                    }
                }
            },
            actions = {
                val slot = Modifier.padding(end = 4.dp).offset(y = 1.dp)
                if (actionsContent != null) {
                    CompositionLocalProvider(LocalGlasmioTopBarAnchorSide provides Alignment.End) {
                        Box(slot) { actionsContent() }
                    }
                } else {
                    AppBarActionGroup(slot) {
                        CompositionLocalProvider(LocalGlasmioTopBarAnchorSide provides Alignment.End) { actions() }
                    }
                }
            },
        )
    }
}

internal val LocalBarActions = staticCompositionLocalOf { false }

/** One action in an [AnimatedAppBarActionGroup]; hidden slots stay composed so both transitions animate. */
class AppBarAction(
    val key: Any,
    val visible: Boolean,
    val content: @Composable (visible: Boolean) -> Unit,
)

/**
 * A merged glass action group whose capsule width springs when the action count changes, like Glasmio's navigation
 * header: icons keep their laid-out size and are revealed by the moving edge, instead of scaling their buttons.
 *
 * Every action is always measured at its natural size. Only the group's own width follows the visible count, so the
 * shared surface grows from its anchored edge while neighbours stay in place. Hidden actions are placed outside the
 * clipped row, which also removes them from hit testing.
 */
@Composable
fun AnimatedAppBarActionGroup(
    actions: List<AppBarAction>,
    modifier: Modifier = Modifier,
) {
    val density = LocalDensity.current
    val iconSize = LocalGlassDimensions.current.iconButtonSize
    val gap = 8.dp
    val visibleCount = actions.count { it.visible }
    val targetWidth =
        remember(visibleCount, iconSize, density) {
            with(density) { (iconSize * visibleCount + gap * (visibleCount - 1).coerceAtLeast(0)).toPx() }
        }
    val width = remember { Animatable(targetWidth) }
    LaunchedEffect(targetWidth) {
        if (width.value != targetWidth) width.animateTo(targetWidth, AnimationSpecs.TopBar.ActionSpring)
    }
    val heightPx = with(density) { iconSize.toPx() }
    val gapPx = with(density) { gap.roundToPx() }
    CompositionLocalProvider(
        LocalBarActions provides true,
        LocalGlassSurfaceBrightness provides 1f,
        LocalGlassSurfaceStyle provides GlassSurfaceStyle.Navigation,
        LocalContentColor provides AppTheme.scheme.content,
    ) {
        GlasmioToolbarActionHost(
            modifier = modifier,
            style = GlasmioToolbarActionStyle.Merged,
            presentationBounds = { Rect(0f, 0f, width.value, heightPx) },
        ) {
            Layout(
                modifier = Modifier.clipToBounds(),
                content = {
                    actions.forEach { action ->
                        key(action.key) {
                            val presence by
                                animateFloatAsState(
                                    targetValue = if (action.visible) 1f else 0f,
                                    animationSpec = AnimationSpecs.TopBar.ActionSpring,
                                    label = "app_bar_action",
                                )
                            Box(
                                Modifier.graphicsLayer {
                                    val progress = presence.coerceIn(0f, 1f)
                                    alpha = progress
                                    scaleX = .2f + .8f * progress
                                    scaleY = .2f + .8f * progress
                                }
                            ) {
                                action.content(action.visible)
                            }
                        }
                    }
                },
            ) { measurables, constraints ->
                val placeables = measurables.map { it.measure(Constraints()) }
                val rowHeight = placeables.maxOfOrNull { it.height } ?: 0
                val widthPx = width.value.roundToInt().coerceIn(0, constraints.maxWidth)
                val contentWidth = placeables.sumOf { it.width } + gapPx * (placeables.size - 1).coerceAtLeast(0)
                layout(widthPx, rowHeight.coerceIn(constraints.minHeight, constraints.maxHeight)) {
                    var x = widthPx - contentWidth
                    placeables.forEach { placeable ->
                        placeable.placeRelative(x, 0)
                        x += placeable.width + gapPx
                    }
                }
            }
        }
    }
}

@Composable
fun AppBarActionGroup(modifier: Modifier = Modifier, content: @Composable RowScope.() -> Unit) {
    CompositionLocalProvider(
        LocalBarActions provides true,
        LocalGlassSurfaceBrightness provides 1f,
        LocalGlassSurfaceStyle provides GlassSurfaceStyle.Navigation,
        LocalContentColor provides AppTheme.scheme.content,
    ) {
        GlasmioToolbarActionGroup(modifier = modifier, style = GlasmioToolbarActionStyle.Merged, content = content)
    }
}

@Composable
fun AppBarIconButton(
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    content: @Composable () -> Unit,
) {
    GlasmioIconButton(onClick = onClick, modifier = modifier, enabled = enabled) { content() }
}

/**
 * Padding the collapsed top bar leaves above the content: the full space-12 gap while expanded, zero once collapsed.
 * The collapse fraction is read inside a derived state, so scrolling only invalidates whatever consumes the padding
 * instead of recomposing the page.
 */
@Composable
fun rememberCollapsedTopPadding(scrollBehavior: AppScrollBehavior): State<Dp> =
    remember(scrollBehavior) {
        derivedStateOf { AppTheme.spacing.space12 * (1f - scrollBehavior.collapsedFraction) }
    }
