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

import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

/** What one symbol key does: most keys insert text, the indent key commits the current tab stop. */
internal sealed interface EditorSymbolAction {
    data class Insert(val text: String) : EditorSymbolAction

    data object Indent : EditorSymbolAction
}

private data class EditorSymbol(
    val display: String,
    val action: EditorSymbolAction,
)

// Mirrors the symbol input row from the sora-editor demo.
private val EditorSymbols =
    listOf(
        EditorSymbol(display = "->", action = EditorSymbolAction.Indent),
        EditorSymbol(display = "{", action = EditorSymbolAction.Insert("{}")),
        EditorSymbol(display = "}", action = EditorSymbolAction.Insert("}")),
        EditorSymbol(display = "(", action = EditorSymbolAction.Insert("(")),
        EditorSymbol(display = ")", action = EditorSymbolAction.Insert(")")),
        EditorSymbol(display = ",", action = EditorSymbolAction.Insert(",")),
        EditorSymbol(display = ".", action = EditorSymbolAction.Insert(".")),
        EditorSymbol(display = ";", action = EditorSymbolAction.Insert(";")),
        EditorSymbol(display = "\"", action = EditorSymbolAction.Insert("\"")),
        EditorSymbol(display = "?", action = EditorSymbolAction.Insert("?")),
        EditorSymbol(display = "+", action = EditorSymbolAction.Insert("+")),
        EditorSymbol(display = "-", action = EditorSymbolAction.Insert("-")),
        EditorSymbol(display = "*", action = EditorSymbolAction.Insert("*")),
        EditorSymbol(display = "/", action = EditorSymbolAction.Insert("/")),
        EditorSymbol(display = "<", action = EditorSymbolAction.Insert("<")),
        EditorSymbol(display = ">", action = EditorSymbolAction.Insert(">")),
        EditorSymbol(display = "[", action = EditorSymbolAction.Insert("[")),
        EditorSymbol(display = "]", action = EditorSymbolAction.Insert("]")),
        EditorSymbol(display = ":", action = EditorSymbolAction.Insert(":")),
    )

@Composable
internal fun EditorSymbolBar(
    onSymbol: (EditorSymbolAction) -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(modifier = modifier.fillMaxWidth()) {
        AppDivider()
        Row(
            modifier =
                Modifier.fillMaxWidth()
                    .height(UiDp.dp48)
                    .background(AppTheme.scheme.surface)
                    .horizontalScroll(rememberScrollState())
                    .padding(horizontal = UiDp.dp8),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp2),
        ) {
            EditorSymbols.forEach { symbol ->
                AppIconButton(
                    onClick = { onSymbol(symbol.action) },
                    minWidth = UiDp.dp40,
                    minHeight = UiDp.dp40,
                    cornerRadius = UiDp.dp12,
                ) {
                    AppText(
                        text = symbol.display,
                        style = AppTheme.type.body2,
                        color = AppTheme.scheme.content,
                    )
                }
            }
        }
    }
}
