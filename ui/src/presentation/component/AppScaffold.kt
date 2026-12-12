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
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalOverlayBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.LocalRootOverlayBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.LocalTopBarBackdrop
import top.yukonga.miuix.kmp.basic.Scaffold
import top.yukonga.miuix.kmp.basic.ToolbarPosition

/**
 * Pane and route layout. With glass chrome slots, records the opaque body for the top bar and [contentOverlay].
 * [pageOverlay] is composed outside the full-page capture so menus can sample both the bar and body without sampling
 * themselves. A shell with only [content] owns its captures and popup host.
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

    val surfaceColor = AppTheme.scheme.surface
    val bodyBackdrop = rememberAppLayerBackdrop()
    val pageBackdrop = if (pageOverlay != null) rememberAppLayerBackdrop() else null
    val sheetBackdrop = LocalRootOverlayBackdrop.current ?: bodyBackdrop

    Box(modifier = modifier.fillMaxSize()) {
        CompositionLocalProvider(
            LocalTopBarBackdrop provides bodyBackdrop,
            LocalOverlayBackdrop provides sheetBackdrop,
        ) {
            Scaffold(
                modifier =
                    Modifier.fillMaxSize().let { base ->
                        if (pageBackdrop != null) base.appLayerBackdrop(pageBackdrop) else base
                    },
                topBar = topBar ?: {},
                floatingToolbar = floatingToolbar ?: {},
                floatingToolbarPosition = ToolbarPosition.BottomEnd,
            ) { innerPadding ->
                Box(Modifier.fillMaxSize()) {
                    Box(Modifier.fillMaxSize().appLayerBackdrop(bodyBackdrop).background(surfaceColor)) {
                        content(innerPadding)
                    }
                    // contentOverlay is inside the root pane capture, so keep its overlay backdrop scoped to
                    // bodyBackdrop rather than LocalRootOverlayBackdrop to prevent self-sampling.
                    if (contentOverlay != null) {
                        CompositionLocalProvider(LocalOverlayBackdrop provides bodyBackdrop) {
                            contentOverlay(innerPadding)
                        }
                    }
                }
            }
        }
        if (pageOverlay != null) {
            CompositionLocalProvider(
                LocalTopBarBackdrop provides pageBackdrop,
                LocalOverlayBackdrop provides pageBackdrop,
            ) {
                pageOverlay()
            }
        }
    }
}
