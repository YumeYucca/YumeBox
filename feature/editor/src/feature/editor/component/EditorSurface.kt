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

package com.github.yumeyucca.yumebox.feature.editor.component

import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.feature.editor.editor.CodeEditorState
import com.github.yumeyucca.yumebox.feature.editor.editor.DefaultEditorFontSizeSp
import com.github.yumeyucca.yumebox.feature.editor.engine.CodeTextEditor
import com.github.yumeyucca.yumebox.feature.editor.screen.EditorActionsMenu
import com.github.yumeyucca.yumebox.feature.editor.screen.EditorTextSearch
import com.github.yumeyucca.yumebox.feature.editor.screen.rememberEditorSearchState

@Composable
internal fun EditorSurface(
    title: String,
    state: CodeEditorState,
    onNavigateUp: () -> Unit,
    onTextChange: (String) -> Unit = {},
    hasUnsavedChanges: Boolean = state.isModified,
    onDiscard: () -> Unit = {},
    editable: Boolean = true,
    saving: Boolean = false,
    onSave: (() -> Unit)? = null,
) {
    val focusManager = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current
    var wordWrap by rememberSaveable { mutableStateOf(false) }
    var lineNumbers by rememberSaveable { mutableStateOf(true) }
    var fontSize by rememberSaveable { mutableIntStateOf(DefaultEditorFontSizeSp.toInt()) }
    // Highlighting is a display preference. Changing it must never replace the document or its formatter.
    var syntax by rememberSaveable(state.language) { mutableStateOf(state.language.scopeName) }
    var searching by remember { mutableStateOf(false) }
    var searchHeight by remember { mutableIntStateOf(0) }
    val search = rememberEditorSearchState(state, searching)
    val dismissSearch = {
        focusManager.clearFocus(force = true)
        keyboard?.hide()
        search.highlights(state.content)?.current?.let { match ->
            state.document.edit(state.document.value.copy(selection = TextRange(match.start), composition = null))
        }
        searching = false
    }

    EditorViewport(
        title = title,
        hasUnsavedChanges = hasUnsavedChanges,
        onNavigateUp = onNavigateUp,
        onDiscard = onDiscard,
        locked = saving,
        dismissSearch = if (searching) dismissSearch else null,
        bottomInset = if (searching) with(LocalDensity.current) { searchHeight.toDp() } else 0.dp,
        actions = { modifier ->
            EditorActionsMenu(
                modifier = modifier,
                state = state,
                editable = editable,
                enabled = !saving,
                onTextChange = onTextChange,
                onSave = onSave,
                onSearch = { if (searching) dismissSearch() else searching = true },
                wordWrap = wordWrap,
                onWordWrap = { wordWrap = !wordWrap },
                lineNumbers = lineNumbers,
                onLineNumbers = { lineNumbers = !lineNumbers },
                fontSize = fontSize,
                onFontSize = { fontSize = it },
                syntax = syntax,
                onSyntax = { syntax = it },
            )
        },
        overlay = {
            EditorTextSearch(
                sourceProvider = { state.content },
                search = search,
                visible = searching,
                enabled = !saving,
                onDismiss = dismissSearch,
                modifier = Modifier.align(Alignment.BottomCenter).onSizeChanged { searchHeight = it.height },
            )
        },
    ) {
        CodeTextEditor(
            state = state.document,
            onSourceChange = onTextChange,
            modifier = Modifier.fillMaxSize(),
            language = syntax,
            editable = editable && !saving,
            wordWrap = wordWrap,
            lineNumbers = lineNumbers,
            fontSize = fontSize,
            searching = searching,
            searchHighlights = if (searching) search.highlights(state.content) else null,
        )
    }
}
