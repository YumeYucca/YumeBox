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

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.DpSize
import top.yukonga.miuix.kmp.blur.LayerBackdrop
import top.yukonga.miuix.kmp.glass.GlassBottomSheet
import top.yukonga.miuix.kmp.glass.GlassDialog
import top.yukonga.miuix.kmp.glass.GlassDialogButton
import top.yukonga.miuix.kmp.glass.GlassDialogButtonRole
import top.yukonga.miuix.kmp.glass.GlassFloatingToolbar
import top.yukonga.miuix.kmp.window.WindowDialog

typealias AppGlassDialogButtonRole = GlassDialogButtonRole

/** Glass dialog for confirmations that should frost the page behind them. */
@Composable
fun AppGlassDialog(
    show: Boolean,
    title: String,
    onDismissRequest: () -> Unit,
    modifier: Modifier = Modifier,
    summary: String? = null,
    backdrop: LayerBackdrop? = null,
    onDismissFinished: (() -> Unit)? = null,
    content: @Composable () -> Unit,
) {
    GlassDialog(
        show = show,
        title = title,
        onDismissRequest = onDismissRequest,
        modifier = modifier,
        summary = summary,
        backdrop = backdrop,
        onDismissFinished = onDismissFinished,
        content = content,
    )
}

@Composable
fun AppGlassDialogButton(
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    role: AppGlassDialogButtonRole = AppGlassDialogButtonRole.Normal,
    content: @Composable () -> Unit,
) {
    GlassDialogButton(onClick = onClick, modifier = modifier, role = role, content = { content() })
}

/**
 * Raw glass sheet for bodies that own their scrolling (a lazy list with a pinned header). Pages that just stack content
 * use [AppActionBottomSheet] instead.
 */
@Composable
fun AppGlassBottomSheet(
    show: Boolean,
    onDismissRequest: () -> Unit,
    title: String,
    modifier: Modifier = Modifier,
    backdrop: LayerBackdrop? = null,
    progressiveBlur: Boolean = true,
    scrollOffset: (() -> Float)? = null,
    insideMargin: DpSize = DpSize.Unspecified,
    startAction: (@Composable () -> Unit)? = null,
    endAction: (@Composable () -> Unit)? = null,
    onDismissFinished: (() -> Unit)? = null,
    enableWindowDim: Boolean = true,
    enableNestedScroll: Boolean = true,
    content: @Composable (PaddingValues) -> Unit,
) {
    GlassBottomSheet(
        show = show,
        onDismissRequest = onDismissRequest,
        title = title,
        modifier = modifier,
        backdrop = backdrop,
        progressiveBlur = progressiveBlur,
        scrollOffset = scrollOffset,
        insideMargin = insideMargin,
        startAction = startAction,
        endAction = endAction,
        onDismissFinished = onDismissFinished,
        enableWindowDim = enableWindowDim,
        enableNestedScroll = enableNestedScroll,
        content = content,
    )
}

/** Window-level dialog for content that must outlive the page composition (e.g. the home guide). */
@Composable
fun AppWindowDialog(
    show: Boolean,
    title: String,
    onDismissRequest: () -> Unit,
    modifier: Modifier = Modifier,
    summary: String? = null,
    onDismissFinished: (() -> Unit)? = null,
    content: @Composable () -> Unit,
) {
    WindowDialog(
        show = show,
        title = title,
        onDismissRequest = onDismissRequest,
        modifier = modifier,
        summary = summary,
        onDismissFinished = onDismissFinished,
        content = content,
    )
}

/** Floating glass toolbar anchored inside a [Box]; the editor pages put their save/format actions here. */
@Composable
fun AppGlassFloatingToolbar(
    backdrop: LayerBackdrop?,
    modifier: Modifier = Modifier,
    content: @Composable () -> Unit,
) {
    GlassFloatingToolbar(modifier = modifier, backdrop = backdrop, content = content)
}
