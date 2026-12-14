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

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.toggleableState
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide
import org.koin.androidx.compose.koinViewModel

/**
 * Network settings entry point. Top: a "run mode" dropdown row listing VpnService, Tun and eBPF. `VpnService` is always
 * selectable; Tun needs root and eBPF needs root plus an eBPF-capable kernel, and an unavailable mode is greyed out in
 * the list instead of being hidden. Below: advanced options (service config + disable-overrides) and the kernel
 * section: the installed-kernel picker is the same dropdown as the run mode, and the remote-kernel list is a checkmark
 * sheet in the notification-settings style.
 */
@Composable
fun NetworkSettingsScreen(navigator: Navigator) {
    val scrollBehavior = rememberAppScrollBehavior()
    val viewModel = koinViewModel<NetworkSettingsViewModel>()
    val screen by viewModel.uiState.collectAsState()
    val disableAllOverride = screen.disableAllOverride
    val runMode = screen.runMode
    // Root modes are only selectable when root is granted; otherwise their list entries are
    // greyed out.
    val rootAvailable = screen.rootAvailable
    val ebpfAvailable = screen.ebpfAvailable
    var showKernelDownloadSheet by remember { mutableStateOf(false) }
    var downloadSession by remember { mutableIntStateOf(0) }

    AppScaffold(topBar = { TopBar(title = YumeTxt.NetworkSettings.Title, scrollBehavior = scrollBehavior) }) {
        innerPadding ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
        ) {
            item {
                RunModeSection(
                    viewModel = viewModel,
                    runMode = runMode,
                    rootAvailable = rootAvailable,
                    ebpfAvailable = ebpfAvailable,
                )
            }
            item {
                AdvancedOptionsSection(
                    viewModel = viewModel,
                    runMode = runMode,
                    disableAllOverride = disableAllOverride,
                    navigator = navigator,
                )
            }
            item {
                KernelSection(
                    screen = screen,
                    onSelectKernel = viewModel::selectKernel,
                    onOpenKernelDownload = {
                        downloadSession++
                        showKernelDownloadSheet = true
                        viewModel.refreshKernels()
                    },
                )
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

/** The run-mode dropdown and the note explaining what each mode needs. */
@Composable
private fun RunModeSection(
    viewModel: NetworkSettingsViewModel,
    runMode: RunMode,
    rootAvailable: Boolean,
    ebpfAvailable: Boolean,
) {
    Title(YumeTxt.NetworkSettings.RunMode.SectionTitle)
    AppCard {
        // Every mode stays listed; a mode missing root or an eBPF-capable kernel is
        // greyed out instead of hidden.
        GlassDropdownPreference(
            options =
                RunMode.entries.map { mode ->
                    GlassDropdownOption(
                        value = mode,
                        label = mode.title,
                        enabled =
                            when (mode) {
                                RunMode.VpnService -> true
                                RunMode.Tun -> rootAvailable
                                RunMode.Ebpf -> rootAvailable && ebpfAvailable
                            },
                    )
                },
            selected = runMode,
            title = YumeTxt.NetworkSettings.RunMode.CurrentTitle,
            onSelected = viewModel::onRunModeChange,
        )
    }
    // One short note supplementing the row above: what each mode needs.
    SectionSummary(YumeTxt.NetworkSettings.RunMode.Notice)
}

/** Advanced options: the per-mode service config page and the disable-overrides switch. */
@Composable
private fun AdvancedOptionsSection(
    viewModel: NetworkSettingsViewModel,
    runMode: RunMode,
    disableAllOverride: Boolean,
    navigator: Navigator,
) {
    Title(YumeTxt.NetworkSettings.Section.Advanced)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.NetworkSettings.Section.VpnOptions,
            enabled = runMode != RunMode.Ebpf,
            // Each mode's service config lives behind its own page.
            behavior =
                AppSettingsBehavior.Navigate {
                    when (runMode) {
                        RunMode.VpnService -> navigator.push(Route.VpnServiceOptions)
                        RunMode.Tun -> navigator.push(Route.TunServiceOptions)
                        RunMode.Ebpf -> Unit
                    }
                },
        )
    }
    SectionSummary(YumeTxt.NetworkSettings.Advanced.ServiceOptionsSummary)

    AppCard {
        AppSettingsItem(
            title = YumeTxt.NetworkSettings.Advanced.DisableOverrideTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = disableAllOverride,
                    onCheckedChange = viewModel::onDisableAllOverrideChange,
                ),
        )
    }
    SectionSummary(YumeTxt.NetworkSettings.Advanced.DisableOverrideSummary)
}

/** Installed-kernel dropdown plus the row that opens the remote-kernel sheet. */
@Composable
private fun KernelSection(
    screen: NetworkSettingsUiState,
    onSelectKernel: (String) -> Unit,
    onOpenKernelDownload: () -> Unit,
) {
    Title(YumeTxt.NetworkSettings.Section.Kernel)
    AppCard {
        // Installed kernels come from the view model, which reads them off the main
        // thread; probing them here would run an ELF scan per candidate per frame.
        val installed = screen.installedKernels.associateBy { it.id }
        val kernelIds = (listOf(KernelManager.BUNDLED_ALPHA_ID) + installed.keys).distinct()
        // Same dropdown control as the run-mode row above.
        GlassDropdownPreference(
            options =
                kernelIds.map { id ->
                    GlassDropdownOption(
                        id,
                        kernelLabel(id, installed[id]?.commit, installed[id]?.name),
                    )
                },
            selected = screen.activeKernelId,
            title = YumeTxt.NetworkSettings.Kernel.ActiveTitle,
            onSelected = onSelectKernel,
            enabled = !screen.kernelMutating,
        )
        AppSettingsItem(
            title = YumeTxt.NetworkSettings.Kernel.RefreshTitle,
            summary = null,
            behavior = AppSettingsBehavior.Navigate(onOpenKernelDownload),
        )
    }
    SectionSummary(YumeTxt.NetworkSettings.Kernel.SectionSummary)
}

/** Label of a run mode inside the mode dropdown. */
private val RunMode.title: String
    get() =
        when (this) {
            RunMode.VpnService -> YumeTxt.NetworkSettings.RunMode.VpnServiceTitle
            RunMode.Tun -> YumeTxt.NetworkSettings.RunMode.TunTitle
            RunMode.Ebpf -> YumeTxt.NetworkSettings.RunMode.EbpfTitle
        }

private fun kernelLabel(id: String, commit: String? = null, name: String? = null): String {
    val label =
        when (id) {
            KernelManager.BUNDLED_ALPHA_ID -> YumeTxt.NetworkSettings.Kernel.BundledAlpha
            "alpha" -> "Alpha"
            "mate" -> "Mate"
            "meta" -> "Meta"
            "smart" -> "Smart"
            "ebpf" -> "eBPF"
            else -> name ?: id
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
    // The view model owns the only busy signal: a fetch or install collapses the body, then the
    // list grows back with
    // the same size animation. Re-opening never re-enters the busy state on its own.
    val rows = screen.kernels
    val failure = screen.kernelFailure
    // Keep the last operation through the exit animation: a successful install clears it in the
    // same frame the sheet
    // hides, and without this the collapsing panel would swap to the list while sliding away.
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
        title = YumeTxt.NetworkSettings.Kernel.DownloadTitle,
        sheetState = sheetState,
        onDismissRequest = onDismiss,
        busy = busy,
        busyCompact = true,
        busyText =
            when (operation) {
                KernelOperation.Fetch -> YumeTxt.NetworkSettings.Kernel.Fetching
                is KernelOperation.Install -> YumeTxt.NetworkSettings.Kernel.Installing
                KernelOperation.Select -> YumeTxt.NetworkSettings.Kernel.ActiveTitle
                null -> null
            },
        endAction = {
            // The confirmation stays a checkmark in every state; only its enabled state changes.
            AppBottomSheetConfirmAction(
                onClick = { onDownload(selectedIds) },
                enabled = !busy && failure == null && rows.isNotEmpty() && selectedIds.isNotEmpty(),
                contentDescription = YumeTxt.NetworkSettings.Kernel.DownloadButton,
            )
        },
    ) {
        when {
            failure != null || rows.isEmpty() -> {
                val downloadFailed = failure == KernelFailure.Download
                val labels = YumeTxt.NetworkSettings.Kernel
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
            else ->
                GlasmioGroupedList {
                    rows.forEachIndexed { index, kernel ->
                        val installedName = screen.installedKernels.firstOrNull { it.id == kernel.id }?.name
                        val checked = kernel.id in selectedIds
                        GlasmioListRow(
                            title = kernelLabel(kernel.id, kernel.commit, installedName),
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
                                        modifier = Modifier.size(20.dp),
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
