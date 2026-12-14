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

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import io.github.neoruaa.glasmio.glass.LocalBlurBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.LayerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.layerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.trackBackdropPosition
import top.yukonga.miuix.kmp.basic.Scaffold
import top.yukonga.miuix.kmp.basic.ToolbarPosition

internal val LocalPageBackdrop = staticCompositionLocalOf<LayerBackdrop?> { null }

/** Sheets can be siblings of the scaffold. Give them the same source as the page body, not the shell. */
@Composable
fun AppPageBackdrop(content: @Composable () -> Unit) {
    val backdrop = rememberLayerBackdrop()
    CompositionLocalProvider(
        LocalPageBackdrop provides backdrop,
        LocalBlurBackdrop provides backdrop,
        content = content,
    )
}

/** Record the body once, before headers and overlays, including on custom pages without a top bar. */
@Composable
fun Modifier.recordAppPageBody(): Modifier {
    val source = LocalPageBackdrop.current ?: return this
    return layerBackdrop(source, reuseContent = true).trackBackdropPosition(source)
}

@Composable
fun AppPageBody(content: @Composable () -> Unit) {
    Box(Modifier.fillMaxSize().recordAppPageBody().background(AppTheme.scheme.surface)) {
        CompositionLocalProvider(LocalPageBackdrop provides null, content = content)
    }
}

/**
 * Pane and route layout. Records the opaque body once into the route's page layer, so the top bar band, Glasmio sheets,
 * dialogs and [pageOverlay] all sample that recording through [LocalBlurBackdrop]. [contentOverlay] and [pageOverlay]
 * are composed outside the body capture so they can cover it without sampling themselves. A shell with only [content]
 * owns its captures and popup host.
 *
 * A page hosted by [AppPageBackdrop] (every pager page) reuses that recording. A route pushed at the root stack has no
 * host, so the scaffold installs its own page layer for its band and sheets instead of leaving them empty.
 */
@Composable
fun AppScaffold(
    modifier: Modifier = Modifier,
    topBar: (@Composable () -> Unit)? = null,
    floatingToolbar: (@Composable () -> Unit)? = null,
    // Consumers of the body backdrop must be siblings of the recorded body, not its descendants.
    contentOverlay: (@Composable (PaddingValues) -> Unit)? = null,
    // Page-root overlays (GlassPopup / GlassIconDropdownMenu) live outside the Scaffold capture so they
    // can sample the full page (topBar + body + contentOverlay) without self-sampling.
    pageOverlay: (@Composable BoxScope.() -> Unit)? = null,
    content: @Composable (PaddingValues) -> Unit,
) {
    if (topBar == null && floatingToolbar == null && contentOverlay == null && pageOverlay == null) {
        Scaffold(modifier = modifier, content = content)
        return
    }

    if (LocalPageBackdrop.current != null) {
        GlassScaffold(
            modifier = modifier,
            topBar = topBar,
            floatingToolbar = floatingToolbar,
            contentOverlay = contentOverlay,
            pageOverlay = pageOverlay,
            content = content,
        )
        return
    }
    val pageBackdrop = rememberLayerBackdrop()
    CompositionLocalProvider(LocalPageBackdrop provides pageBackdrop, LocalBlurBackdrop provides pageBackdrop) {
        GlassScaffold(
            modifier = modifier,
            topBar = topBar,
            floatingToolbar = floatingToolbar,
            contentOverlay = contentOverlay,
            pageOverlay = pageOverlay,
            content = content,
        )
    }
}

@Composable
private fun GlassScaffold(
    modifier: Modifier,
    topBar: (@Composable () -> Unit)?,
    floatingToolbar: (@Composable () -> Unit)?,
    contentOverlay: (@Composable (PaddingValues) -> Unit)?,
    pageOverlay: (@Composable BoxScope.() -> Unit)?,
    content: @Composable (PaddingValues) -> Unit,
) {
    Box(modifier = modifier.fillMaxSize()) {
        Scaffold(
            modifier = Modifier.fillMaxSize(),
            topBar = topBar ?: {},
            floatingToolbar = floatingToolbar ?: {},
            floatingToolbarPosition = ToolbarPosition.BottomEnd,
        ) { innerPadding ->
            Box(Modifier.fillMaxSize()) {
                AppPageBody { content(innerPadding) }
                contentOverlay?.invoke(innerPadding)
            }
        }
        pageOverlay?.invoke(this)
    }
}
