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

@file:Suppress("UnusedSymbol", "FunctionName")

package com.github.yumeyucca.yumebox.feature.editor.screen

import androidx.compose.runtime.Composable
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.LanguageScope
import com.github.yumeyucca.yumebox.feature.editor.component.EditorSurface
import com.github.yumeyucca.yumebox.feature.editor.editor.rememberConfiguredCodeEditorState
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator

@Composable
fun FullscreenEditorScreen(
    navigator: Navigator,
    title: String = YumeTxt.Editor.Title.Config,
    initialContent: String = "",
    language: LanguageScope = LanguageScope.Yaml,
    onSave: (String) -> Unit = {},
) {
    val editorState =
        rememberConfiguredCodeEditorState(
            initialContent = initialContent,
            language = language,
        )
    EditorSurface(
        title = title.ifBlank { YumeTxt.Editor.Title.Config },
        state = editorState,
        onNavigateUp = navigator::navigateUp,
        onSave = {
            onSave(editorState.content)
            editorState.resetModified()
            navigator.navigateUp()
        },
    )
}
