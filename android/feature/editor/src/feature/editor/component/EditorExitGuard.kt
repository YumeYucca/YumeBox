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

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import com.github.yumeyucca.yumebox.feature.editor.engine.EditorBackHandler

/** The toolbar button and system back must make exactly the same exit decision. */
@Composable
internal fun EditorExitGuard(
    hasUnsavedChanges: Boolean,
    onNavigateUp: () -> Unit,
    onDiscard: () -> Unit,
    locked: Boolean,
    dismissSearch: (() -> Unit)?,
    content: @Composable (onBack: () -> Unit) -> Unit,
) {
    val focusManager = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current
    var showDiscardDialog by remember { mutableStateOf(false) }
    val dismissAndNavigateUp: () -> Unit = {
        focusManager.clearFocus(force = true)
        keyboard?.hide()
        onNavigateUp()
    }
    val onBack: () -> Unit = {
        when {
            locked -> Unit
            dismissSearch != null -> dismissSearch()
            hasUnsavedChanges -> showDiscardDialog = true
            else -> dismissAndNavigateUp()
        }
    }
    EditorBackHandler(
        enabled = locked || dismissSearch != null || hasUnsavedChanges,
        onBack = onBack,
    )
    content(onBack)

    DiscardChangesDialog(
        show = showDiscardDialog,
        onDismiss = { showDiscardDialog = false },
        onDiscard = {
            onDiscard()
            dismissAndNavigateUp()
        },
    )
}
