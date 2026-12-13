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

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.PagerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppProgress
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.ProfileImportType
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioSegmentedControl
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.PackageCheck
import kotlinx.coroutines.launch

/** Values kept for the exit animation. Plain fields: retaining them must not invalidate composition. */
private class RetainedProgress {
    var progress: DownloadProgress? = null
    var saving = false
}

/** Keep the progress icon steady as the message changes. */
private val ImportProgressMinHeight = UiDp.dp122

@Composable
private fun DownloadProgressContent(progress: DownloadProgress) {
    Column(
        modifier = Modifier.fillMaxWidth().heightIn(min = ImportProgressMinHeight).padding(horizontal = UiDp.dp16),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(UiDp.dp12, Alignment.CenterVertically),
    ) {
        Crossfade(targetState = progress.isCompleted, animationSpec = tween(300), label = "ImportProgressIcon") {
            complete ->
            if (complete) {
                AppIcon(
                    imageVector = Lucide.PackageCheck,
                    contentDescription = null,
                    modifier = Modifier.size(UiDp.dp35),
                    tint = GlasmioTheme.colors.accent,
                )
            } else {
                AppProgress()
            }
        }
        AppText(
            text = progress.message,
            style = GlasmioTheme.textStyles.body,
            color = GlasmioTheme.colors.content,
            textAlign = TextAlign.Center,
            maxLines = 2,
            overflow = TextOverflow.Ellipsis,
        )
        AppText(
            text = progress.itemProgress.orEmpty(),
            style = GlasmioTheme.textStyles.footnote,
            color = GlasmioTheme.colors.secondaryContent,
            textAlign = TextAlign.Center,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
    }
}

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
    onDismissFinished: () -> Unit,
    show: Boolean,
    selectedImportType: ProfileImportType,
    form: ProfileAddFormState,
    hasCameraPermission: Boolean,
    showCameraPreview: Boolean,
    sheetState: GlasmioSheetState,
    downloadProgress: DownloadProgress?,
) {
    val scope = rememberCoroutineScope()
    val tab = ConfigTab.entries[pager.currentPage]
    // The host clears the progress in the same frame it closes the sheet. Keep the last busy signal and panel
    // through the exit animation, or the form fades back in (or swaps to a bare spinner) while sliding away.
    // Plain fields, not snapshot state: retaining them must not schedule another composition on every progress tick.
    val retained = remember(form.session) { RetainedProgress() }
    if (show) SideEffect {
        retained.progress = downloadProgress
        retained.saving = overrideForm.busy
    }
    val shownProgress = if (show) downloadProgress else retained.progress
    val busy = if (show) downloadProgress != null || overrideForm.busy else retained.progress != null || retained.saving
    // The header check stays visible and is only gated: an incomplete form or an in-flight page change disables it,
    // and the QR flow adds on scan, so it stays disabled there too.
    val confirm = if (tab == ConfigTab.Overrides) onSubmitOverride else actions.submit
    val confirmEnabled =
        !pager.isScrollInProgress &&
            (if (tab == ConfigTab.Overrides) overrideForm.canSubmit else selectedImportType != ProfileImportType.Qr)
    PagerFormSheet(
        show = show,
        title = YumeTxt.Override.Dialog.Create.Title,
        onDismiss = actions.dismiss,
        onDismissFinished = onDismissFinished,
        onConfirm = confirm,
        confirmEnabled = confirmEnabled,
        partiallyExpanded = true,
        sheetState = sheetState,
        busy = busy,
        // Short override saves can finish during the compact sheet's size animation.
        busyCompact = tab == ConfigTab.Subscription,
        busyContent = {
            if (shownProgress != null) {
                DownloadProgressContent(shownProgress)
            } else {
                AppProgress()
            }
        },
        tabs = {
            AnimatedVisibility(
                visible = !busy || tab == ConfigTab.Overrides,
                enter =
                    expandVertically(tween(300), expandFrom = Alignment.Top) +
                        fadeIn(tween(220)),
                exit =
                    shrinkVertically(tween(260), shrinkTowards = Alignment.Top) +
                        fadeOut(tween(180)),
            ) {
                GlasmioSegmentedControl(
                    items =
                        listOf(
                            ConfigTab.Subscription to YumeTxt.ProfilesPage.SettingsDialog.SectionSubscription,
                            ConfigTab.Overrides to YumeTxt.Override.Title,
                        ),
                    selected = tab,
                    onSelected = { next -> scope.launch { pager.animateScrollToPage(next.ordinal) } },
                    enabled = !busy && !pager.isScrollInProgress,
                    modifier = Modifier.fillMaxWidth().padding(horizontal = UiDp.dp12, vertical = UiDp.dp8),
                )
            }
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
                    onShowKey = { scope.launch { sheetState.expand() } },
                    actions = actions,
                )
            } else {
                OverrideFormContent(overrideForm)
            }
        }
    }
}
