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

import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.TextFieldValue

@Stable
class CodeDocumentState(initialText: String) {
    private var currentValue by mutableStateOf(TextFieldValue(initialText))
    private var undoAvailable by mutableStateOf(false)
    private var redoAvailable by mutableStateOf(false)

    val value: TextFieldValue
        get() = currentValue

    val canUndo: Boolean
        get() = undoAvailable

    val canRedo: Boolean
        get() = redoAvailable

    private val undoValues = ArrayDeque<TextFieldValue>()
    private val redoValues = ArrayDeque<TextFieldValue>()
    private var historyChars = 0L
    private var lastEditNanos: Long? = null

    fun edit(value: TextFieldValue) {
        val next = value.copy(selection = clampSelection(value.text, value.selection))
        if (next.text == this.value.text) {
            if (next.selection != this.value.selection) lastEditNanos = null
            currentValue = next
            return
        }
        val now = System.nanoTime()
        val previousTime = lastEditNanos
        if (previousTime == null || now - previousTime !in 0..800_000_000L) {
            rememberValue(undoValues, this.value)
        }
        clearHistory(redoValues)
        currentValue = next
        lastEditNanos = now
        publishHistory()
    }

    /** 格式化是独立的撤销步骤，不能与前后的连续输入合并。 */
    internal fun applyFormat(value: TextFieldValue) {
        lastEditNanos = null
        edit(value)
        lastEditNanos = null
    }

    fun syncExternal(source: String) {
        if (source == value.text) return
        currentValue = TextFieldValue(source, clampSelection(source, value.selection))
        clearHistory(undoValues)
        clearHistory(redoValues)
        lastEditNanos = null
        publishHistory()
    }

    fun undo() {
        lastEditNanos = null
        if (undoValues.isEmpty()) return
        val previous = undoValues.removeLast()
        historyChars -= previous.text.length
        rememberValue(redoValues, value)
        currentValue = previous
        publishHistory()
    }

    fun redo() {
        lastEditNanos = null
        if (redoValues.isEmpty()) return
        val next = redoValues.removeLast()
        historyChars -= next.text.length
        rememberValue(undoValues, value)
        currentValue = next
        publishHistory()
    }

    private fun clearHistory(history: ArrayDeque<TextFieldValue>) {
        if (history.isEmpty()) return
        for (entry in history) historyChars -= entry.text.length
        history.clear()
    }

    private fun rememberValue(history: ArrayDeque<TextFieldValue>, snapshot: TextFieldValue) {
        if (snapshot.text.length > MaxHistoryChars) {
            // 无法保留相邻状态时截断该方向，避免跳过这一事务进行撤销或重做。
            clearHistory(history)
            return
        }
        history.addLast(snapshot.copy(composition = null))
        historyChars += snapshot.text.length
    }

    private fun publishHistory() {
        while (
            undoValues.size + redoValues.size > MaxHistoryEntries || historyChars > MaxHistoryChars
        ) {
            val removed =
                if (undoValues.isNotEmpty()) undoValues.removeFirst() else redoValues.removeFirst()
            historyChars -= removed.text.length
        }
        undoAvailable = undoValues.isNotEmpty()
        redoAvailable = redoValues.isNotEmpty()
    }
}

private fun clampSelection(source: String, range: TextRange): TextRange {
    fun boundary(offset: Int, forward: Boolean): Int {
        val clamped = offset.coerceIn(0, source.length)
        if (
            clamped > 0 &&
                clamped < source.length &&
                source[clamped - 1].isHighSurrogate() &&
                source[clamped].isLowSurrogate()
        ) {
            return if (forward) clamped + 1 else clamped - 1
        }
        return clamped
    }
    if (range.collapsed) return TextRange(boundary(range.start, false))
    val start = boundary(range.min, false)
    val end = boundary(range.max, true)
    return if (range.reversed) TextRange(end, start) else TextRange(start, end)
}

private const val MaxHistoryEntries = 150
private const val MaxHistoryChars = 2_000_000L
