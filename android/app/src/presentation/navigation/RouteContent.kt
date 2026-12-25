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

package com.github.yumeyucca.yumebox.presentation.navigation

import androidx.compose.runtime.Composable
import com.github.yumeyucca.yumebox.MainScreen
import com.github.yumeyucca.yumebox.screen.about.AboutScreen
import com.github.yumeyucca.yumebox.screen.about.OpenSourceLicensesScreen
import com.github.yumeyucca.yumebox.screen.about.RuntimeLogsScreen
import com.github.yumeyucca.yumebox.screen.connection.ConnectionScreen
import com.github.yumeyucca.yumebox.screen.extensions.ExtensionsScreen
import com.github.yumeyucca.yumebox.screen.navigation.*
import com.github.yumeyucca.yumebox.screen.profiles.ProfileOverrideScreen
import com.github.yumeyucca.yumebox.screen.profiles.ProfileRuntimeConfigScreen
import com.github.yumeyucca.yumebox.screen.settings.*
import com.github.yumeyucca.yumebox.screen.settings.backup.BackupRestoreScreen
import com.github.yumeyucca.yumebox.screen.traffic.TrafficStatisticsScreen

@Composable
internal fun RouteContent(
    route: Route,
    navigator: Navigator,
) {
    when (route) {
        Route.Main -> {
            val args = LocalMainRouteArgs.current
            MainScreen(
                navigator = navigator,
                initialDestination = args.destination(),
                onDestinationSettled = args.onDestinationSettled,
                rootStack = args.rootStack,
                detailStack = args.detailStack,
            )
        }

        is Route.MoeWallpaperCrop -> {
            MoeWallpaperCropScreen(
                navigator,
                route.wallpaperUri,
                route.initialZoom,
                route.initialBiasX,
                route.initialBiasY,
            )
        }

        Route.Settings -> {
            SettingPager()
        }

        Route.AppSettings -> {
            AppSettingsScreen(navigator)
        }

        Route.ThemeSettings -> {
            ThemeSettingsScreen()
        }

        Route.NotificationSettings -> {
            NotificationSettingsScreen()
        }

        Route.NetworkSettings -> {
            NetworkSettingsScreen(navigator)
        }

        Route.KernelSettings -> {
            KernelSettingsScreen()
        }

        Route.VpnServiceOptions -> {
            VpnServiceOptionsScreen()
        }

        Route.TunServiceOptions -> {
            TunServiceOptionsScreen()
        }

        Route.AccessControl -> {
            AccessControlScreen(navigator)
        }

        Route.AccessControlAppList -> {
            AccessControlAppListScreen()
        }

        Route.MetaFeature -> {
            MetaFeatureScreen(navigator)
        }

        Route.Connection -> {
            ConnectionScreen()
        }

        Route.TrafficStatistics -> {
            TrafficStatisticsScreen()
        }

        Route.About -> {
            AboutScreen(navigator)
        }

        Route.RuntimeLogs -> {
            RuntimeLogsScreen(navigator)
        }

        Route.OpenSourceLicenses -> {
            OpenSourceLicensesScreen(navigator)
        }

        is Route.OverrideConfigPreview -> {
            OverrideConfigPreviewRoute(navigator, route.previewId)
        }

        is Route.ProfileOverride -> {
            ProfileOverrideScreen(navigator, route.profileId)
        }

        is Route.ProfileRuntimeConfig -> {
            ProfileRuntimeConfigScreen(navigator, route.profileId, route.profileName)
        }

        Route.Feature -> {
            FeatureScreen(navigator)
        }

        Route.Extensions -> {
            ExtensionsScreen()
        }

        Route.BackupRestore -> {
            BackupRestoreScreen()
        }

        Route.CustomRouting -> {
            CustomRoutingRoute(navigator)
        }
    }
}
