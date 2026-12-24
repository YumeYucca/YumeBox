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

package com.github.yumeyucca.yumebox.feature.editor.text

import androidx.compose.ui.text.TextRange

/** 搜索结果绑定原文快照，匹配范围统一使用与 Compose 布局相同的 UTF-16 偏移。 */
data class CodeSearchResult(
    val source: String,
    val query: String,
    val matchCase: Boolean,
    val matches: List<TextRange>,
) {
    fun indexAtOrAfter(offset: Int): Int {
        if (matches.isEmpty()) return -1
        var low = 0
        var high = matches.size
        while (low < high) {
            val middle = (low + high) ushr 1
            if (matches[middle].start < offset) low = middle + 1 else high = middle
        }
        return if (low < matches.size) low else 0
    }

    fun nextIndex(current: Int, forward: Boolean): Int {
        if (matches.isEmpty()) return -1
        if (current !in matches.indices) return if (forward) 0 else matches.lastIndex
        return (current + (if (forward) 1 else matches.size - 1)) % matches.size
    }
}

data class CodeSearchHighlights(
    val result: CodeSearchResult,
    val currentIndex: Int,
    val revealRequest: Int,
) {
    val current: TextRange?
        get() = result.matches.getOrNull(currentIndex)
}

/** 字面量查找，不把关键字当作正则；长文查找在调用方的后台任务中执行。 */
fun findCodeMatches(
    source: String,
    query: String,
    matchCase: Boolean,
    maxMatches: Int = 10_000,
    ensureActive: () -> Unit = {},
): CodeSearchResult {
    val matches = ArrayList<TextRange>()
    if (query.isNotEmpty() && maxMatches > 0) {
        var offset = 0
        while (offset <= source.length - query.length && matches.size < maxMatches) {
            ensureActive()
            val start = source.indexOf(query, offset, ignoreCase = !matchCase)
            if (start < 0) break
            val end = start + query.length
            matches += TextRange(start, end)
            offset = end
        }
    }
    return CodeSearchResult(source, query, matchCase, matches)
}

/** 二分定位到可见行的首个匹配，避免每帧遍历全文命中项。 */
internal fun visibleCodeSearchMatches(matches: List<TextRange>, start: Int, end: Int): IntRange {
    if (start >= end || matches.isEmpty()) return IntRange.EMPTY
    var low = 0
    var high = matches.size
    while (low < high) {
        val middle = (low + high) ushr 1
        if (matches[middle].end <= start) low = middle + 1 else high = middle
    }
    val first = low
    while (low < matches.size && matches[low].start < end) low++
    return first until low
}
