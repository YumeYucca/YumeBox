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

package com.github.yumeyucca.yumebox.feature.editor.engine

import androidx.compose.foundation.text.selection.LocalTextSelectionColors
import androidx.compose.foundation.text.selection.TextSelectionColors
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.remember
import com.github.yumeyucca.yumebox.feature.editor.text.GlasmioTextSelectionHost
import com.github.yumeyucca.yumebox.feature.editor.text.GlasmioTextSelectionLabels
import io.github.neoruaa.glasmio.core.GlasmioTheme

/** 窗口只安装一个 Glasmio 编辑宿主，同时接管旧、新两种文本菜单入口。 */
@Composable
fun TextSelectionHost(content: @Composable () -> Unit) {
    val strings = editorMenu()
    val accent = GlasmioTheme.colors.accent
    val selectionColors =
        remember(accent) {
            TextSelectionColors(
                handleColor = accent,
                backgroundColor = accent.copy(alpha = 0.28f),
            )
        }
    val selectionLabels =
        remember(strings) {
            GlasmioTextSelectionLabels(
                cut = strings.Cut,
                copy = strings.Copy,
                paste = strings.Paste,
                selectAll = strings.SelectAll,
                autofill = strings.Autofill,
                more = strings.More,
                expanded = strings.Expanded,
                collapsed = strings.Collapsed,
            )
        }
    CompositionLocalProvider(LocalTextSelectionColors provides selectionColors) {
        GlasmioTextSelectionHost(
            labels = selectionLabels,
            content = content,
        )
    }
}
