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

import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.markdown.MarkdownContent
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.core.IosTypography
import io.github.neoruaa.glasmio.core.LocalGlassColors

/**
 * Update/changelog dialog with a GitHub-flavored Markdown body and an optional download state.
 *
 * The caller supplies the title and action labels so the update flow can keep its own wording; the body grows with its
 * content up to a fixed cap and scrolls internally for long changelogs. While [busy] is true the body stays mounted and
 * a refresh indicator with [busyText] is overlaid on it, so finishing a download never shrinks the dialog before it
 * closes; the actions stay visible but the confirm is disabled for the duration.
 */
@Composable
fun AppMarkdownDialog(
    show: Boolean,
    title: String,
    markdown: String,
    onDismissRequest: () -> Unit,
    onConfirm: () -> Unit,
    modifier: Modifier = Modifier,
    confirmText: String = YumeTxt.Component.Button.Confirm,
    dismissText: String = YumeTxt.Component.Button.Cancel,
    busy: Boolean = false,
    busyText: String? = null,
) {
    AppDialog(
        show = show,
        title = title,
        modifier = modifier,
        onDismissRequest = onDismissRequest,
        buttons =
            glasmioDialogButtons(
                onCancel = onDismissRequest,
                onConfirm = onConfirm,
                cancelText = dismissText,
                confirmText = confirmText,
                confirmEnabled = !busy,
            ),
    ) {
        AppDialogColumn(modifier = Modifier.animateContentSize()) {
            var bodyHeightPx by remember(markdown) { mutableIntStateOf(0) }
            val maxBodyHeight = UiDp.dp320
            val bodyHeight =
                with(LocalDensity.current) {
                    if (bodyHeightPx > 0) {
                        bodyHeightPx.toDp().coerceAtMost(maxBodyHeight)
                    } else {
                        UiDp.dp56
                    }
                }
            Box(modifier = Modifier.fillMaxWidth().height(bodyHeight)) {
                MarkdownContent(
                    content = markdown,
                    modifier = Modifier.fillMaxWidth(),
                    onContentHeight = { bodyHeightPx = it },
                )
                if (busy) {
                    val glasmio = LocalGlasmioDialogButtons.current
                    Box(
                        modifier =
                            Modifier.matchParentSize()
                                .background(
                                    if (glasmio) {
                                        LocalGlassColors.current.groupedBackground
                                    } else {
                                        AppTheme.scheme.background
                                    }
                                )
                                // The overlay covers a WebView; consume pointers so links stay inert while busy.
                                .pointerInput(Unit) {
                                    awaitPointerEventScope {
                                        while (true) awaitPointerEvent()
                                    }
                                },
                        contentAlignment = Alignment.Center,
                    ) {
                        Column(
                            horizontalAlignment = Alignment.CenterHorizontally,
                            verticalArrangement = Arrangement.spacedBy(UiDp.dp16),
                        ) {
                            AppProgress()
                            busyText?.let { text ->
                                AppText(
                                    text = text,
                                    style = if (glasmio) IosTypography.subheadline else AppTheme.type.subtitle,
                                    color =
                                        if (glasmio) {
                                            LocalGlassColors.current.secondaryContent
                                        } else {
                                            AppTheme.scheme.secondaryContent
                                        },
                                )
                            }
                        }
                    }
                }
            }
            DialogButtonRow(
                onCancel = onDismissRequest,
                onConfirm = onConfirm,
                cancelText = dismissText,
                confirmText = confirmText,
                confirmEnabled = !busy,
            )
        }
    }
}
