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

@file:Suppress("UnusedSymbol", "FunctionName")

package com.github.yumeyucca.yumebox.screen.profiles

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop

@Composable
internal fun DeleteConfirmDialog(
    show: Boolean,
    profileName: String,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    onDismissFinished: (() -> Unit)? = null,
) {
    AppGlassDialog(
        show = show,
        backdrop = glassSurfaceBackdrop(),
        title = YumeTxt.ProfilesPage.DeleteDialog.Title,
        summary = YumeTxt.ProfilesPage.DeleteDialog.Message.format(profileName),
        onDismissRequest = onDismiss,
        onDismissFinished = onDismissFinished,
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp12),
        ) {
            AppGlassDialogButton(onClick = onDismiss, modifier = Modifier.weight(1f)) {
                AppText(YumeTxt.ProfilesPage.Button.Cancel, style = AppTheme.type.button)
            }
            AppGlassDialogButton(
                onClick = onConfirm,
                modifier = Modifier.weight(1f),
                role = AppGlassDialogButtonRole.Destructive,
            ) {
                AppText(YumeTxt.ProfilesPage.DeleteDialog.Confirm, style = AppTheme.type.button)
            }
        }
    }
}
