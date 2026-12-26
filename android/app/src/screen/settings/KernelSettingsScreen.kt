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
import androidx.compose.ui.platform.LocalContext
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
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide
import org.koin.androidx.compose.koinViewModel

@Composable
fun KernelSettingsScreen() {
    val scrollBehavior = rememberAppScrollBehavior()
    val viewModel = koinViewModel<NetworkSettingsViewModel>()
    val screen by viewModel.uiState.collectAsState()
    val context = LocalContext.current
    val labels = YumeTxt.NetworkSettings.Kernel
    var action by remember { mutableStateOf(KernelAction.Download) }
    var showSheet by remember { mutableStateOf(false) }

    AppScaffold(topBar = { TopBar(title = YumeTxt.NetworkSettings.Section.Kernel, scrollBehavior = scrollBehavior) }) {
        innerPadding ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
            topPadding = UiDp.dp8,
        ) {
            item {
                Title(labels.VersionTitle)
                AppCard {
                    GlassDropdownPreference(
                        options =
                            buildList {
                                add(GlassDropdownOption(KernelManager.BUNDLED_ALPHA_ID, labels.BundledAlpha))
                                screen.installedKernels.forEach { add(GlassDropdownOption(it.id, it.label)) }
                            },
                        selected = screen.activeKernelId,
                        title = labels.ActiveTitle,
                        onSelected = viewModel::selectKernel,
                        enabled = !screen.kernelMutating,
                    )
                }
            }
            item {
                Title(labels.RemoteTitle)
                AppCard {
                    AppSettingsItem(
                        title = labels.DownloadTitle,
                        enabled = !screen.kernelBusy,
                        behavior =
                            AppSettingsBehavior.Navigate {
                                action = KernelAction.Download
                                showSheet = true
                                viewModel.refreshKernels()
                            },
                    )
                    AppSettingsItem(
                        title = labels.UninstallTitle,
                        enabled = !screen.kernelBusy && screen.installedKernels.isNotEmpty(),
                        behavior =
                            AppSettingsBehavior.Navigate {
                                action = KernelAction.Uninstall
                                showSheet = true
                            },
                    )
                }
            }
            item { ControlChannelSection(screen.controlChannel, viewModel::onControlChannelChange) }
        }

        KernelPickerSheet(
            show = showSheet,
            action = action,
            screen = screen,
            onRefresh = viewModel::refreshKernels,
            onConfirm = { ids ->
                val requested = action
                viewModel.applyKernelAction(requested, ids) { success ->
                    if (success) {
                        showSheet = false
                    } else {
                        context.toast(if (requested == KernelAction.Download) labels.DownloadFailed else labels.UninstallFailed)
                    }
                }
            },
            onDismiss = { showSheet = false },
        )
    }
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

private val KernelItem.label: String
    get() {
        val base =
            when (id) {
                "alpha" -> "Mihomo-Alpha"
                "mate", "meta" -> "Mihomo-Meta"
                "smart" -> "Mihomo-Smart"
                "ebpf" -> "Mihomo-eBPF"
                "concord" -> "Concord"
                "clash-rs" -> "clash-rs"
                "meow", "meow-rs" -> "meow-rs"
                else -> name.ifBlank { id }
            }
        return if (commit.isNullOrBlank()) base else "$base-${commit.take(6)}"
    }

@Composable
private fun KernelPickerSheet(
    show: Boolean,
    action: KernelAction,
    screen: NetworkSettingsUiState,
    onRefresh: () -> Unit,
    onConfirm: (Set<String>) -> Unit,
    onDismiss: () -> Unit,
) {
    val labels = YumeTxt.NetworkSettings.Kernel
    val download = action == KernelAction.Download
    val rows =
        remember(action, screen.kernels, screen.installedKernels) {
            if (download) {
                screen.kernels.map { KernelItem(it.id, it.name, commit = null, sizeBytes = it.sizeBytes) }
            } else {
                screen.installedKernels
            }
        }
    var selectedIds by remember(action, rows) { mutableStateOf(emptySet<String>()) }
    val operation = screen.kernelOperation
    val failed = download && screen.kernelFetchFailed
    AppBottomSheet(
        show = show,
        title = if (download) labels.DownloadTitle else labels.UninstallTitle,
        onDismissRequest = onDismiss,
        onDismissFinished = { selectedIds = emptySet() },
        busy = screen.kernelBusy,
        busyCompact = true,
        busyText =
            when (operation) {
                KernelOperation.Fetch -> labels.Fetching
                is KernelOperation.Batch -> {
                    val verb = if (download) labels.Installing else labels.Uninstalling
                    val name = rows.firstOrNull { it.id == operation.id }?.label ?: operation.id
                    if (operation.total > 1) "$verb $name (${operation.position}/${operation.total})" else "$verb $name"
                }
                KernelOperation.Select -> labels.ActiveTitle
                null -> null
            },
        endAction = {
            AppBottomSheetConfirmAction(
                onClick = { onConfirm(selectedIds) },
                enabled = !screen.kernelBusy && !failed && selectedIds.isNotEmpty(),
                contentDescription = if (download) labels.DownloadButton else labels.UninstallButton,
            )
        },
    ) {
        if (failed) {
            EmptyState(
                scene = EmptyScene.Offline,
                title = labels.FetchFailed,
                action = {
                    GlasmioGroupedList {
                        GlasmioListRow(title = labels.RefreshTitle, showDisclosure = false, onClick = onRefresh)
                    }
                },
            )
        } else {
            if (!download) {
                val bytes = rows.sumOf { if (it.id in selectedIds) it.sizeBytes else 0L }
                AppText(
                    text = labels.Selection(selectedIds.size, ByteFormatter.format(bytes)),
                    modifier = Modifier.padding(horizontal = UiDp.dp16).padding(bottom = UiDp.dp12),
                    style = AppTheme.type.footnote1,
                    color = GlasmioTheme.colors.content,
                )
            }
            GlasmioGroupedList {
                rows.forEachIndexed { index, kernel ->
                    val active = !download && kernel.id == screen.activeKernelId
                    val checked = kernel.id in selectedIds
                    GlasmioListRow(
                        title = kernel.label,
                        detail = if (active) labels.ActiveTitle else null,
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
                        enabled = !screen.kernelBusy && !active,
                        onClick = {
                            selectedIds = if (checked) selectedIds - kernel.id else selectedIds + kernel.id
                        },
                    )
                }
            }
        }
    }
}
