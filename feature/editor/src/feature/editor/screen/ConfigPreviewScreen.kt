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

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.feature.editor.screen

import android.widget.Toast
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import androidx.compose.runtime.LaunchedEffect
import com.github.yumeyucca.yumebox.common.util.toast
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.LanguageScope
import com.github.yumeyucca.yumebox.feature.editor.component.EditorSurface
import com.github.yumeyucca.yumebox.feature.editor.editor.rememberConfiguredCodeEditorState
import com.github.yumeyucca.yumebox.feature.editor.format.CodeFormatter
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

@Composable
fun ConfigPreviewScreen(
    navigator: Navigator,
    title: String = YumeTxt.Editor.Title.Preview,
    initialContent: String = "",
    language: LanguageScope = LanguageScope.Yaml,
    onSave: (suspend (String) -> Unit)? = null,
) {
    val context = LocalContext.current
    val coroutineScope = rememberCoroutineScope()
    var isSaving by remember { mutableStateOf(false) }

    val editorState =
        rememberConfiguredCodeEditorState(
            initialContent = initialContent,
            language = language,
        )
    LaunchedEffect(initialContent, language, editorState) {
        if (language != LanguageScope.Json) return@LaunchedEffect
        val formatted =
            withContext(Dispatchers.Default) { CodeFormatter.format(initialContent, language) }
        if (formatted != null && formatted != initialContent && !editorState.isModified) {
            editorState.loadContent(formatted)
        }
    }


    val saveContent: () -> Unit = {
        val save = onSave
        if (!isSaving && save != null) {
            isSaving = true
            coroutineScope.launch {
                try {
                    runCatching { save(editorState.content) }
                        .onSuccess {
                            editorState.resetModified()
                            navigator.navigateUp()
                        }
                        .onFailure { error ->
                            // Leaving the screen cancels this scope; that is not a save failure.
                            if (error is CancellationException) throw error
                            context.toast(error.message ?: YumeTxt.Editor.Message.SaveFailed, Toast.LENGTH_LONG)
                        }
                } finally {
                    isSaving = false
                }
            }
        }
    }

    EditorSurface(
        title = title.ifBlank { YumeTxt.Editor.Title.Preview },
        state = editorState,
        onNavigateUp = navigator::navigateUp,
        editable = onSave != null,
        saving = isSaving,
        onSave = if (onSave == null) null else saveContent,
    )
}
