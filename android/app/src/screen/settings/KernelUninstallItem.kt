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

import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheet
import com.github.yumeyucca.yumebox.presentation.component.AppConfirmDialog
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsBehavior
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsItem
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow

@Composable
internal fun KernelUninstallItem(
    screen: NetworkSettingsUiState,
    onUninstall: (String, (Boolean) -> Unit) -> Unit,
    label: (InstalledKernelUi) -> String,
) {
    val labels = YumeTxt.NetworkSettings.Kernel
    val context = LocalContext.current
    val installed = screen.installedKernels.filterNot { it.id == KernelManager.BUNDLED_ALPHA_ID }
    var show by remember { mutableStateOf(false) }
    var target by remember { mutableStateOf<InstalledKernelUi?>(null) }
    var confirming by remember { mutableStateOf(false) }

    AppSettingsItem(
        title = labels.UninstallTitle,
        summary = if (installed.isEmpty()) labels.NoDownloads else labels.UninstallSummary,
        enabled = !screen.kernelBusy && installed.any { it.id != screen.activeKernelId },
        behavior = AppSettingsBehavior.Navigate { show = true },
    )
    AppBottomSheet(
        show = show,
        title = labels.UninstallTitle,
        onDismissRequest = { show = false },
        dismissible = !screen.uninstalling,
    ) {
        GlasmioGroupedList {
            installed.forEachIndexed { index, kernel ->
                val active = kernel.id == screen.activeKernelId
                GlasmioListRow(
                    title = label(kernel),
                    detail = if (active) labels.ActiveTitle else null,
                    showDisclosure = false,
                    showTopSeparator = index > 0,
                    enabled = !active && !screen.kernelBusy,
                    onClick = {
                        target = kernel
                        confirming = true
                    },
                )
            }
        }
    }
    target?.let { kernel ->
        AppConfirmDialog(
            show = confirming,
            title = labels.UninstallTitle,
            message = labels.UninstallConfirm(label(kernel)),
            confirmText = labels.UninstallButton,
            onDismissRequest = { confirming = false },
            onConfirm = {
                confirming = false
                onUninstall(kernel.id) { success ->
                    if (!success) context.toast(labels.UninstallFailed)
                    if (success && installed.none { it.id != kernel.id && it.id != screen.activeKernelId }) {
                        show = false
                    }
                }
            },
        )
    }
}
