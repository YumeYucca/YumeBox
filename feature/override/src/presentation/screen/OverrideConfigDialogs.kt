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

package com.github.yumeyucca.yumebox.feature.override.presentation.screen

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.OverrideConfig
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

@Composable
internal fun DeleteConfigDialog(
    show: Boolean,
    name: String,
    inUse: Boolean,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    onDismissFinished: () -> Unit,
) {
    val dialog = YumeTxt.Override.Dialog.Delete
    val buttons = YumeTxt.Override.Dialog.Button
    val message = if (inUse) dialog.InUseMessage else dialog.Message
    AppDialog(
        show = show,
        title = dialog.Title,
        summary = message.format(name),
        onDismissRequest = onDismiss,
        onDismissFinished = onDismissFinished,
    ) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(UiDp.dp12)) {
            AppButton(
                text = buttons.Cancel,
                onClick = onDismiss,
                modifier = Modifier.weight(1f),
                style = AppButtonStyle.GlassDialog,
            )
            AppButton(
                text = buttons.Delete,
                onClick = onConfirm,
                modifier = Modifier.weight(1f),
                emphasis = AppButtonEmphasis.Destructive,
                style = AppButtonStyle.GlassDialog,
            )
        }
    }
}

@Composable
internal fun RenameConfigDialog(
    show: Boolean,
    config: OverrideConfig?,
    onConfirm: (String) -> Unit,
    onDismiss: () -> Unit,
) {
    var name by remember(show, config?.id) { mutableStateOf(config?.name.orEmpty()) }

    fun confirmRename() {
        val trimmed = name.trim()
        if (trimmed.isNotEmpty()) onConfirm(trimmed)
    }

    AppTextFieldDialog(
        show = show,
        title = YumeTxt.Override.Dialog.Rename,
        value = name,
        onValueChange = { name = it },
        onDismissRequest = onDismiss,
        onConfirm = { confirmRename() },
        singleLine = true,
        onImeAction = { confirmRename() },
    )
}
