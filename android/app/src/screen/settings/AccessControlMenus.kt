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

package com.github.yumeyucca.yumebox.screen.settings

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.util.toast
import java.util.Locale

internal fun importAccessControlPackages(
    context: Context,
    viewModel: AccessControlViewModel,
) {
    val clipboardManager = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
    val text = clipboardManager.primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.text?.toString().orEmpty()
    val state = viewModel.uiState.value
    if (text.isBlank() || state.isLoading || state.apps.isEmpty()) {
        context.toast(YumeTxt.AccessControl.Settings.ImportFailed)
        return
    }

    val count = viewModel.importPackages(text)
    context.toast(
        if (count > 0) {
            String.format(Locale.getDefault(), YumeTxt.AccessControl.Settings.ImportSuccess, count)
        } else {
            YumeTxt.AccessControl.Settings.ImportFailed
        }
    )
}

internal fun exportAccessControlPackages(
    context: Context,
    viewModel: AccessControlViewModel,
) {
    val clipboardManager = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
    val count = viewModel.uiState.value.selectedPackages.size
    clipboardManager.setPrimaryClip(ClipData.newPlainText("packages", viewModel.exportPackages()))
    context.toast(String.format(Locale.getDefault(), YumeTxt.AccessControl.Settings.ExportSuccess, count))
}
