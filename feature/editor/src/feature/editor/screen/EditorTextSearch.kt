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

package com.github.yumeyucca.yumebox.feature.editor.screen

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.layout
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.lerp
import com.github.yumeyucca.yumebox.core.locale.currentYumeStrings
import com.github.yumeyucca.yumebox.feature.editor.editor.CodeEditorState
import com.github.yumeyucca.yumebox.feature.editor.engine.EditorBackHandler
import com.github.yumeyucca.yumebox.feature.editor.engine.EditorDock
import com.github.yumeyucca.yumebox.feature.editor.engine.EditorDockActionSize
import com.github.yumeyucca.yumebox.feature.editor.text.CodeSearchHighlights
import com.github.yumeyucca.yumebox.feature.editor.text.CodeSearchResult
import com.github.yumeyucca.yumebox.feature.editor.text.findCodeMatches
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.scaffold.rememberGlasmioSearchTransition
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.GlasmioSearchToolbar
import io.github.yumeyucca.lucide.ChevronDown
import io.github.yumeyucca.lucide.ChevronUp
import io.github.yumeyucca.lucide.Lucide
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.withContext

/** 查找框独占输入焦点，命中状态不借用正文的选区。 */
internal class EditorSearchState {
    var query by mutableStateOf(TextFieldValue())
    var result by mutableStateOf<CodeSearchResult?>(null)
        private set

    var currentIndex by mutableIntStateOf(-1)
        private set

    var revealRequest by mutableIntStateOf(0)
        private set

    fun accept(next: CodeSearchResult, caret: Int) {
        val offset = result?.matches?.getOrNull(currentIndex)?.start ?: caret
        result = next
        currentIndex = next.indexAtOrAfter(offset)
        revealRequest++
    }

    fun move(forward: Boolean) {
        currentIndex = result?.nextIndex(currentIndex, forward) ?: -1
        revealRequest++
    }

    fun highlights(source: String): CodeSearchHighlights? =
        result
            ?.takeIf { (it.source === source || it.source == source) && it.query == query.text }
            ?.let { CodeSearchHighlights(it, currentIndex, revealRequest) }
}

@Composable
internal fun rememberEditorSearchState(state: CodeEditorState, visible: Boolean): EditorSearchState {
    val search = remember(state) { EditorSearchState() }
    LaunchedEffect(state, visible) {
        if (!visible) return@LaunchedEffect
        snapshotFlow { state.content to search.query.text }
            .collectLatest { (text, query) ->
                if (query.isEmpty()) {
                    search.accept(
                        CodeSearchResult(text, query, matchCase = false, emptyList()),
                        state.caret,
                    )
                    return@collectLatest
                }
                delay(100)
                val next =
                    withContext(Dispatchers.Default) {
                        val context = currentCoroutineContext()
                        findCodeMatches(text, query, matchCase = false) { context.ensureActive() }
                    }
                search.accept(next, state.caret)
            }
    }
    return search
}

/** 底部悬浮搜索栏。系统和键盘 inset 由编辑视口统一消费，这里只报自己的高度。 */
@Composable
internal fun EditorTextSearch(
    sourceProvider: () -> String,
    search: EditorSearchState,
    visible: Boolean,
    enabled: Boolean,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val transition = rememberGlasmioSearchTransition(visible)
    val progress = transition.progress.coerceIn(0f, 1f)
    if (!visible && progress == 0f) return

    val source = sourceProvider()
    val active = visible && enabled
    val strings = currentYumeStrings.Editor.Search
    val colors = GlasmioTheme.colors
    val highlights = search.highlights(source)
    val count = highlights?.result?.matches?.size ?: 0
    val position = if (count == 0) 0 else search.currentIndex + 1
    val resultText =
        when {
            highlights == null -> strings.Searching
            count == 0 -> strings.NoMatches
            else -> strings.MatchCount.format(position, count)
        }
    val buttonColor = if (GlasmioTheme.appearance.reduceTransparency) colors.container else Color.Transparent
    EditorBackHandler(enabled = active, onBack = onDismiss)
    Column(
        modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 12.dp).graphicsLayer {
            alpha = transition.progress.coerceIn(0f, 1f)
        },
        horizontalAlignment = Alignment.End,
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        if (search.query.text.isNotEmpty()) {
            EditorDock {
                BasicText(
                    text = resultText,
                    modifier = Modifier.padding(horizontal = 16.dp),
                    style = GlasmioTheme.textStyles.footnote.copy(color = colors.content),
                )
                GlasmioIconButton(
                    onClick = { search.move(forward = false) },
                    enabled = active && count > 0,
                    size = EditorDockActionSize,
                    navigationSurfaceColor = buttonColor,
                    sampleBackdrop = false,
                ) {
                    AppIcon(
                        Lucide.ChevronUp,
                        contentDescription = strings.Previous,
                        modifier = Modifier.size(20.dp),
                        tint = colors.content,
                    )
                }
                GlasmioIconButton(
                    onClick = { search.move(forward = true) },
                    enabled = active && count > 0,
                    size = EditorDockActionSize,
                    navigationSurfaceColor = buttonColor,
                    sampleBackdrop = false,
                ) {
                    AppIcon(
                        Lucide.ChevronDown,
                        contentDescription = strings.Next,
                        modifier = Modifier.size(20.dp),
                        tint = colors.content,
                    )
                }
            }
        }
        GlasmioSearchToolbar(
            query = search.query,
            onQueryChange = { search.query = it },
            onSearch = { if (count > 0) search.move(forward = true) },
            onCancel = onDismiss,
            cancelLabel = strings.Close,
            placeholder = strings.Placeholder,
            enabled = active,
            autoFocus = active,
            morphProgress = progress,
            // Keep the full dock height while the capsule springs open from its trailing edge.
            modifier =
                Modifier.layout { measurable, constraints ->
                    val full = constraints.maxWidth
                    val width = lerp(48.dp, full.toDp(), progress).roundToPx().coerceAtMost(full)
                    val pill = measurable.measure(constraints.copy(minWidth = width, maxWidth = width))
                    layout(full, pill.height) { pill.placeRelative(full - width, 0) }
                },
        )
    }
}
