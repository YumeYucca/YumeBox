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

import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.BuildInfo
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.*
import com.github.yumeyucca.yumebox.presentation.icon.yume.CPU
import com.github.yumeyucca.yumebox.presentation.icon.yume.FlaskConical
import com.github.yumeyucca.yumebox.presentation.icon.yume.Github
import com.github.yumeyucca.yumebox.presentation.icon.yume.Palette
import com.github.yumeyucca.yumebox.presentation.navigation.LocalDetailNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.LocalNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.yumeyucca.lucide.Archive
import io.github.yumeyucca.lucide.Feather
import io.github.yumeyucca.lucide.FileBracesCorner
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.ShieldCheck
import io.github.yumeyucca.lucide.WifiPen

/** Gutter of every master-list section; the last section drops the bottom gap. */
private val SettingsSectionModifier =
    Modifier.padding(
        start = UiDp.dp16,
        end = UiDp.dp16,
        bottom = UiDp.dp13,
    )
private val SettingsSectionModifierFlush = Modifier.padding(start = UiDp.dp16, end = UiDp.dp16)

@Composable
fun SettingPager() {
    val scrollBehavior = rememberAppScrollBehavior()
    val rootNavigator = LocalNavigator.current
    val detailNavigator = LocalDetailNavigator.current
    val versionInfo = "v${BuildInfo.BASE_VERSION}"

    // No persistent selected highlight on the list — opens should not leave a tint.
    val targetNavigator = detailNavigator ?: rootNavigator
    val openRoot: (Route) -> Unit = { route -> targetNavigator.push(route) }

    SettingsMasterList(
        scrollBehavior = scrollBehavior,
        versionInfo = versionInfo,
        onOpen = openRoot,
    )
}

@Composable
private fun SettingsMasterList(
    scrollBehavior: AppScrollBehavior,
    versionInfo: String,
    onOpen: (Route) -> Unit,
) {
    AppScaffold(topBar = { TopBar(title = YumeTxt.Settings.Title, scrollBehavior = scrollBehavior) }) { innerPadding ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
        ) {
            item {
                Title(YumeTxt.Settings.Section.UiSettings, topPadding = UiDp.dp0)
                SettingsSegmentedColumn(
                    modifier = SettingsSectionModifier,
                    content =
                        listOf(
                            {
                                AppSettingsItem(
                                    title = YumeTxt.Settings.UiSettings.AppSettingsEntry,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.AppSettings) },
                                    icon = Yume.Palette,
                                )
                            },
                            {
                                AppSettingsItem(
                                    title = YumeTxt.Settings.UiSettings.Network,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.NetworkSettings) },
                                    icon = Lucide.WifiPen,
                                )
                            },
                            {
                                AppSettingsItem(
                                    title = YumeTxt.AccessControl.Title,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.AccessControl) },
                                    icon = Lucide.ShieldCheck,
                                )
                            },
                        ),
                )
            }
            item {
                Title(YumeTxt.Settings.Section.Extensions)
                SettingsSegmentedColumn(
                    modifier = SettingsSectionModifier,
                    content =
                        listOf(
                            {
                                AppSettingsItem(
                                    title = YumeTxt.Settings.UiSettings.OverrideScript,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.Override) },
                                    icon = Lucide.FileBracesCorner,
                                )
                            },
                            {
                                AppSettingsItem(
                                    title = YumeTxt.Settings.UiSettings.MetaFeatures,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.MetaFeature) },
                                    icon = Lucide.Feather,
                                )
                            },
                            {
                                AppSettingsItem(
                                    title = YumeTxt.Settings.UiSettings.RemoteControl,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.Extensions) },
                                    icon = Yume.CPU,
                                )
                            },
                        ),
                )
            }
            item {
                Title(YumeTxt.Settings.Section.More)
                SettingsSegmentedColumn(
                    modifier = SettingsSectionModifier,
                    content =
                        listOf(
                            {
                                AppSettingsItem(
                                    title = YumeTxt.Settings.More.BackupRestore,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.BackupRestore) },
                                    icon = Lucide.Archive,
                                )
                            },
                            {
                                AppSettingsItem(
                                    title = YumeTxt.Settings.More.Lab,
                                    behavior = AppSettingsBehavior.Navigate { onOpen(Route.Feature) },
                                    icon = Yume.FlaskConical,
                                )
                            },
                        ),
                )
            }
            item {
                Title(YumeTxt.Settings.Section.About)
                SettingsSegmentedColumn(
                    modifier = SettingsSectionModifierFlush,
                    content =
                        listOf {
                            AppSettingsItem(
                                title = YumeTxt.Settings.More.About,
                                behavior = AppSettingsBehavior.Navigate { onOpen(Route.About) },
                                icon = Yume.Github,
                                endActions = {
                                    AppText(
                                        text = versionInfo,
                                        style = AppTheme.type.body2,
                                        color = AppTheme.scheme.secondaryContent,
                                    )
                                },
                            )
                        },
                )
            }
        }
    }
}
