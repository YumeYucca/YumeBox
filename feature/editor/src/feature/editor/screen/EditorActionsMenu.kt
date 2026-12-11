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
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.lucide.Redo2
import io.github.yumeyucca.lucide.lucide.RemoveFormatting
import io.github.yumeyucca.lucide.lucide.Undo2
import top.yukonga.miuix.kmp.basic.DropdownEntry
import top.yukonga.miuix.kmp.basic.DropdownItem
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.glass.GlassIconDropdownMenu
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.theme.MiuixTheme

private val EditorFontSizes = listOf(12f, 14f, 16f, 18f, 20f, 24f)

/**
 * Undo/redo, formatting and the font sizes, as a glass menu.
 *
 * Composed by the page root: the bar clips its own contents and the panel layers are page-sized. Undo, redo and format
 * keep the icons they had before, drawn by GlassPopupItem at its own 24.dp. The font sizes are a page the menu opens
 * over itself, and those rows stay plain text.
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
                                icon = { MenuIcon(Lucide.Redo2, it) },
                                enabled = canRedo,
                                onClick = {
                                    onRedo()
                                    onDismiss()
                                },
                            ),
                            DropdownItem(
                                text = YumeTxt.Editor.Action.Undo,
                                icon = { MenuIcon(Lucide.Undo2, it) },
                                enabled = canUndo,
                                onClick = {
                                    onUndo()
                                    onDismiss()
                                },
                            ),
                            DropdownItem(
                                text = YumeTxt.Editor.Action.Format,
                                icon = { MenuIcon(Lucide.RemoveFormatting, it) },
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

@Composable
private fun MenuIcon(imageVector: ImageVector, modifier: Modifier) {
    Icon(
        imageVector = imageVector,
        contentDescription = null,
        modifier = modifier.size(UiDp.dp18),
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
