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

package com.github.yumeyucca.yumebox.screen.settings

import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.AccessControlSortMode
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide

// :data cannot depend on YumeTxt, so persisted sort modes are localized at the app boundary.
internal val AccessControlSortMode.displayName: String
    get() =
        when (this) {
            AccessControlSortMode.PACKAGE_NAME -> YumeTxt.AccessControl.SortMode.PackageName
            AccessControlSortMode.LABEL -> YumeTxt.AccessControl.SortMode.Label
            AccessControlSortMode.INSTALL_TIME -> YumeTxt.AccessControl.SortMode.InstallTime
            AccessControlSortMode.UPDATE_TIME -> YumeTxt.AccessControl.SortMode.UpdateTime
        }

private enum class PendingSelectionAction {
    SelectAll,
    DeselectAll,
    Invert,
    ChinaApps,
    NonChinaApps,
}

/** The list's filter sheet: sort mode, display toggles, batch operations and region presets as grouped sections. */
@Composable
internal fun AccessControlFilterSheet(
    show: Boolean,
    session: Int,
    uiState: AccessControlViewModel.UiState,
    onDismiss: () -> Unit,
    onSortSelected: (AccessControlSortMode) -> Unit,
    onShowSystemAppsChange: (Boolean) -> Unit,
    onSelectedFirstChange: (Boolean) -> Unit,
    onSelectAll: () -> Unit,
    onDeselectAll: () -> Unit,
    onInvertSelection: () -> Unit,
    onSelectChinaApps: () -> Unit,
    onSelectNonChinaApps: () -> Unit,
) {
    val settings = YumeTxt.AccessControl.Settings
    var draftSort by remember(session) { mutableStateOf(uiState.sortMode) }
    var draftShowSystemApps by remember(session) { mutableStateOf(uiState.showSystemApps) }
    var draftSelectedFirst by remember(session) { mutableStateOf(uiState.selectedFirst) }
    var pendingSelectionAction by remember(session) { mutableStateOf<PendingSelectionAction?>(null) }

    PagerFormSheet(
        show = show,
        title = YumeTxt.AccessControl.Filter,
        onDismiss = onDismiss,
        onConfirm = {
            when (pendingSelectionAction) {
                PendingSelectionAction.SelectAll -> onSelectAll()
                PendingSelectionAction.DeselectAll -> onDeselectAll()
                PendingSelectionAction.Invert -> onInvertSelection()
                PendingSelectionAction.ChinaApps -> onSelectChinaApps()
                PendingSelectionAction.NonChinaApps -> onSelectNonChinaApps()
                null -> Unit
            }
            if (draftSort != uiState.sortMode) {
                onSortSelected(draftSort)
            }
            if (draftShowSystemApps != uiState.showSystemApps) {
                onShowSystemAppsChange(draftShowSystemApps)
            }
            if (draftSelectedFirst != uiState.selectedFirst) {
                onSelectedFirstChange(draftSelectedFirst)
            }
            onDismiss()
        },
        partiallyExpanded = true,
    ) {
        FormSheetSection(settings.SortMode) {
            AccessControlSortMode.entries.forEachIndexed { index, mode ->
                FilterRow(
                    title = mode.displayName,
                    selected = mode == draftSort,
                    showTopSeparator = index > 0,
                    onClick = { draftSort = mode },
                )
            }
        }
        FormSheetSection(YumeTxt.AccessControl.Display) {
            FilterRow(
                title = settings.ShowSystemApps,
                selected = draftShowSystemApps,
                showTopSeparator = false,
                onClick = { draftShowSystemApps = !draftShowSystemApps },
            )
            FilterRow(
                title = settings.SelectedFirst,
                selected = draftSelectedFirst,
                showTopSeparator = true,
                onClick = { draftSelectedFirst = !draftSelectedFirst },
            )
        }
        FormSheetSection(settings.BatchOperation) {
            FilterRow(
                title = settings.SelectAll,
                selected = pendingSelectionAction == PendingSelectionAction.SelectAll,
                showTopSeparator = false,
                onClick = { pendingSelectionAction = PendingSelectionAction.SelectAll },
            )
            FilterRow(
                title = settings.DeselectAll,
                selected = pendingSelectionAction == PendingSelectionAction.DeselectAll,
                showTopSeparator = true,
                onClick = { pendingSelectionAction = PendingSelectionAction.DeselectAll },
            )
            FilterRow(
                title = settings.Invert,
                selected = pendingSelectionAction == PendingSelectionAction.Invert,
                showTopSeparator = true,
                onClick = { pendingSelectionAction = PendingSelectionAction.Invert },
            )
        }
        FormSheetSection(settings.RegionQuickSelect) {
            FilterRow(
                title = settings.ChinaApps,
                selected = pendingSelectionAction == PendingSelectionAction.ChinaApps,
                showTopSeparator = false,
                onClick = { pendingSelectionAction = PendingSelectionAction.ChinaApps },
            )
            FilterRow(
                title = settings.OverseasApps,
                selected = pendingSelectionAction == PendingSelectionAction.NonChinaApps,
                showTopSeparator = true,
                onClick = { pendingSelectionAction = PendingSelectionAction.NonChinaApps },
            )
        }
    }
}

@Composable
private fun FilterRow(
    title: String,
    selected: Boolean,
    showTopSeparator: Boolean,
    onClick: () -> Unit,
) {
    GlasmioListRow(
        title = title,
        modifier = Modifier.semantics { this.selected = selected },
        trailing = {
            if (selected) AppIcon(Lucide.Check, contentDescription = null, modifier = Modifier.size(20.dp))
        },
        showDisclosure = false,
        showTopSeparator = showTopSeparator,
        onClick = onClick,
    )
}
