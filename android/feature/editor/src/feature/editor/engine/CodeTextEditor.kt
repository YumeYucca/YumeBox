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

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.github.yumeyucca.yumebox.feature.editor.engine.EditorFontFamily
import com.github.yumeyucca.yumebox.feature.editor.engine.LocalEditorContentInsets
import com.github.yumeyucca.yumebox.feature.editor.text.CodeSearchHighlights
import com.github.yumeyucca.yumebox.feature.editor.text.EditorSyntax
import com.github.yumeyucca.yumebox.feature.editor.text.GlasmioEditableText
import com.github.yumeyucca.yumebox.feature.editor.text.LocalGlasmioTextEditingHost
import com.github.yumeyucca.yumebox.feature.editor.text.rememberGlasmioCodeSyntaxPainter
import com.github.yumeyucca.yumebox.presentation.navigation.LocalRouteExiting
import io.github.neoruaa.glasmio.core.GlasmioTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.isActive
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

/** Glasmio 独占输入、滚动、光标和选区；调用方通过 [state] 提供外部正文更新。 */
@Composable
fun CodeTextEditor(
    state: CodeDocumentState,
    onSourceChange: (String) -> Unit,
    modifier: Modifier = Modifier,
    language: String? = null,
    editable: Boolean = true,
    wordWrap: Boolean = false,
    lineNumbers: Boolean = true,
    fontSize: Int = 14,
    searching: Boolean = false,
    searchHighlights: CodeSearchHighlights? = null,
    contentPadding: PaddingValues? = null,
    viewportInsets: PaddingValues? = null,
    revealSelection: Boolean = !searching,
) {
    val host = LocalGlasmioTextEditingHost.current
    val rootView = LocalView.current.rootView
    if (host == null || host.windowView !== rootView) {
        TextSelectionHost {
            CodeTextEditor(
                state = state,
                onSourceChange = onSourceChange,
                modifier = modifier,
                language = language,
                editable = editable,
                wordWrap = wordWrap,
                lineNumbers = lineNumbers,
                fontSize = fontSize,
                searching = searching,
                searchHighlights = searchHighlights,
                contentPadding = contentPadding,
                viewportInsets = viewportInsets,
                revealSelection = revealSelection,
            )
        }
        return
    }
    val contentInsets = viewportInsets ?: LocalEditorContentInsets.current
    val focus = remember { FocusRequester() }
    val focusManager = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current
    val focusReady = LocalEditorFocusReady.current
    val exiting = LocalRouteExiting.current
    var placed by remember { mutableStateOf(false) }
    LaunchedEffect(editable, focusReady, placed, searching, exiting) {
        if (exiting) {
            focusManager.clearFocus(force = true)
            keyboard?.hide()
        } else if (editable && focusReady && placed && !searching) {
            withFrameNanos {}
            focus.requestFocus()
            keyboard?.show()
        }
    }
    val context = LocalContext.current.applicationContext
    val highlighter = remember(state, context) { TextMateHighlighter(context) }
    val highlightingLock = remember(highlighter) { Mutex() }
    val colors = GlasmioTheme.colors
    val text = state.value.text
    val bodyStyle = GlasmioTheme.textStyles.body
    val editorTextStyle =
        remember(bodyStyle, colors.content, fontSize) {
            bodyStyle.copy(
                color = colors.content,
                fontFamily = EditorFontFamily,
                fontSize = fontSize.sp,
                lineHeight = (fontSize * 24f / 14f).sp,
            )
        }
    val syntaxPainter = key(state, language, colors.isDark) { rememberGlasmioCodeSyntaxPainter(editorTextStyle) }
    var syntax by
        remember(state, language, colors.isDark) {
            mutableStateOf(EditorSyntax(text, emptyList()))
        }
    LaunchedEffect(state, text, language, colors.isDark, exiting) {
        if (exiting) return@LaunchedEffect
        delay(150)
        val result =
            withContext(Dispatchers.Default) {
                val jobContext = currentCoroutineContext()
                highlightingLock.withLock {
                    highlighter.highlight(text, language, colors.isDark) { jobContext.isActive }
                }
            }
        ensureActive()
        syntax = EditorSyntax(text, result)
    }
    GlasmioEditableText(
        value = state.value,
        onValueChange = { next ->
            if (editable) {
                val previous = state.value.text
                state.edit(next)
                if (previous != next.text) onSourceChange(next.text)
            } else {
                state.edit(next.copy(text = state.value.text))
            }
        },
        modifier = modifier.focusRequester(focus).onGloballyPositioned { placed = true },
        readOnly = !editable,
        textStyle = editorTextStyle,
        singleLine = false,
        maxLines = Int.MAX_VALUE,
        syntaxOverlay = syntax,
        syntaxPainter = syntaxPainter,
        revealSelection = revealSelection,
        searchHighlights = searchHighlights,
        wordWrap = wordWrap,
        lineNumbers = lineNumbers,
        topViewportInset = contentInsets.calculateTopPadding(),
        bottomViewportInset = contentInsets.calculateBottomPadding(),
        contentPadding =
            contentPadding
                ?: PaddingValues(
                    top = contentInsets.calculateTopPadding() + 4.dp,
                    bottom = contentInsets.calculateBottomPadding() + 16.dp,
                ),
    )
}
