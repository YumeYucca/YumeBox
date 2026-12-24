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
import androidx.compose.animation.core.animateIntAsState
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
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.layout.layout
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.constrainHeight
import androidx.compose.ui.util.lerp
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
    val retained = remember(form.session) { RetainedProgress() }
    if (show)
        SideEffect {
            retained.progress = downloadProgress
            retained.saving = overrideForm.busy
        }
    val shownProgress = if (show) downloadProgress else retained.progress
    val busy = if (show) downloadProgress != null || overrideForm.busy else retained.progress != null || retained.saving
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
        partiallyExpanded = false,
        sheetState = sheetState,
        busy = busy,
        busyCompact = true,
        busyContent = {
            if (shownProgress != null) {
                DownloadProgressContent(shownProgress)
            } else {
                AppProgress()
            }
        },
        tabs = {
            AnimatedVisibility(
                visible = !busy,
                enter = expandVertically(tween(300), expandFrom = Alignment.Top) + fadeIn(tween(220)),
                exit = shrinkVertically(tween(260), shrinkTowards = Alignment.Top) + fadeOut(tween(180)),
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
        ConfigFormPager(pager, enabled = !busy) { page ->
            if (page == ConfigTab.Subscription) {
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

@Composable
private fun ConfigFormPager(pager: PagerState, enabled: Boolean, content: @Composable (ConfigTab) -> Unit) {
    val heights = remember(pager) { Array(ConfigTab.entries.size) { mutableIntStateOf(0) } }
    val progress = (pager.currentPage + pager.currentPageOffsetFraction).coerceIn(0f, 1f)
    val targetHeight =
        lerp(
            heights[ConfigTab.Subscription.ordinal].intValue,
            heights[ConfigTab.Overrides.ordinal].intValue,
            progress,
        )
    val animatedHeight = animateIntAsState(targetHeight, tween(260), label = "profile_config_height")
    HorizontalPager(
        state = pager,
        // The pager reports the tallest measured page. Keep both forms measured and follow the swipe instead.
        beyondViewportPageCount = 1,
        modifier =
            Modifier.fillMaxWidth().clipToBounds().layout { measurable, constraints ->
                val placeable = measurable.measure(constraints)
                layout(placeable.width, constraints.constrainHeight(animatedHeight.value)) { placeable.place(0, 0) }
            },
        verticalAlignment = Alignment.Top,
        userScrollEnabled = enabled,
    ) { page ->
        Box(Modifier.onSizeChanged { heights[page].intValue = it.height }) { content(ConfigTab.entries[page]) }
    }
}
