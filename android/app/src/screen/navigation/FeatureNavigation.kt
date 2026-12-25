/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of
 * the License.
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

package com.github.yumeyucca.yumebox.screen.navigation

import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import com.github.yumeyucca.yumebox.WebViewActivity
import com.github.yumeyucca.yumebox.app.util.DashboardShortcutHelper
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.store.RemoteControllerStore
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsBehavior
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsItem
import com.github.yumeyucca.yumebox.presentation.component.SectionSummary
import com.github.yumeyucca.yumebox.presentation.component.Title
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.screen.FeatureContent
import com.github.yumeyucca.yumebox.screen.feature.PanelShortcutDialog
import kotlinx.coroutines.launch
import org.koin.compose.koinInject

/** What the panel-shortcut dialog is being opened for. */
@Immutable
private data class PanelShortcutRequest(
    val url: String,
    val label: String,
    val remoteBackendId: String?,
)

@Composable
fun FeatureScreen(navigator: Navigator) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val remoteControllerStore = koinInject<RemoteControllerStore>()

    var shortcutRequest by remember { mutableStateOf<PanelShortcutRequest?>(null) }
    var shortcutDialogVisible by remember { mutableStateOf(false) }

    FeatureContent(
        onOpenInAppUrl = { url -> WebViewActivity.start(context, url) },
        onCreatePanelShortcut = { url, label ->
            shortcutRequest =
                PanelShortcutRequest(
                    url = url,
                    label = label,
                    remoteBackendId = remoteControllerStore.activeBackend()?.id,
                )
            shortcutDialogVisible = true
        },
        topSection = {
            Title(YumeTxt.Feature.RemoteController.Section)
            AppCard {
                AppSettingsItem(
                    title = YumeTxt.Settings.UiSettings.RemoteControl,
                    behavior = AppSettingsBehavior.Navigate { navigator.push(Route.Extensions) },
                )
            }
            SectionSummary(YumeTxt.Settings.UiSettings.RemoteControlSummary)
        },
    )

    shortcutRequest?.let { request ->
        PanelShortcutDialog(
            show = shortcutDialogVisible,
            url = request.url,
            defaultLabel = request.label,
            onDismiss = { shortcutDialogVisible = false },
            onConfirm = { name, iconUri ->
                scope.launch {
                    DashboardShortcutHelper.createPanelShortcut(
                        context = context,
                        url = request.url,
                        label = name,
                        iconUri = iconUri,
                        remoteBackendId = request.remoteBackendId,
                    )
                }
                shortcutDialogVisible = false
            },
            onDismissFinished = { shortcutRequest = null },
        )
    }
}
