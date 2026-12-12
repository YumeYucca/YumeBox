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
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.appGlassSurfaceBackdrop

@Composable
internal fun DeleteConfirmDialog(
    show: Boolean,
    profileName: String,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    onDismissFinished: (() -> Unit)? = null,
) {
    AppDialog(
        show = show,
        title = YumeTxt.ProfilesPage.DeleteDialog.Title,
        summary = YumeTxt.ProfilesPage.DeleteDialog.Message.format(profileName),
        onDismissRequest = onDismiss,
        onDismissFinished = onDismissFinished,
        host = AppDialogHost.Glass(backdrop = appGlassSurfaceBackdrop()),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp12),
        ) {
            AppButton(
                onClick = onDismiss,
                text = YumeTxt.ProfilesPage.Button.Cancel,
                modifier = Modifier.weight(1f),
                style = AppButtonStyle.GlassDialog,
            )
            AppButton(
                onClick = onConfirm,
                text = YumeTxt.ProfilesPage.DeleteDialog.Confirm,
                modifier = Modifier.weight(1f),
                emphasis = AppButtonEmphasis.Destructive,
                style = AppButtonStyle.GlassDialog,
            )
        }
    }
}
