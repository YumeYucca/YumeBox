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

package com.github.yumeyucca.yumebox.screen.settings

import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.TunStack
import com.github.yumeyucca.yumebox.presentation.component.*
import org.koin.androidx.compose.koinViewModel

/**
 * The VpnService "service config" sub-page (reached from the network-settings Advanced section). Holds every knob the
 * userspace VpnService path exposes, including the gVisor/MIPS stack picker. Shares [NetworkSettingsViewModel] with the
 * picker screen.
 */
@Composable
fun VpnServiceOptionsScreen() {
    val viewModel = koinViewModel<NetworkSettingsViewModel>()
    val tunOptions by viewModel.tunServiceOptionsUiState.collectAsState()
    val stack by viewModel.tunStack.state.collectAsState()

    ServiceOptionsPage(YumeTxt.NetworkSettings.Section.VpnOptions) {
        item {
            Title(YumeTxt.NetworkSettings.VpnOptions.ProtocolSectionTitle)
            AppCard {
                PreferenceEnumItem(
                    title = YumeTxt.NetworkSettings.TunOptions.StackTitle,
                    currentValue = stack.forVpnService(),
                    values = listOf(TunStack.GVisor, TunStack.Mips),
                    onValueChange = viewModel::onTunStackChange,
                    label = ::tunStackLabel,
                )
            }
            SectionSummary(YumeTxt.NetworkSettings.VpnOptions.ProtocolSectionSummary)
        }
        item {
            Title(YumeTxt.NetworkSettings.VpnOptions.NetworkSectionTitle)
            AppCard {
                AppSettingsItem(
                    title = YumeTxt.NetworkSettings.VpnOptions.BypassPrivateTitle,
                    behavior =
                        AppSettingsBehavior.Toggle(
                            checked = tunOptions.common.bypassPrivateNetwork,
                            onCheckedChange = viewModel::onBypassPrivateNetworkChange,
                        ),
                )
                AppSettingsItem(
                    title = YumeTxt.NetworkSettings.VpnOptions.AllowBypassTitle,
                    behavior =
                        AppSettingsBehavior.Toggle(
                            checked = tunOptions.allowBypass,
                            onCheckedChange = viewModel::onAllowBypassChange,
                        ),
                )
                AppSettingsItem(
                    title = YumeTxt.NetworkSettings.VpnOptions.SystemProxyTitle,
                    behavior =
                        AppSettingsBehavior.Toggle(
                            checked = tunOptions.systemProxy,
                            onCheckedChange = viewModel::onSystemProxyChange,
                        ),
                )
            }
            SectionSummary(YumeTxt.NetworkSettings.VpnOptions.NetworkSectionSummary)
        }
        item {
            Title(YumeTxt.NetworkSettings.VpnOptions.DnsSectionTitle)
            AppCard {
                AppSettingsItem(
                    title = YumeTxt.NetworkSettings.VpnOptions.DnsHijackTitle,
                    behavior =
                        AppSettingsBehavior.Toggle(
                            checked = tunOptions.common.dnsHijack,
                            onCheckedChange = viewModel::onDnsHijackChange,
                        ),
                )
                AppSettingsItem(
                    title = YumeTxt.NetworkSettings.VpnOptions.EnableIpv6Title,
                    behavior =
                        AppSettingsBehavior.Toggle(
                            checked = tunOptions.common.enableIPv6,
                            onCheckedChange = viewModel::onEnableIPv6Change,
                        ),
                )
            }
            SectionSummary(YumeTxt.NetworkSettings.VpnOptions.DnsSectionSummary)
        }
        item { WifiAutomationSettingsSection() }
    }
}
