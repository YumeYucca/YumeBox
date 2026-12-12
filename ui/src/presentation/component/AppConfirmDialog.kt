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

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.runtime.Composable
import com.github.yumeyucca.yumebox.core.locale.YumeTxt

@Composable
fun AppConfirmDialog(
    show: Boolean,
    title: String,
    message: String,
    onDismissRequest: () -> Unit,
    onConfirm: () -> Unit,
    confirmText: String = YumeTxt.Component.Button.Confirm,
    cancelText: String = YumeTxt.Component.Button.Cancel,
) {
    AppDialog(
        show = show,
        title = title,
        onDismissRequest = onDismissRequest,
        buttons =
            glasmioDialogButtons(
                onCancel = onDismissRequest,
                onConfirm = onConfirm,
                cancelText = cancelText,
                confirmText = confirmText,
            ),
    ) {
        AppDialogColumn {
            AppDialogMessage(message = message)
            DialogButtonRow(
                onCancel = onDismissRequest,
                onConfirm = onConfirm,
                cancelText = cancelText,
                confirmText = confirmText,
            )
        }
    }
}
