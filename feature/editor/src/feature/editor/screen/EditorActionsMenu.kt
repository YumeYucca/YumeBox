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
 * Copyright (c) YumeYucca 2025 - Present
 */

package com.github.yumeyucca.yumebox.feature.editor.screen

import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ListChevronsUpDown
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import top.yukonga.miuix.kmp.basic.DropdownEntry
import top.yukonga.miuix.kmp.basic.DropdownItem
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.glass.GlassIconDropdownMenu
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.theme.MiuixTheme

private val EditorFontSizes = listOf(12f, 14f, 16f, 18f, 20f, 24f)

/**
 * Undo/redo, formatting and the font sizes, as Miuix's own glass dropdown.
 *
 * Composed by the page root: the bar clips its own contents and the panel layers are page-sized. The font sizes are a
 * `children` page the menu opens over itself, so every row stays a plain text row.
 */
@Composable
internal fun BoxScope.EditorActionsMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    anchor: GlassPopupAnchor,
    canUndo: Boolean,
    canRedo: Boolean,
    fontSizeSp: Float,
    onUndo: () -> Unit,
    onRedo: () -> Unit,
    onFormat: () -> Unit,
    onFontSizeSelected: (Float) -> Unit,
    anchorContent: @Composable () -> Unit = { EditorMenuGlyph(Yume.ListChevronsUpDown) },
) {
    val entries =
        remember(canUndo, canRedo, fontSizeSp, onUndo, onRedo, onFormat, onFontSizeSelected, onDismiss) {
            listOf(
                DropdownEntry(
                    items =
                        listOf(
                            DropdownItem(
                                text = YumeTxt.Editor.Action.Redo,
                                enabled = canRedo,
                                onClick = {
                                    onRedo()
                                    onDismiss()
                                },
                            ),
                            DropdownItem(
                                text = YumeTxt.Editor.Action.Undo,
                                enabled = canUndo,
                                onClick = {
                                    onUndo()
                                    onDismiss()
                                },
                            ),
                            DropdownItem(
                                text = YumeTxt.Editor.Action.Format,
                                onClick = {
                                    onFormat()
                                    onDismiss()
                                },
                            ),
                        )
                ),
                DropdownEntry(
                    items =
                        listOf(
                            DropdownItem(
                                text = YumeTxt.Editor.Action.FontSize,
                                children =
                                    EditorFontSizes.map { size ->
                                        DropdownItem(
                                            text = "${size.toInt()} sp",
                                            selected = size == fontSizeSp,
                                            onClick = {
                                                onFontSizeSelected(size)
                                                onDismiss()
                                            },
                                        )
                                    },
                            )
                        )
                ),
            )
        }
    GlassIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = anchor,
        anchorContent = anchorContent,
        entries = entries,
        backdrop = glassSurfaceBackdrop(),
    )
}

/** The glyph a panel morphs out of: the bar's button and its menu start from the same icon. */
@Composable
private fun EditorMenuGlyph(imageVector: ImageVector) {
    Icon(
        imageVector = imageVector,
        contentDescription = null,
        modifier = Modifier.size(UiDp.dp22),
        tint = MiuixTheme.colorScheme.onSurface,
    )
}
