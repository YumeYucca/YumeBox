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
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.union
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.common.util.toast
import com.github.yumeyucca.yumebox.core.locale.currentYumeStrings
import com.github.yumeyucca.yumebox.core.model.LanguageScope
import com.github.yumeyucca.yumebox.feature.editor.editor.CodeEditorState
import com.github.yumeyucca.yumebox.feature.editor.engine.GithubGrammarIndex
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.icons.SfIcon
import io.github.neoruaa.glasmio.glass.glasmioMenuAnchor
import io.github.neoruaa.glasmio.glass.rememberGlasmioMenuAnchorState
import io.github.neoruaa.glasmio.ui.GlasmioCascadingMenu
import io.github.neoruaa.glasmio.ui.GlasmioCascadingMenuItem
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Languages
import io.github.yumeyucca.lucide.ListOrdered
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.Redo2
import io.github.yumeyucca.lucide.RemoveFormatting
import io.github.yumeyucca.lucide.Search
import io.github.yumeyucca.lucide.TextWrap
import io.github.yumeyucca.lucide.Undo2
import io.github.yumeyucca.lucide.WandSparkles
import kotlinx.coroutines.launch

@Composable
internal fun EditorActionsMenu(
    state: CodeEditorState,
    editable: Boolean,
    enabled: Boolean,
    onTextChange: (String) -> Unit,
    onSave: (() -> Unit)?,
    onSearch: () -> Unit,
    wordWrap: Boolean,
    onWordWrap: () -> Unit,
    lineNumbers: Boolean,
    onLineNumbers: () -> Unit,
    fontSize: Int,
    onFontSize: (Int) -> Unit,
    syntax: String,
    onSyntax: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val strings = currentYumeStrings.Editor
    val menu = strings.Menu
    val anchor = rememberGlasmioMenuAnchorState()
    val coroutineScope = rememberCoroutineScope()
    var expanded by remember { mutableStateOf(false) }
    var formatting by remember { mutableStateOf(false) }
    val anchorCoords = remember { arrayOfNulls<LayoutCoordinates>(1) }
    val open = { expanded = true }
    val effectiveEnabled = enabled && !formatting
    // The cascading menu emits an empty anchor. Keep that out of the merged button row.
    Box(
        modifier.onGloballyPositioned { anchorCoords[0] = it },
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if (onSave != null) {
                AppBarIconButton(onClick = onSave, enabled = effectiveEnabled) {
                    AppIcon(Lucide.Check, contentDescription = strings.Action.Save, tint = GlasmioTheme.colors.content)
                }
            }
            AppBarIconButton(
                onClick = open,
                enabled = effectiveEnabled,
                modifier = Modifier.glasmioMenuAnchor(anchor, if (effectiveEnabled) open else null),
            ) {
                // The toolbar menu uses the library's horizontal ellipsis, not a vertical dot column.
                SfIcon("ellipsis", menu.More, tint = GlasmioTheme.colors.content)
            }
        }
        if (expanded && effectiveEnabled) {
            val context = LocalContext.current
            val margin = with(LocalDensity.current) { 12.dp.toPx() }
            val language = GithubGrammarIndex.forScope(syntax)?.name
            val screenOrigin =
                anchorCoords[0]
                    ?.takeIf { it.isAttached }
                    ?.let { it.localToScreen(Offset.Zero) - it.localToWindow(Offset.Zero) }
                    ?: Offset.Zero
            GlasmioCascadingMenu(
                anchorBounds = anchor.bounds?.translate(Offset(0f, margin)),
                menuAnchorState = anchor,
                expandFromAnchor = Alignment.End,
                title = menu.More,
                expandedDescription = menu.Expanded,
                collapsedDescription = menu.Collapsed,
                onDismiss = { expanded = false },
                forceBelowAnchor = true,
                viewportBounds = editorMenuViewport(screenOrigin, margin),
                useAccentIcons = false,
                items =
                    buildList {
                        add(
                            GlasmioCascadingMenuItem(
                                title = strings.Action.Search,
                                icon = { MenuIcon(Lucide.Search) },
                                onClick = onSearch,
                            ),
                        )
                        add(
                            GlasmioCascadingMenuItem(
                                title = menu.WordWrap,
                                icon = { MenuIcon(Lucide.TextWrap) },
                                separatorBefore = true,
                                checked = wordWrap,
                                onClick = onWordWrap,
                            ),
                        )
                        add(
                            GlasmioCascadingMenuItem(
                                title = menu.LineNumbers,
                                icon = { MenuIcon(Lucide.ListOrdered) },
                                checked = lineNumbers,
                                onClick = onLineNumbers,
                            ),
                        )
                        add(
                            GlasmioCascadingMenuItem(
                                title = strings.Action.Undo,
                                icon = { MenuIcon(Lucide.Undo2) },
                                enabled = editable && state.canUndo,
                                onClick = {
                                    state.undo()
                                    onTextChange(state.content)
                                },
                            ),
                        )
                        add(
                            GlasmioCascadingMenuItem(
                                title = strings.Action.Redo,
                                icon = { MenuIcon(Lucide.Redo2) },
                                enabled = editable && state.canRedo,
                                onClick = {
                                    state.redo()
                                    onTextChange(state.content)
                                },
                            ),
                        )
                        if (editable && state.language != LanguageScope.Text && syntax == state.language.scopeName) {
                            add(
                                GlasmioCascadingMenuItem(
                                    title = strings.Action.Format,
                                    icon = { MenuIcon(Lucide.WandSparkles) },
                                    enabled = !formatting,
                                    onClick = {
                                        if (formatting) return@GlasmioCascadingMenuItem
                                        formatting = true
                                        coroutineScope.launch {
                                            try {
                                                if (state.formatAsync()) {
                                                    onTextChange(state.content)
                                                    context.toast(strings.Message.FormatSuccess)
                                                } else {
                                                    context.toast(strings.Message.FormatSkipped)
                                                }
                                            } finally {
                                                formatting = false
                                            }
                                        }
                                    },
                                ),
                            )
                        }
                        add(
                            GlasmioCascadingMenuItem(
                                title = strings.Action.FontSize,
                                icon = { MenuIcon(Lucide.RemoveFormatting) },
                                separatorBefore = true,
                                subtitle = fontSize.toString(),
                                children =
                                    (10..24 step 2).map { size ->
                                        GlasmioCascadingMenuItem(
                                            title = size.toString(),
                                            checked = size == fontSize,
                                            onClick = { onFontSize(size) },
                                        )
                                    },
                            ),
                        )
                        add(
                            GlasmioCascadingMenuItem(
                                title = menu.Language,
                                icon = { MenuIcon(Lucide.Languages) },
                                subtitle = language ?: menu.PlainText,
                                children =
                                    GithubGrammarIndex.languages.map { name ->
                                        val grammar = GithubGrammarIndex.forHint(name)
                                        GlasmioCascadingMenuItem(
                                            title = grammar?.name ?: menu.PlainText,
                                            checked = language == grammar?.name,
                                            onClick = { onSyntax(grammar?.scope ?: LanguageScope.Text.scopeName) },
                                        )
                                    },
                            ),
                        )
                    },
            )
        }
    }
}

/** Parent and child popups use different vertical origins in a floating window. */
@Composable
private fun editorMenuViewport(origin: Offset, margin: Float): Rect? {
    val density = LocalDensity.current
    val direction = LocalLayoutDirection.current
    val window = LocalWindowInfo.current.containerSize
    val safe = WindowInsets.safeDrawing.union(WindowInsets.ime)
    val left = safe.getLeft(density, direction) + margin
    val right = window.width - safe.getRight(density, direction) - margin
    val top = safe.getTop(density) + margin + maxOf(0f, origin.y)
    val bottom = window.height - safe.getBottom(density) - margin + minOf(0f, origin.y)
    return if (right > left && bottom - top > margin * 2f) Rect(left, top, right, bottom) else null
}

@Composable
private fun MenuIcon(icon: ImageVector) {
    AppIcon(icon, contentDescription = null, modifier = Modifier.size(20.dp), tint = GlasmioTheme.colors.content)
}
