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

package com.github.yumeyucca.yumebox.feature.editor.editor

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import io.github.rosemoe.sora.widget.CodeEditor
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.lucide.ClipboardPaste
import io.github.yumeyucca.lucide.lucide.Copy
import io.github.yumeyucca.lucide.lucide.Scissors
import io.github.yumeyucca.lucide.lucide.TextCursor
import kotlin.math.max
import kotlin.math.min
import kotlin.math.roundToInt
import top.yukonga.miuix.kmp.basic.DropdownEntry
import top.yukonga.miuix.kmp.basic.DropdownItem
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.glass.GlassIconDropdownMenu
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchorContent

internal enum class SelectionAction {
    Cut,
    Copy,
    Paste,
    SelectAll,
}

internal data class SelectionMenuState(
    val editor: CodeEditor,
    val anchorX: Int,
    val anchorY: Int,
    val canCut: Boolean,
    val canPaste: Boolean,
    val canSelectAll: Boolean,
)

internal class SelectionMenuController {
    var state by mutableStateOf<SelectionMenuState?>(null)
        private set

    var isVisible by mutableStateOf(false)
        private set

    private var suppressUntil = 0L

    fun update(next: SelectionMenuState?) {
        if (next == null) {
            dismiss()
            return
        }
        if (System.currentTimeMillis() < suppressUntil) return
        state = next
        isVisible = true
    }

    fun dismiss() {
        isVisible = false
    }

    /** Drops the menu after the editor itself goes away. A normal close only hides it, so the panel can collapse. */
    fun clear() {
        isVisible = false
        state = null
    }

    fun dismissForAction() {
        suppressUntil = System.currentTimeMillis() + 350L
        dismiss()
    }
}

internal fun buildSelectionMenuState(editor: CodeEditor): SelectionMenuState? {
    val cursor = editor.getCursor()
    if (!cursor.isSelected()) return null

    val rowHeight = editor.getRowHeight()
    val leftX = editor.getCharOffsetX(cursor.getLeftLine(), cursor.getLeftColumn())
    val rightX = editor.getCharOffsetX(cursor.getRightLine(), cursor.getRightColumn())
    val leftY = editor.getCharOffsetY(cursor.getLeftLine(), cursor.getLeftColumn())
    val rightY = editor.getCharOffsetY(cursor.getRightLine(), cursor.getRightColumn())
    val selectionTop = min(leftY, rightY) - rowHeight
    val selectionBottom = max(leftY, rightY)
    val canCut = editor.isEditable
    val canPaste = editor.isEditable && editor.hasClip()
    val canSelectAll = editor.getText().toString().isNotEmpty()
    // Copy is always offered; the other rows depend on the selection.
    val actionCount = 1 + listOf(canCut, canPaste, canSelectAll).count { it }
    val topGuard = editor.getDpUnit() * (actionCount * 48f + 24f)
    val anchorY =
        if (selectionTop > topGuard) {
            selectionTop - rowHeight / 2f
        } else {
            selectionBottom + rowHeight / 2f
        }

    return SelectionMenuState(
        editor = editor,
        anchorX = ((leftX + rightX) / 2f).coerceIn(0f, editor.getWidth().toFloat()).roundToInt(),
        anchorY = anchorY.coerceIn(0f, editor.getHeight().toFloat()).roundToInt(),
        canCut = canCut,
        canPaste = canPaste,
        canSelectAll = canSelectAll,
    )
}

internal fun CodeEditor.performSelectionAction(action: SelectionAction) {
    when (action) {
        SelectionAction.Cut -> if (getCursor().isSelected()) cutText()
        SelectionAction.Copy -> {
            copyText()
            setSelection(getCursor().getRightLine(), getCursor().getRightColumn())
        }
        SelectionAction.Paste -> {
            pasteText()
            setSelection(getCursor().getRightLine(), getCursor().getRightColumn())
        }
        SelectionAction.SelectAll -> selectAll()
    }
}

/**
 * Places the panel's anchor at the caret.
 *
 * The caret offsets are editor-local, so this node has to sit in the editor's own layout; only the panel itself is
 * hoisted to the page root by [SelectionMenuHost].
 */
@Composable
internal fun SelectionActionsAnchor(
    state: SelectionMenuState,
    anchor: GlassPopupAnchor,
) {
    Box(
        modifier =
            Modifier.offset { IntOffset(state.anchorX, state.anchorY) }
                .size(1.dp)
                .glassPopupAnchor(
                    anchor = anchor,
                    cornerRadius = 1.dp,
                    floating = true,
                )
                .glassPopupAnchorContent(anchor)
    )
}

/**
 * The text selection actions, composed where the page draws its other root-level panels.
 *
 * The rows follow the selection: copy is always offered, the rest only when the editor can perform them.
 */
@Composable
internal fun BoxScope.SelectionMenuHost(
    controller: SelectionMenuController,
    anchor: GlassPopupAnchor,
) {
    var retained by remember { mutableStateOf(controller.state) }
    controller.state?.let { retained = it }
    val menuState = retained ?: return
    TextSelectionActionsMenu(
        state = menuState,
        show = controller.isVisible && controller.state != null,
        anchor = anchor,
        onDismiss = controller::dismiss,
        onAction = { action ->
            controller.dismissForAction()
            menuState.editor.performSelectionAction(action)
        },
    )
}

@Composable
private fun BoxScope.TextSelectionActionsMenu(
    state: SelectionMenuState,
    show: Boolean,
    anchor: GlassPopupAnchor,
    onDismiss: () -> Unit,
    onAction: (SelectionAction) -> Unit,
) {
    val entries =
        remember(state.canCut, state.canPaste, state.canSelectAll, onAction, onDismiss) {
            val run: (SelectionAction) -> () -> Unit = { action ->
                {
                    onAction(action)
                    onDismiss()
                }
            }
            listOf(
                DropdownEntry(
                    items =
                        buildList {
                            if (state.canCut) {
                                add(
                                    DropdownItem(
                                        text = YumeTxt.Editor.Action.Cut,
                                        icon = { MenuIcon(Lucide.Scissors, it) },
                                        onClick = run(SelectionAction.Cut),
                                    )
                                )
                            }
                            add(
                                DropdownItem(
                                    text = YumeTxt.Editor.Action.Copy,
                                    icon = { MenuIcon(Lucide.Copy, it) },
                                    onClick = run(SelectionAction.Copy),
                                )
                            )
                            if (state.canPaste) {
                                add(
                                    DropdownItem(
                                        text = YumeTxt.Editor.Action.Paste,
                                        icon = { MenuIcon(Lucide.ClipboardPaste, it) },
                                        onClick = run(SelectionAction.Paste),
                                    )
                                )
                            }
                            if (state.canSelectAll) {
                                add(
                                    DropdownItem(
                                        text = YumeTxt.Editor.Action.SelectAll,
                                        icon = { MenuIcon(Lucide.TextCursor, it) },
                                        onClick = run(SelectionAction.SelectAll),
                                    )
                                )
                            }
                        }
                )
            )
        }
    GlassIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = anchor,
        anchorContent = { Box(Modifier.size(1.dp)) },
        entries = entries,
        backdrop = glassSurfaceBackdrop(),
    )
}

@Composable
private fun MenuIcon(imageVector: ImageVector, modifier: Modifier) {
    Icon(
        imageVector = imageVector,
        contentDescription = null,
        modifier = modifier.size(UiDp.dp18),
    )
}
