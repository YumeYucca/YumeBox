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
import com.github.yumeyucca.yumebox.presentation.theme.LocalOverlayBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.LocalRootOverlayBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.LocalTopBarBackdrop
import top.yukonga.miuix.kmp.basic.Scaffold
import top.yukonga.miuix.kmp.basic.ToolbarPosition
import top.yukonga.miuix.kmp.blur.layerBackdrop
import top.yukonga.miuix.kmp.blur.rememberLayerBackdrop
import top.yukonga.miuix.kmp.theme.MiuixTheme

/**
 * Route-level [Scaffold] whose top bar can progressively blur the body content scrolling under it. Creates a
 * [top.yukonga.miuix.kmp.blur.LayerBackdrop] capturing the body (opaque surface underlay first, so translucent pages
 * don't bleed through; keyed on the surface color so a theme switch re-records), provides it as [LocalTopBarBackdrop]
 * for `TopBar` and [contentOverlay], and creates a full-page capture for [pageOverlay] (anchored popups/menus composed
 * outside the Scaffold so they can sample both the top bar and body without self-sampling).
 */
@Composable
fun GlassScaffold(
    topBar: @Composable () -> Unit,
    modifier: Modifier = Modifier,
    floatingToolbar: @Composable () -> Unit = {},
    floatingToolbarPosition: ToolbarPosition = ToolbarPosition.BottomEnd,
    // Consumers of the body backdrop must be siblings of the recorded body, not its descendants.
    contentOverlay: @Composable (PaddingValues) -> Unit = {},
    // Page-root overlays (GlassPopup / GlassIconDropdownMenu) live outside the Scaffold capture so they
    // can sample the full page (topBar + body + contentOverlay) without self-sampling.
    pageOverlay: (@Composable BoxScope.() -> Unit)? = null,
    content: @Composable (PaddingValues) -> Unit,
) {
    val surfaceColor = MiuixTheme.colorScheme.surface
    val bodyBackdrop = rememberLayerBackdrop()
    val pageBackdrop = rememberLayerBackdrop()
    val sheetBackdrop = LocalRootOverlayBackdrop.current ?: bodyBackdrop

    Box(modifier = modifier.fillMaxSize()) {
        CompositionLocalProvider(
            LocalTopBarBackdrop provides bodyBackdrop,
            LocalOverlayBackdrop provides sheetBackdrop,
        ) {
            Scaffold(
                modifier =
                    Modifier.fillMaxSize().let { base ->
                        if (pageOverlay != null) base.layerBackdrop(pageBackdrop) else base
                    },
                topBar = topBar,
                floatingToolbar = floatingToolbar,
                floatingToolbarPosition = floatingToolbarPosition,
            ) { innerPadding ->
                Box(Modifier.fillMaxSize()) {
                    Box(Modifier.fillMaxSize().layerBackdrop(bodyBackdrop).background(surfaceColor)) {
                        content(innerPadding)
                    }
                    // contentOverlay is inside the root pane capture, so keep its overlay backdrop scoped to
                    // bodyBackdrop rather than LocalRootOverlayBackdrop to prevent self-sampling.
                    CompositionLocalProvider(LocalOverlayBackdrop provides bodyBackdrop) {
                        contentOverlay(innerPadding)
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
