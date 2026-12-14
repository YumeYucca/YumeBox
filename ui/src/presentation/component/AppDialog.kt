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

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import io.github.neoruaa.glasmio.glass.LocalBlurBackdrop
import io.github.neoruaa.glasmio.glass.render.Backdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberCanvasBackdrop
import io.github.neoruaa.glasmio.ui.GlasmioAlertButtonSpec
import io.github.neoruaa.glasmio.ui.GlasmioAlertDialog
import top.yukonga.miuix.kmp.window.WindowDialog

sealed interface AppDialogHost {
    /** The default solid dialog in the scaffold's overlay host. */
    data object Overlay : AppDialogHost

    /** A frosted alert sampling [backdrop], or an opaque fallback if [backdrop] is null. */
    data class Glass(val backdrop: Backdrop?) : AppDialogHost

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
    // Glasmio lays alert actions out in its own bottom strip; Miuix keeps them in [content].
    buttons: List<GlasmioAlertButtonSpec> = emptyList(),
    content: @Composable () -> Unit,
) {
    // The separate window stays available for callers that need their own dimmer; everything else uses the
    // Glasmio alert, whose action strip is fed by [buttons].
    if (host == AppDialogHost.Window) {
        WindowDialog(
            show = show,
            modifier = modifier,
            title = title,
            summary = summary,
            onDismissRequest = onDismissRequest,
            onDismissFinished = onDismissFinished,
            content = content,
        )
        return
    }
    // [AppDialogHost.Glass] feeds a frosted alert its own capture; a null backdrop keeps the documented
    // opaque fallback. Everything else samples the page recording the scaffold's body shares through
    // [LocalBlurBackdrop], so an alert and its page sheet see the same capture.
    val glassBackdrop: Backdrop =
        if (host is AppDialogHost.Glass) {
            host.backdrop ?: rememberCanvasBackdrop(AppTheme.scheme.surface)
        } else {
            LocalBlurBackdrop.current
        }
    GlasmioPresentation(show, onDismissFinished) { trackContent ->
        GlasmioAlertDialog(
            visible = show,
            modifier = modifier,
            title = title,
            message = summary,
            backdrop = glassBackdrop,
            buttons = buttons,
            onDismissRequest = onDismissRequest,
        ) {
            trackContent()
            CompositionLocalProvider(LocalGlasmioDialogButtons provides true) {
                // The safe area can shrink below the height of a form when the keyboard opens.
                Column(Modifier.verticalScroll(rememberScrollState())) { content() }
            }
        }
    }
}

/**
 * Both Glasmio presenters retain their content until the exit animation finishes. Wait for its disposal and the
 * caller's visibility change, in either order: a drag can remove the sheet before it calls onDismissRequest.
 */
@Composable
internal fun GlasmioPresentation(
    show: Boolean,
    onDismissFinished: (() -> Unit)?,
    presentation: @Composable (trackContent: @Composable () -> Unit) -> Unit,
) {
    var mounted by remember { mutableStateOf(false) }
    var presented by remember { mutableStateOf(false) }
    if (!show && !mounted) {
        if (presented) {
            SideEffect {
                presented = false
                onDismissFinished?.invoke()
            }
        }
        return
    }
    if (!presented) SideEffect { presented = true }
    presentation {
        DisposableEffect(Unit) {
            mounted = true
            onDispose { mounted = false }
        }
    }
}
