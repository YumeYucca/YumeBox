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

@file:Suppress("DuplicatedCode", "FunctionName")

package com.github.yumeyucca.yumebox.screen.settings

import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.toggleableState
import androidx.compose.ui.state.ToggleableState
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ControlChannel
import com.github.yumeyucca.yumebox.core.util.ByteFormatter
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide
import org.koin.androidx.compose.koinViewModel

@Composable
fun KernelSettingsScreen() {
    val scrollBehavior = rememberAppScrollBehavior()
    val viewModel = koinViewModel<NetworkSettingsViewModel>()
    val screen by viewModel.uiState.collectAsState()
    var showKernelDownloadSheet by remember { mutableStateOf(false) }
    var downloadSession by remember { mutableIntStateOf(0) }

    AppScaffold(topBar = { TopBar(title = YumeTxt.NetworkSettings.Section.Kernel, scrollBehavior = scrollBehavior) }) {
        innerPadding ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
            topPadding = UiDp.dp8,
        ) {
            item {
                KernelSection(
                    screen = screen,
                    onSelectKernel = viewModel::selectKernel,
                    onUninstallKernel = viewModel::uninstallKernel,
                    onOpenKernelDownload = {
                        downloadSession++
                        showKernelDownloadSheet = true
                        viewModel.refreshKernels()
                    },
                )
            }
            item {
                ControlChannelSection(screen.controlChannel, viewModel::onControlChannelChange)
            }
        }

        KernelDownloadSheet(
            show = showKernelDownloadSheet,
            session = downloadSession,
            screen = screen,
            onRefresh = viewModel::refreshKernels,
            onDownload = { ids ->
                val session = downloadSession
                viewModel.downloadKernels(ids) { success ->
                    if (success && session == downloadSession) showKernelDownloadSheet = false
                }
            },
            onDismiss = { showKernelDownloadSheet = false },
        )
    }
}

/** Switch installed kernels, download remote builds, or remove local copies. */
@Composable
private fun KernelSection(
    screen: NetworkSettingsUiState,
    onSelectKernel: (String) -> Unit,
    onUninstallKernel: (String, (Boolean) -> Unit) -> Unit,
    onOpenKernelDownload: () -> Unit,
) {
    val labels = YumeTxt.NetworkSettings.Kernel
    Title(labels.VersionTitle)
    AppCard {
        val installed = screen.installedKernels.associateBy { it.id }
        val kernelIds = (listOf(KernelManager.BUNDLED_ALPHA_ID) + installed.keys).distinct()
        GlassDropdownPreference(
            options =
                kernelIds.map { id ->
                    GlassDropdownOption(
                        id,
                        kernelLabel(id, installed[id]?.commit, installed[id]?.name),
                    )
                },
            selected = screen.activeKernelId,
            title = labels.ActiveTitle,
            onSelected = onSelectKernel,
            enabled = !screen.kernelMutating,
        )
        AppSettingsItem(
            title = labels.DownloadTitle,
            summary = labels.DownloadSummary,
            enabled = !screen.kernelBusy,
            behavior = AppSettingsBehavior.Navigate(onOpenKernelDownload),
        )
        KernelUninstallItem(screen, onUninstallKernel) { kernel -> kernelLabel(kernel.id, kernel.commit, kernel.name) }
    }
    SectionSummary(labels.SelectionSummary)
}

@Composable
private fun ControlChannelSection(selected: ControlChannel, onSelected: (ControlChannel) -> Unit) {
    val labels = YumeTxt.NetworkSettings.Kernel
    Title(labels.ControlChannelTitle)
    AppCard {
        GlassDropdownPreference(
            options =
                ControlChannel.entries.map { channel ->
                    GlassDropdownOption(
                        value = channel,
                        label = channel.title,
                    )
                },
            selected = selected,
            title = labels.PreferredChannel,
            onSelected = onSelected,
        )
    }
    SectionSummary(labels.SectionSummary)
}

private val ControlChannel.title: String
    get() =
        when (this) {
            ControlChannel.IpcFirst -> YumeTxt.NetworkSettings.Kernel.ControlChannelIpcFirst
            ControlChannel.Http -> YumeTxt.NetworkSettings.Kernel.ControlChannelHttp
        }

private fun kernelLabel(id: String, commit: String? = null, name: String? = null): String {
    val label =
        when (id) {
            KernelManager.BUNDLED_ALPHA_ID -> YumeTxt.NetworkSettings.Kernel.BundledAlpha
            "alpha" -> "Mihomo-Alpha"
            "mate", "meta" -> "Mihomo-Meta"
            "smart" -> "Mihomo-Smart"
            "ebpf" -> "Mihomo-eBPF"
            "concord" -> "Concord"
            "clash-rs" -> "clash-rs"
            "meow", "meow-rs" -> "meow-rs"
            else -> name?.takeIf(String::isNotBlank) ?: id
        }
    return if (id == KernelManager.BUNDLED_ALPHA_ID || commit == null) {
        label
    } else {
        "$label-${commit.take(6)}"
    }
}

@Composable
private fun KernelDownloadSheet(
    show: Boolean,
    session: Int,
    screen: NetworkSettingsUiState,
    onRefresh: () -> Unit,
    onDownload: (Set<String>) -> Unit,
    onDismiss: () -> Unit,
) {
    val sheetState = rememberGlasmioSheetState()
    val labels = YumeTxt.NetworkSettings.Kernel
    val rows = screen.kernels
    val failure = screen.kernelFailure
    var lastOperation by remember(session) { mutableStateOf<KernelOperation?>(null) }
    if (show) SideEffect { lastOperation = screen.kernelOperation }
    val operation = if (show) screen.kernelOperation else lastOperation
    val busy = operation != null
    var selectedIds by
        remember(session, rows) {
            mutableStateOf<Set<String>>(rows.mapTo(mutableSetOf()) { it.id })
        }
    AppBottomSheet(
        show = show,
        title = labels.DownloadTitle,
        sheetState = sheetState,
        onDismissRequest = onDismiss,
        busy = busy,
        busyCompact = true,
        busyText =
            when (operation) {
                KernelOperation.Fetch -> labels.Fetching
                is KernelOperation.Install ->
                    "${labels.Installing} ${kernelLabel(operation.id)} (${operation.position}/${operation.total})"
                KernelOperation.Select -> labels.ActiveTitle
                null -> null
            },
        endAction = {
            AppBottomSheetConfirmAction(
                onClick = { onDownload(selectedIds) },
                enabled = !busy && failure == null && rows.isNotEmpty() && selectedIds.isNotEmpty(),
                contentDescription = labels.DownloadButton,
            )
        },
    ) {
        when {
            failure != null || rows.isEmpty() -> {
                val downloadFailed = failure == KernelFailure.Download
                EmptyState(
                    scene = if (failure == null) EmptyScene.Inbox else EmptyScene.Offline,
                    title =
                        when (failure) {
                            KernelFailure.Fetch -> labels.FetchFailed
                            KernelFailure.Download -> labels.DownloadFailed
                            null -> labels.DownloadTitle
                        },
                    action = {
                        GlasmioGroupedList {
                            GlasmioListRow(
                                title = if (downloadFailed) labels.DownloadButton else labels.RefreshTitle,
                                showDisclosure = false,
                                onClick = {
                                    if (downloadFailed) onDownload(selectedIds) else onRefresh()
                                },
                            )
                        }
                    },
                )
            }
            else -> {
                val bytes = rows.sumOf { if (it.id in selectedIds) it.sizeBytes else 0L }
                AppText(
                    text = labels.DownloadSelection(selectedIds.size, ByteFormatter.format(bytes)),
                    modifier = Modifier.padding(horizontal = UiDp.dp16).padding(bottom = UiDp.dp12),
                    style = AppTheme.type.footnote1,
                    color = GlasmioTheme.colors.content,
                )
                GlasmioGroupedList {
                    rows.forEachIndexed { index, kernel ->
                        val installedName = screen.installedKernels.firstOrNull { it.id == kernel.id }?.name
                        val checked = kernel.id in selectedIds
                        GlasmioListRow(
                            title = kernelLabel(kernel.id, kernel.commit, kernel.name.ifBlank { installedName }),
                            detail = ByteFormatter.format(kernel.sizeBytes),
                            modifier =
                                Modifier.semantics {
                                    role = Role.Checkbox
                                    toggleableState = if (checked) ToggleableState.On else ToggleableState.Off
                                },
                            trailing = {
                                if (checked) {
                                    AppIcon(
                                        Lucide.Check,
                                        contentDescription = null,
                                        modifier = Modifier.size(UiDp.dp20),
                                        tint = GlasmioTheme.colors.content,
                                    )
                                }
                            },
                            showDisclosure = false,
                            showTopSeparator = index > 0,
                            enabled = !busy,
                            onClick = {
                                selectedIds = if (checked) selectedIds - kernel.id else selectedIds + kernel.id
                            },
                        )
                    }
                }
            }
        }
    }
}
