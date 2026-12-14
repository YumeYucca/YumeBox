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

package com.github.yumeyucca.yumebox.update

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.util.ByteFormatter
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheet
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheetConfirmAction
import com.github.yumeyucca.yumebox.presentation.component.EmptyScene
import com.github.yumeyucca.yumebox.presentation.component.EmptyState
import com.github.yumeyucca.yumebox.presentation.component.markdown.MarkdownContent
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow

@Composable
internal fun AppUpdateSheet(
    show: Boolean,
    state: AppUpdateUiState,
    onDownload: () -> Unit,
    onDismiss: () -> Unit,
) {
    // Starting the installer clears the update. Keep the compact panel until the sheet finishes sliding out.
    val visible = show && (state.update != null || state.isLoading)
    var lastVisible by remember { mutableStateOf<AppUpdateUiState?>(null) }
    if (visible) SideEffect { lastVisible = state }
    val presented = if (visible) state else lastVisible ?: return
    val update = presented.update
    val fetching = update == null && presented.isLoading
    val download = presented.downloadState as? AppUpdateDownloadState.Downloading
    val failure = presented.downloadError
    val labels = YumeTxt.Home.Update
    AppBottomSheet(
        show = visible,
        title = labels.Title,
        onDismissRequest = onDismiss,
        onDismissFinished = { lastVisible = null },
        busy = download != null || fetching,
        busyCompact = true,
        busyText =
            download?.let { progress ->
                val downloading = YumeTxt.ProfilesPage.Progress.Downloading
                progress.percent?.let { "$downloading $it%" } ?: downloading
            },
        endAction = {
            AppBottomSheetConfirmAction(
                onClick = onDownload,
                enabled = visible && download == null && !fetching && failure == null,
                contentDescription = labels.Action,
            )
        },
    ) {
        if (fetching) {
            // The compact busy panel is the whole sheet while the manifest is on the wire.
        } else if (failure != null) {
            EmptyState(
                scene = EmptyScene.Offline,
                title = failure,
                action = {
                    GlasmioGroupedList {
                        GlasmioListRow(title = labels.Action, showDisclosure = false, onClick = onDownload)
                    }
                },
            )
        } else if (update != null) {
            GlasmioGroupedList {
                GlasmioListRow(
                    title = update.versionName,
                    detail = if (update.sizeBytes > 0) ByteFormatter.format(update.sizeBytes) else null,
                    showTopSeparator = false,
                )
                val notes = update.notes.ifBlank { labels.NoNotes }
                var heightPx by remember(notes) { mutableIntStateOf(0) }
                val height =
                    with(LocalDensity.current) {
                        if (heightPx > 0) heightPx.toDp().coerceAtMost(UiDp.dp320) else UiDp.dp56
                    }
                MarkdownContent(
                    content = notes,
                    modifier =
                        Modifier.fillMaxWidth()
                            .padding(horizontal = UiDp.dp16)
                            .padding(bottom = UiDp.dp16)
                            .height(height),
                    onContentHeight = { heightPx = it },
                )
            }
        }
    }
}
