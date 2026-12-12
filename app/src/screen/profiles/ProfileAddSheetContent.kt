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

package com.github.yumeyucca.yumebox.screen.profiles

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.PagerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.input.TextFieldValue
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.ProfileImportType
import io.github.neoruaa.glasmio.ui.GlasmioSegmentedControl
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
import kotlinx.coroutines.launch

internal class ProfileAddSheetActions(
    val dismiss: () -> Unit,
    val submit: () -> Unit,
    val selectType: (ProfileImportType) -> Unit,
    val changeName: (TextFieldValue) -> Unit,
    val changeUrl: (TextFieldValue) -> Unit,
    val changeAgeSecretKey: (TextFieldValue) -> Unit,
    val pickFile: () -> Unit,
    val selectQrImage: () -> Unit,
    val qrScanned: (String) -> Unit,
)

@Composable
internal fun ProfileAddSheetContent(
    actions: ProfileAddSheetActions,
    pager: PagerState,
    overrideForm: OverrideAddForm,
    onSubmitOverride: () -> Unit,
    show: Boolean,
    phase: ProfileSheetPhase,
    selectedImportType: ProfileImportType,
    form: ProfileAddFormState,
    hasCameraPermission: Boolean,
    showCameraPreview: Boolean,
    sheetState: GlasmioSheetState,
) {
    val scope = rememberCoroutineScope()
    val tab = ConfigTab.entries[pager.currentPage]
    val busy = phase.showsProgress || overrideForm.busy
    // The header check stays visible and is only gated: an incomplete form or an in-flight page change disables it,
    // and the QR flow adds on scan, so it stays disabled there too.
    val confirm = if (tab == ConfigTab.Overrides) onSubmitOverride else actions.submit
    val confirmEnabled =
        !pager.isScrollInProgress &&
            (if (tab == ConfigTab.Overrides) overrideForm.canSubmit else selectedImportType != ProfileImportType.Qr)
    PagerFormSheet(
        show = show,
        title = YumeTxt.Override.Dialog.Create.Title,
        busy = busy,
        onDismiss = actions.dismiss,
        onConfirm = confirm,
        confirmEnabled = confirmEnabled,
        sheetState = sheetState,
        // The form stays mounted: the busy spinner is an overlay from PagerFormSheet, so starting a download or an
        // override save never swaps the body, empties the sheet or leaves it to regrow from a smaller height.
        keepContentWhileBusy = true,
        // The tab row is never swapped for another layout: the header participates in the sheet's measured
        // height, so hiding it while busy would resize the sheet too. It only greys out.
        tabs = {
            GlasmioSegmentedControl(
                items =
                    listOf(
                        ConfigTab.Subscription to YumeTxt.ProfilesPage.SettingsDialog.SectionSubscription,
                        ConfigTab.Overrides to YumeTxt.Override.Title,
                    ),
                selected = tab,
                onSelected = { next -> scope.launch { pager.animateScrollToPage(next.ordinal) } },
                enabled = !pager.isScrollInProgress && !busy,
                modifier = Modifier.fillMaxWidth().padding(horizontal = UiDp.dp12, vertical = UiDp.dp8),
            )
        },
    ) {
        val focus = LocalFocusManager.current
        LaunchedEffect(pager.isScrollInProgress) {
            if (pager.isScrollInProgress) focus.clearFocus(force = true)
        }
        HorizontalPager(
            state = pager,
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.Top,
            userScrollEnabled = !busy,
        ) { page ->
            if (page == ConfigTab.Subscription.ordinal) {
                ProfileFormContent(
                    selectedImportType = selectedImportType,
                    form = form,
                    hasCameraPermission = hasCameraPermission,
                    showCameraPreview = showCameraPreview,
                    actions = actions,
                )
            } else {
                OverrideFormContent(overrideForm)
            }
        }
    }
}
