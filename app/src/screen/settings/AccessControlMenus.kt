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
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import com.github.yumeyucca.yumebox.common.util.toast
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.AccessControlSortMode
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import java.util.Locale

// :data cannot depend on YumeTxt, so persisted sort modes are localized at the app boundary.
private val AccessControlSortMode.displayName: String
    get() =
        when (this) {
            AccessControlSortMode.PACKAGE_NAME -> YumeTxt.AccessControl.SortMode.PackageName
            AccessControlSortMode.LABEL -> YumeTxt.AccessControl.SortMode.Label
            AccessControlSortMode.INSTALL_TIME -> YumeTxt.AccessControl.SortMode.InstallTime
            AccessControlSortMode.UPDATE_TIME -> YumeTxt.AccessControl.SortMode.UpdateTime
        }

internal data class AccessControlMenuActions(
    val onShowSystemAppsChange: (Boolean) -> Unit,
    val onSelectedFirstChange: (Boolean) -> Unit,
    val onSelectAll: () -> Unit,
    val onDeselectAll: () -> Unit,
    val onInvertSelection: () -> Unit,
    val onSelectChinaApps: () -> Unit,
    val onSelectNonChinaApps: () -> Unit,
)

/**
 * Batch operations, with the region presets as the one cascading page Miuix's menu can hold.
 *
 * Rows are [AppMenuItem]s, so a row's `children` is what makes the menu open a page over itself;
 * [AppIconDropdownMenu] owns that page, its back row and its motion.
 */
@Composable
internal fun BoxScope.AccessControlOperationsMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    anchor: AppPopupAnchor,
    anchorContent: @Composable () -> Unit,
    uiState: AccessControlViewModel.UiState,
    actions: AccessControlMenuActions,
) {
    val settings = YumeTxt.AccessControl.Settings
    val entries =
        remember(uiState.showSystemApps, uiState.selectedFirst, actions, onDismiss) {
            val run: (() -> Unit) -> () -> Unit = { action ->
                {
                    action()
                    onDismiss()
                }
            }
            listOf(
                AppDropdownEntry(
                    items =
                        listOf(
                            AppMenuItem(
                                text = settings.ShowSystemApps,
                                selected = uiState.showSystemApps,
                                onClick = run { actions.onShowSystemAppsChange(!uiState.showSystemApps) },
                            ),
                            AppMenuItem(
                                text = settings.SelectedFirst,
                                selected = uiState.selectedFirst,
                                onClick = run { actions.onSelectedFirstChange(!uiState.selectedFirst) },
                            ),
                            AppMenuItem(
                                text = settings.BatchOperation,
                                children =
                                    listOf(
                                        AppMenuItem(
                                            text = settings.SelectAll,
                                            onClick = run(actions.onSelectAll),
                                        ),
                                        AppMenuItem(
                                            text = settings.DeselectAll,
                                            onClick = run(actions.onDeselectAll),
                                        ),
                                        AppMenuItem(
                                            text = settings.Invert,
                                            onClick = run(actions.onInvertSelection),
                                        ),
                                    ),
                            ),
                            AppMenuItem(
                                text = settings.RegionQuickSelect,
                                children =
                                    listOf(
                                        AppMenuItem(
                                            text = settings.ChinaApps,
                                            onClick = run(actions.onSelectChinaApps),
                                        ),
                                        AppMenuItem(
                                            text = settings.OverseasApps,
                                            onClick = run(actions.onSelectNonChinaApps),
                                        ),
                                    ),
                            ),
                        )
                )
            )
        }
    AppIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = anchor,
        anchorContent = anchorContent,
        entries = entries,
        backdrop = glassSurfaceBackdrop(),
    )
}

@Composable
internal fun BoxScope.AccessControlSortMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    sortMode: AccessControlSortMode,
    onSortSelected: (AccessControlSortMode) -> Unit,
    anchor: AppPopupAnchor,
    anchorContent: @Composable () -> Unit,
) {
    val entries =
        remember(sortMode, onSortSelected, onDismiss) {
            listOf(
                AppDropdownEntry(
                    items =
                        AccessControlSortMode.entries.map { mode ->
                            AppMenuItem(
                                text = mode.displayName,
                                selected = mode == sortMode,
                                onClick = {
                                    onSortSelected(mode)
                                    onDismiss()
                                },
                            )
                        }
                )
            )
        }
    AppIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = anchor,
        anchorContent = anchorContent,
        entries = entries,
        backdrop = glassSurfaceBackdrop(),
    )
}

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
