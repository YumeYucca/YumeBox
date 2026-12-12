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

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.GraphicsLayerScope
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.navigation.LocalPageBack
import com.github.yumeyucca.yumebox.presentation.search.SearchActionButton
import com.github.yumeyucca.yumebox.presentation.search.SearchPager
import com.github.yumeyucca.yumebox.presentation.search.SearchPagerState
import com.github.yumeyucca.yumebox.presentation.search.rememberSearchBarAlpha
import com.github.yumeyucca.yumebox.presentation.search.rememberSearchTitleAlpha
import com.github.yumeyucca.yumebox.presentation.search.searchBarTransition
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalTopBarBackdrop
import io.github.neoruaa.glasmio.glass.GlasmioToolbarActionGroup
import io.github.neoruaa.glasmio.glass.GlasmioToolbarActionStyle
import io.github.neoruaa.glasmio.glass.GlassSurfaceStyle
import io.github.neoruaa.glasmio.glass.LocalGlassSurfaceBrightness
import io.github.neoruaa.glasmio.glass.LocalGlassSurfaceStyle
import io.github.neoruaa.glasmio.glass.render.Backdrop as GlassBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.LayerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberCanvasBackdrop
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.yumeyucca.lucide.ChevronLeft
import io.github.yumeyucca.lucide.Lucide
import top.yukonga.miuix.kmp.basic.ScrollBehavior
import top.yukonga.miuix.kmp.blur.Backdrop
import top.yukonga.miuix.kmp.glass.GlassTopAppBar
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.theme.LocalContentColor

/**
 * Every route uses the same progressive blur over the body captured by [AppScaffold]. [GlassTopAppBar] supplies its own
 * fading surface when the backdrop or shader is unavailable. Glass actions inherit the bar's material.
 */
@Composable
fun TopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    modifier: Modifier = Modifier,
    navigationIcon: @Composable () -> Unit = {},
    actions: @Composable RowScope.() -> Unit = {},
    search: SearchPagerState? = null,
    expandable: Boolean = true,
    isContentScrolled: Boolean = scrollBehavior.isContentScrolled,
    titleAlpha: () -> Float = { 1f },
    onBack: (() -> Unit)? = LocalPageBack.current,
    bottomContent: @Composable () -> Unit = {},
) {
    val searchExpanded = search?.wantsOverlay == true
    val resolvedTitleAlpha =
        if (search == null) {
            titleAlpha
        } else {
            val state = scrollBehavior.delegate.state
            val collapsed by remember(state) { derivedStateOf { state.heightOffset == state.heightOffsetLimit } }
            rememberSearchTitleAlpha(searchExpanded, collapsed)
        }
    val source = LocalTopBarBackdrop.current?.delegate
    val actionsBackdrop = remember(source) { source?.let(::BarActionBackdrop) }
    val transition =
        if (search != null) {
            val alpha = rememberSearchBarAlpha(searchExpanded)
            Modifier.searchBarTransition(searchExpanded, barAlpha = { alpha.value })
        } else Modifier
    Column(modifier.fillMaxWidth()) {
        AppGlassContent(actionsBackdrop ?: rememberCanvasBackdrop(AppTheme.scheme.surface)) {
            PageTopBar(
                title = title,
                backgroundColor = AppTheme.scheme.surface,
                backdrop = source,
                behavior = if (expandable) scrollBehavior.delegate else null,
                scrolled = isContentScrolled,
                contentModifier = transition,
                titleAlpha = resolvedTitleAlpha,
                navigation = {
                    if (onBack != null) {
                        AppBarIconButton(onClick = onBack) {
                            AppIcon(Lucide.ChevronLeft, contentDescription = YumeTxt.Component.Navigation.Back)
                        }
                    }
                    navigationIcon()
                },
                actions = {
                    search?.SearchActionButton()
                    actions()
                },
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
    val band = remember(backdrop) { EditorBarBackdrop(backdrop) }
    CompositionLocalProvider(io.github.neoruaa.glasmio.glass.LocalGlassBackdrop provides backdrop) {
        PageTopBar(
            title = title,
            backgroundColor = backgroundColor,
            backdrop = band,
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
            navigation = { AppBarActionGroup(Modifier.padding(start = 4.dp).offset(y = 1.dp)) { navigation() } },
            actions = { AppBarActionGroup(Modifier.padding(end = 4.dp).offset(y = 1.dp), actions) },
        )
    }
}

internal val LocalBarActions = staticCompositionLocalOf { false }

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

/** Adapt the existing page capture for the action capsules instead of recording the page a second time. */
private class BarActionBackdrop(private val source: Backdrop) : GlassBackdrop {
    override val isCoordinatesDependent = true

    override fun DrawScope.drawBackdrop(
        density: Density,
        coordinates: LayoutCoordinates?,
        layerBlock: (GraphicsLayerScope.() -> Unit)?,
    ) {
        with(source) { drawBackdrop(density, coordinates, layerBlock, 1f) }
    }
}

private class EditorBarBackdrop(private val source: LayerBackdrop) : Backdrop {
    override val isCoordinatesDependent = true

    override fun DrawScope.drawBackdrop(
        density: Density,
        coordinates: LayoutCoordinates?,
        layerBlock: (GraphicsLayerScope.() -> Unit)?,
        downscaleFactor: Float,
    ) {
        scale(1f / downscaleFactor, pivot = Offset.Zero) {
            with(source) { drawBackdrop(density, coordinates, layerBlock) }
        }
    }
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
