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

import android.widget.Toast
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.toggleableState
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.common.util.toast
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.RunMode
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide
import org.koin.androidx.compose.koinViewModel
import top.yukonga.miuix.kmp.basic.InfiniteProgressIndicator
import top.yukonga.miuix.kmp.theme.MiuixTheme

/**
 * Network settings entry point. Top: a "run mode" dropdown row listing VpnService, Tun and eBPF. `VpnService` is
 * always selectable; Tun needs root and eBPF needs root plus an eBPF-capable kernel, and an unavailable mode is greyed
 * out in the list instead of being hidden. Below: advanced options (service config + disable-overrides) and the kernel
 * section, whose picker and remote-kernel lists are checkmark sheets in the notification-settings style.
 */
@Composable
fun NetworkSettingsScreen(navigator: Navigator) {
    val scrollBehavior = rememberAppScrollBehavior()
    val viewModel = koinViewModel<NetworkSettingsViewModel>()
    val screen by viewModel.networkScreenState.collectAsState()
    val disableAllOverride = screen.disableAllOverride
    val runMode = screen.runMode
    // Root modes are only selectable when root is granted; otherwise their list entries are
    // greyed out.
    val rootAvailable = screen.rootAvailable
    val ebpfAvailable = screen.ebpfAvailable
    var showKernelSheet by remember { mutableStateOf(false) }
    var showKernelDownloadSheet by remember { mutableStateOf(false) }
    // The kernel fetch swaps the busy spinner for the list, which the sheet would otherwise resize mid-gesture.
    // One state for both presentations, showing at the large detent, so the swap never moves the sheet: the sheet
    // either stays put behind the spinner or closes in a single motion.
    val kernelDownloadSheetState = rememberGlasmioSheetState(skipPartiallyExpanded = true)
    val context = LocalContext.current
    LaunchedEffect(viewModel) {
        viewModel.kernelOperationError.collect { context.toast(it, Toast.LENGTH_LONG) }
    }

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
                    onOpenKernelPicker = { showKernelSheet = true },
                    onOpenKernelDownload = { showKernelDownloadSheet = true },
                )
            }
        }

        KernelSelectionSheet(
            show = showKernelSheet,
            screen = screen,
            onSelected = viewModel::selectKernel,
            onDismiss = { showKernelSheet = false },
        )

        KernelDownloadSheet(
            show = showKernelDownloadSheet,
            screen = screen,
            onRefresh = viewModel::refreshKernels,
            onDownload = { ids ->
                viewModel.downloadKernels(ids) { success -> if (success) showKernelDownloadSheet = false }
            },
            onDismiss = { showKernelDownloadSheet = false },
            sheetState = kernelDownloadSheetState,
        )
    }
}

// The last index the download sheet listed. The sheet keeps it across openings, so a re-fetch (and a refresh before
// a download) spins over the known rows instead of collapsing the sheet to a spinner, and a success can close it
// from a layout that never changed.
private var lastKernels: List<KernelManager.Kernel> = emptyList()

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

/** Installed-kernel picker row plus the row that opens the remote-kernel sheet. */
@Composable
private fun KernelSection(
    screen: NetworkSettingsViewModel.NetworkSettingsScreenState,
    onOpenKernelPicker: () -> Unit,
    onOpenKernelDownload: () -> Unit,
) {
    Title(YumeTxt.NetworkSettings.Section.Kernel)
    AppCard {
        // Installed kernels come from the view model, which reads them off the main
        // thread; probing them here would run an ELF scan per candidate per frame.
        val installed = screen.installedKernels.associateBy { it.id }
        val active = installed[screen.activeKernelId]
        AppSettingsItem(
            title = YumeTxt.NetworkSettings.Kernel.ActiveTitle,
            summary = null,
            behavior = AppSettingsBehavior.Navigate(onOpenKernelPicker),
            endActions = {
                AppText(
                    text = kernelLabel(screen.activeKernelId, active?.commit, active?.name),
                    style = AppTheme.type.body2,
                    color = MiuixTheme.colorScheme.onSurfaceVariantActions,
                    maxLines = 1,
                )
            },
            enabled = !screen.kernelBusy,
        )
        AppSettingsItem(
            title = YumeTxt.NetworkSettings.Kernel.RefreshTitle,
            summary = null,
            behavior = AppSettingsBehavior.Navigate(onOpenKernelDownload),
        )
    }
    SectionSummary(YumeTxt.NetworkSettings.Kernel.SectionSummary)
}

/**
 * Installed kernels as the notification-settings skeleton: a grouped list whose active row carries the check icon.
 * Picking applies immediately and dismisses the sheet, so there is no confirm action.
 */
@Composable
private fun KernelSelectionSheet(
    show: Boolean,
    screen: NetworkSettingsViewModel.NetworkSettingsScreenState,
    onSelected: (String) -> Unit,
    onDismiss: () -> Unit,
) {
    // Installed kernels come from the view model, which reads them off the main
    // thread; probing them here would run an ELF scan per candidate per frame.
    val installed = screen.installedKernels.associateBy { it.id }
    val kernelIds = (listOf(KernelManager.BUNDLED_ALPHA_ID) + installed.keys).distinct()
    AppBottomSheet(
        show = show,
        title = YumeTxt.NetworkSettings.Kernel.ActiveTitle,
        onDismissRequest = onDismiss,
    ) {
        GlasmioGroupedList {
            kernelIds.forEachIndexed { index, id ->
                val selected = id == screen.activeKernelId
                GlasmioListRow(
                    title = kernelLabel(id, installed[id]?.commit, installed[id]?.name),
                    modifier =
                        Modifier.semantics {
                            role = Role.RadioButton
                            this.selected = selected
                        },
                    trailing = {
                        if (selected) {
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
                    onClick = {
                        if (!selected) onSelected(id)
                        onDismiss()
                    },
                )
            }
        }
    }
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

/**
 * Remote kernels as the notification-settings skeleton: the sheet header's check confirms the download, and every row
 * toggles with a leading checkmark. While the index or a download is busy the spinner covers the last listed rows,
 * so a round-trip never empties the sheet: it only ever closes from a layout the user already saw. Tapping a row
 * during the download queues the next download in its place.
 */
@Composable
private fun KernelDownloadSheet(
    show: Boolean,
    screen: NetworkSettingsViewModel.NetworkSettingsScreenState,
    onRefresh: () -> Unit,
    onDownload: (Set<String>) -> Unit,
    onDismiss: () -> Unit,
    sheetState: GlasmioSheetState,
) {
    // Last index this sheet listed: retained while closed, so the spinner of a later fetch or download reads as an
    // overlay on rows the user already saw rather than as a list that empties and regrows.
    var listedKernels by remember { mutableStateOf(lastKernels) }
    LaunchedEffect(screen.kernels) {
        if (screen.kernels.isNotEmpty()) {
            listedKernels = screen.kernels
            lastKernels = screen.kernels
        }
    }
    var selectedIds by remember(show) { mutableStateOf<Set<String>>(emptySet()) }
    var initialized by remember(show) { mutableStateOf(false) }
    val toggleSelection: (String) -> Unit = { id ->
        selectedIds = if (id in selectedIds) selectedIds - id else selectedIds + id
    }
    LaunchedEffect(show) { if (show) onRefresh() }
    LaunchedEffect(show, screen.kernels) {
        if (show && screen.kernels.isNotEmpty() && !initialized) {
            selectedIds = screen.kernels.map { it.id }.toSet()
            initialized = true
        }
    }
    PagerFormSheet(
        show = show,
        title = YumeTxt.NetworkSettings.Kernel.DownloadTitle,
        onDismiss = onDismiss,
        onConfirm = { onDownload(selectedIds) },
        confirmEnabled = selectedIds.isNotEmpty(),
        busy = screen.kernelBusy,
        sheetState = sheetState,
        // A download keeps the rows it is downloading: the spinner overlays them, so the sheet closes from the
        // geometry the user saw. An index refresh over an empty sheet is a plain spinner.
        keepContentWhileBusy = listedKernels.isNotEmpty() && !screen.kernelFetchFailed,
    ) {
        when {
            // Nothing listed yet: the busy presentation is the spinner itself.
            screen.kernelBusy && listedKernels.isEmpty() ->
                Box(
                    modifier = Modifier.fillMaxWidth().padding(vertical = 24.dp),
                    contentAlignment = Alignment.Center,
                ) {
                    InfiniteProgressIndicator(color = MiuixTheme.colorScheme.onBackground)
                }
            // A failed fetch is a toast from the view model: the sheet never draws the failure itself, and its
            // retry is the same request the next opening makes.
            screen.kernelFetchFailed -> Unit
            listedKernels.isEmpty() -> Unit
            else ->
                GlasmioGroupedList {
                    listedKernels.forEachIndexed { index, kernel ->
                        val installedName = screen.installedKernels.firstOrNull { it.id == kernel.id }?.name
                        val checked = kernel.id in selectedIds
                        GlasmioListRow(
                            title = kernelLabel(kernel.id, kernel.commit, installedName),
                            modifier =
                                Modifier.semantics {
                                    role = Role.Checkbox
                                    toggleableState =
                                        if (checked) ToggleableState.On else ToggleableState.Off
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
                            onClick = { toggleSelection(kernel.id) },
                        )
                    }
                }
        }
    }
}
