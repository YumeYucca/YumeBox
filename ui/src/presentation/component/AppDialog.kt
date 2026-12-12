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

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import top.yukonga.miuix.kmp.glass.GlassDialog
import top.yukonga.miuix.kmp.overlay.OverlayDialog
import top.yukonga.miuix.kmp.window.WindowDialog

sealed interface AppDialogHost {
    /** The default solid dialog in the scaffold's overlay host. */
    data object Overlay : AppDialogHost

    /** A scaffold overlay with frosted material, or an opaque fallback if [backdrop] is null. */
    data class Glass(val backdrop: AppLayerBackdrop?) : AppDialogHost

    /** A separate dialog window, independent of the scaffold's overlay host. */
    data object Window : AppDialogHost
}

@Composable
fun AppDialog(
    show: Boolean,
    title: String = "",
    onDismissRequest: () -> Unit,
    modifier: Modifier = Modifier,
    summary: String? = null,
    onDismissFinished: (() -> Unit)? = null,
    host: AppDialogHost = AppDialogHost.Overlay,
    content: @Composable () -> Unit,
) {
    when (host) {
        AppDialogHost.Overlay ->
            OverlayDialog(
                show = show,
                modifier = modifier,
                title = title,
                summary = summary,
                onDismissRequest = onDismissRequest,
                onDismissFinished = onDismissFinished,
                content = content,
            )
        is AppDialogHost.Glass ->
            GlassDialog(
                show = show,
                modifier = modifier,
                title = title,
                summary = summary,
                backdrop = host.backdrop?.delegate,
                onDismissRequest = onDismissRequest,
                onDismissFinished = onDismissFinished,
                content = content,
            )
        AppDialogHost.Window ->
            WindowDialog(
                show = show,
                modifier = modifier,
                title = title,
                summary = summary,
                onDismissRequest = onDismissRequest,
                onDismissFinished = onDismissFinished,
                content = content,
            )
    }
}
