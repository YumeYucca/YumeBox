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

import androidx.compose.runtime.*
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import org.koin.androidx.compose.koinViewModel

/** Run mode, service options, and configuration overrides. */
@Composable
fun NetworkSettingsScreen(navigator: Navigator) {
    val scrollBehavior = rememberAppScrollBehavior()
    val viewModel = koinViewModel<NetworkSettingsViewModel>()
    val screen by viewModel.uiState.collectAsState()
    val disableAllOverride = screen.disableAllOverride
    val runMode = screen.runMode
    val rootAvailable = screen.rootAvailable
    val ebpfAvailable = screen.ebpfAvailable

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
                    runMode = runMode,
                    navigator = navigator,
                )
            }
            item {
                ExpertOptionsSection(
                    disableAllOverride = disableAllOverride,
                    onDisableAllOverrideChange = viewModel::onDisableAllOverrideChange,
                )
            }
        }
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
    SectionSummary(YumeTxt.NetworkSettings.RunMode.Notice)
}

@Composable
private fun AdvancedOptionsSection(
    runMode: RunMode,
    navigator: Navigator,
) {
    Title(YumeTxt.NetworkSettings.Section.Advanced)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.NetworkSettings.Section.VpnOptions,
            enabled = runMode != RunMode.Ebpf,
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
}

@Composable
private fun ExpertOptionsSection(
    disableAllOverride: Boolean,
    onDisableAllOverrideChange: (Boolean) -> Unit,
) {
    Title(YumeTxt.NetworkSettings.Section.Expert)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.NetworkSettings.Advanced.DisableOverrideTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = disableAllOverride,
                    onCheckedChange = onDisableAllOverrideChange,
                ),
        )
    }
    SectionSummary(YumeTxt.NetworkSettings.Advanced.DisableOverrideSummary)
}

/** Label of a run mode inside the mode dropdown. */
private val RunMode.title: String
    get() =
        when (this) {
            RunMode.VpnService -> YumeTxt.NetworkSettings.RunMode.VpnServiceTitle
            RunMode.Tun -> YumeTxt.NetworkSettings.RunMode.TunTitle
            RunMode.Ebpf -> YumeTxt.NetworkSettings.RunMode.EbpfTitle
        }
