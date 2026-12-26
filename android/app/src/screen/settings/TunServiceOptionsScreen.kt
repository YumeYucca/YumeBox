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

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.TunStack
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import org.koin.androidx.compose.koinViewModel

/** Service options for root TUN mode. */
@Composable
fun TunServiceOptionsScreen() {
    val viewModel = koinViewModel<NetworkSettingsViewModel>()
    val screen by viewModel.uiState.collectAsState()
    val tun = screen.tun

    ServiceOptionsPage(YumeTxt.NetworkSettings.TunOptions.Title) {
        item {
            AppCard {
                AppSettingsItem(
                    title = YumeTxt.NetworkSettings.TunOptions.ManagedTunTitle,
                    enabled = !screen.disableAllOverride,
                    behavior =
                        AppSettingsBehavior.Toggle(
                            checked = tun.managedTun,
                            onCheckedChange = viewModel::onManagedTunChange,
                        ),
                )
            }
            SectionSummary(YumeTxt.NetworkSettings.TunOptions.ManagedTunSummary)
        }
        if (tun.managedTun && !screen.disableAllOverride) {
            item {
                Title(YumeTxt.NetworkSettings.TunOptions.InterfaceSectionTitle)
                AppCard { TunInterfaceFields(ifName = tun.ifName, mtu = tun.mtu, viewModel = viewModel) }
                SectionSummary(YumeTxt.NetworkSettings.TunOptions.InterfaceSectionSummary)
            }
            item {
                Title(YumeTxt.NetworkSettings.TunOptions.ProtocolSectionTitle)
                AppCard {
                    PreferenceEnumItem(
                        title = YumeTxt.NetworkSettings.TunOptions.StackTitle,
                        currentValue = tun.stack,
                        values = TunStack.entries,
                        onValueChange = viewModel::onTunStackChange,
                        label = ::tunStackLabel,
                    )
                }
                SectionSummary(YumeTxt.NetworkSettings.TunOptions.ProtocolSectionSummary)
            }
            item {
                Title(YumeTxt.NetworkSettings.TunOptions.RoutingSectionTitle)
                AppCard {
                    TunRoutingSwitches(
                        autoRoute = tun.autoRoute,
                        strictRoute = tun.strictRoute,
                        autoRedirect = tun.autoRedirect,
                        enableIPv6 = tun.enableIPv6,
                        viewModel = viewModel,
                    )
                }
                SectionSummary(YumeTxt.NetworkSettings.TunOptions.RoutingSectionSummary)
            }
        }
    }
}

/** Interface name and MTU rows of the Tun card. */
@Composable
private fun TunInterfaceFields(ifName: String, mtu: Int, viewModel: NetworkSettingsViewModel) {
    TextInputArrowItem(
        title = YumeTxt.NetworkSettings.TunOptions.IfNameTitle,
        value = ifName,
        keyboardType = KeyboardType.Text,
        onConfirm = viewModel::onTunIfNameChange,
    )
    TextInputArrowItem(
        title = YumeTxt.NetworkSettings.TunOptions.MtuTitle,
        value = mtu.toString(),
        keyboardType = KeyboardType.Number,
        onConfirm = { it.toIntOrNull()?.let(viewModel::onTunMtuChange) },
    )
}

/** Routing and IPv6 switches of the Tun card. */
@Composable
private fun TunRoutingSwitches(
    autoRoute: Boolean,
    strictRoute: Boolean,
    autoRedirect: Boolean,
    enableIPv6: Boolean,
    viewModel: NetworkSettingsViewModel,
) {
    AppSettingsItem(
        title = YumeTxt.NetworkSettings.TunOptions.AutoRouteTitle,
        behavior = AppSettingsBehavior.Toggle(checked = autoRoute, onCheckedChange = viewModel::onTunAutoRouteChange),
    )
    AppSettingsItem(
        title = YumeTxt.NetworkSettings.TunOptions.StrictRouteTitle,
        behavior =
            AppSettingsBehavior.Toggle(
                checked = strictRoute,
                onCheckedChange = viewModel::onTunStrictRouteChange,
            ),
    )
    AppSettingsItem(
        title = YumeTxt.NetworkSettings.TunOptions.AutoRedirectTitle,
        behavior =
            AppSettingsBehavior.Toggle(
                checked = autoRedirect,
                onCheckedChange = viewModel::onTunAutoRedirectChange,
            ),
    )
    AppSettingsItem(
        title = YumeTxt.NetworkSettings.TunOptions.Ipv6Title,
        behavior = AppSettingsBehavior.Toggle(checked = enableIPv6, onCheckedChange = viewModel::onEnableIPv6Change),
    )
}

/**
 * Tappable row that opens an [AppTextFieldDialog] to edit a single text/number value (row + dialog packaged together).
 */
@Composable
internal fun TextInputArrowItem(
    title: String,
    value: String,
    keyboardType: KeyboardType,
    onConfirm: (String) -> Unit,
) {
    val showDialog = remember { mutableStateOf(false) }
    val focusManager = LocalFocusManager.current
    var field by remember { mutableStateOf(TextFieldValue(value, TextRange(value.length))) }

    AppSettingsItem(
        title = title,
        endActions = {
            AppText(
                text = value,
                color = AppTheme.scheme.secondaryContent,
                textAlign = TextAlign.End,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                style = AppTheme.type.body2,
                modifier = Modifier.fillMaxWidth().padding(start = UiDp.dp12),
            )
        },
        behavior =
            AppSettingsBehavior.Navigate {
                field = TextFieldValue(value, TextRange(value.length))
                showDialog.value = true
            },
        holdDownState = showDialog.value,
    )

    val confirm = {
        onConfirm(field.text)
        focusManager.clearFocus()
        showDialog.value = false
    }
    AppTextFieldDialog(
        show = showDialog.value,
        title = title,
        textFieldValue = field,
        onTextFieldValueChange = { field = it },
        onDismissRequest = {
            showDialog.value = false
            focusManager.clearFocus()
        },
        onConfirm = confirm,
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = keyboardType),
        onImeAction = confirm,
    )
}

private fun tunStackLabel(stack: TunStack): String =
    when (stack) {
        TunStack.System -> YumeTxt.NetworkSettings.TunOptions.StackSystem
        TunStack.GVisor -> YumeTxt.NetworkSettings.TunOptions.StackGVisor
        TunStack.Mixed -> YumeTxt.NetworkSettings.TunOptions.StackMixed
        TunStack.Mips -> YumeTxt.NetworkSettings.TunOptions.StackMips
    }
