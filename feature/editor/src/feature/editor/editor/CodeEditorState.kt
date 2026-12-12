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

package com.github.yumeyucca.yumebox.feature.editor.editor

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.TextFieldValue
import com.github.yumeyucca.yumebox.core.model.LanguageScope
import com.github.yumeyucca.yumebox.feature.editor.engine.CodeDocumentState
import com.github.yumeyucca.yumebox.feature.editor.format.CodeFormatter

/** 预览、全屏和配置页共用的默认字号。 */
internal const val DefaultEditorFontSizeSp = 14f

/**
 * 页面持有的编辑会话。正文、选区和撤销栈在 [document] 里，这里只记“相对哪一版算改过”。
 */
class CodeEditorState(
    initialContent: String = "",
    val language: LanguageScope = LanguageScope.Yaml,
) {
    val document = CodeDocumentState(initialContent)

    private var baseline = initialContent

    val content: String
        get() = document.value.text

    val caret: Int
        get() = document.value.selection.min

    val isModified: Boolean
        get() = content != baseline

    val canUndo: Boolean
        get() = document.canUndo

    val canRedo: Boolean
        get() = document.canRedo

    /** 外部载入正文。和当前文本相同时不重置光标和撤销栈。 */
    fun loadContent(newContent: String) {
        baseline = newContent
        document.syncExternal(newContent)
    }

    fun resetModified() {
        baseline = content
    }

    fun undo() = document.undo()

    fun redo() = document.redo()

    fun format(): Boolean {
        val formatted = CodeFormatter.format(content, language) ?: return false
        if (formatted == content) return false
        document.edit(TextFieldValue(formatted, TextRange(formatted.length)))
        return true
    }

    /** 用 [text] 替换当前选区；没有选区时插在光标处。 */
    fun insert(text: String) {
        val value = document.value
        val start = value.selection.min
        val end = value.selection.max
        val next = value.text.replaceRange(start, end, text)
        document.edit(TextFieldValue(next, TextRange(start + text.length)))
    }

    /** 符号栏的缩进键：YAML 用两个空格，不插入制表符。 */
    fun indent() = insert("  ")
}

@Composable
fun rememberConfiguredCodeEditorState(
    initialContent: String,
    language: LanguageScope,
): CodeEditorState = remember(initialContent, language) { CodeEditorState(initialContent, language) }
