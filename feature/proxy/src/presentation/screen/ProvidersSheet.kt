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

package com.github.yumeyucca.yumebox.presentation.screen

import android.widget.Toast
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.DpSize
import com.github.yumeyucca.yumebox.common.util.toast
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Provider
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheet
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheetIconAction
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProvidersViewModel
import io.github.neoruaa.glasmio.ui.GlasmioSegmentedControl
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import io.github.yumeyucca.lucide.CloudDownload
import io.github.yumeyucca.lucide.Lucide
import org.koin.androidx.compose.koinViewModel

/**
 * External proxy and rule providers, presented over the proxy page at the medium detent so the list can be dragged up
 * to full height. The sheet header keeps refresh and update-all; provider rows carry their own update and upload.
 */
@Composable
fun ProvidersSheet(show: Boolean, onDismiss: () -> Unit) {
    val viewModel: ProvidersViewModel = koinViewModel()
    val providers by viewModel.providers.collectAsState()
    val uiState by viewModel.uiState.collectAsState()
    val isRunning by viewModel.isRunning.collectAsState()
    val listState = rememberLazyListState()
    val context = LocalContext.current
    // One load per open, and one more if the runtime starts while the sheet is already up. Keeping it here, not in
    // the body, means the body remounting after the first load cannot fire a second query.
    LaunchedEffect(show, isRunning) {
        if (show && isRunning) viewModel.refreshProviders()
    }
    // Consume operation feedback here, not in the sheet body: the body leaves the composition when the sheet closes.
    LaunchedEffect(uiState.message) {
        uiState.message?.let {
            context.toast(it)
            viewModel.clearMessage()
        }
    }
    LaunchedEffect(uiState.error) {
        uiState.error?.let {
            context.toast(it, Toast.LENGTH_LONG)
            viewModel.clearError()
        }
    }

    val sections = rememberProviderSections(if (isRunning) providers else emptyList())
    val showTabs = sections.size >= 2
    var selectedSectionIndex by rememberSaveable { mutableStateOf(0) }
    val activeSectionIndex =
        if (showTabs) selectedSectionIndex.coerceIn(0, sections.lastIndex) else 0
    // A refresh can drop a section; keep the stored index inside the list instead of leaving a value that only looks
    // right while it is being read.
    LaunchedEffect(sections.size, activeSectionIndex) {
        if (selectedSectionIndex != activeSectionIndex) {
            selectedSectionIndex = activeSectionIndex
        }
    }

    val hasHttpProviders = remember(providers) { providers.any { it.vehicleType == Provider.VehicleType.HTTP } }
    val canUpdateAll = isRunning && hasHttpProviders && !uiState.isUpdatingAll && !uiState.isLoading
    // The segmented control keys off the item list; rebuilding it per recomposition invalidates that state.
    val tabItems = remember(sections) { sections.mapIndexed { index, section -> index to section.title } }
    // Same placeholder as the kernel download sheet: with nothing to show yet, the body is the progress panel,
    // never a momentarily empty list.
    val busy = isRunning && !uiState.hasLoaded

    AppBottomSheet(
        show = show,
        title = YumeTxt.Providers.Title,
        onDismissRequest = onDismiss,
        sheetState = rememberGlasmioSheetState(skipPartiallyExpanded = false),
        insideMargin = DpSize.Zero,
        scrollable = false,
        busy = busy,
        busyText = if (busy) YumeTxt.Providers.Loading else null,
        endAction = {
            AppBottomSheetIconAction(
                icon = Lucide.CloudDownload,
                contentDescription = YumeTxt.Providers.Action.UpdateAll,
                onClick = viewModel::updateAllProviders,
                enabled = canUpdateAll,
            )
        },
        tabs = {
            if (showTabs) {
                GlasmioSegmentedControl(
                    items = tabItems,
                    selected = activeSectionIndex,
                    onSelected = { selectedSectionIndex = it },
                    modifier = Modifier.fillMaxWidth().padding(horizontal = UiDp.dp12, vertical = UiDp.dp8),
                )
            }
        },
    ) {
        ProvidersContent(
            viewModel = viewModel,
            sections = sections,
            activeSectionIndex = activeSectionIndex,
            contentPadding = PaddingValues(UiDp.dp12),
            listState = listState,
        )
    }
}
