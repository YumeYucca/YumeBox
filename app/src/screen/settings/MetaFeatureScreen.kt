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

import android.content.Context
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.GeoXItem
import com.github.yumeyucca.yumebox.core.model.geoXItems
import com.github.yumeyucca.yumebox.core.runtime.runtimeHomeDir
import com.github.yumeyucca.yumebox.core.util.formatDateTime
import com.github.yumeyucca.yumebox.di.APPLICATION_SCOPE_NAME
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.substore.util.SubStoreDownloadClient
import java.io.File
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.koin.compose.koinInject
import org.koin.core.qualifier.named

private data class GeoFileStatus(
    val item: GeoXItem,
    val lastModified: Long?,
)

@Composable
fun MetaFeatureScreen(navigator: Navigator) {
    val scrollBehavior = rememberAppScrollBehavior()
    val context = LocalContext.current
    // Geo downloads must outlive this screen: cancelling an in-flight HttpURLConnection
    // read from the composition scope closes the socket on the wrong thread and crashes.
    val downloadScope: CoroutineScope = koinInject(qualifier = named(APPLICATION_SCOPE_NAME))
    val downloadClient: SubStoreDownloadClient = koinInject()

    var geoRefreshKey by remember { mutableStateOf(0) }
    val runtimeHome = context.runtimeHomeDir
    val geoStatuses by
        produceState(
            geoXItems.map { GeoFileStatus(it, null) },
            runtimeHome,
            geoRefreshKey,
        ) {
            value =
                withContext(Dispatchers.IO) {
                    geoXItems.map { item ->
                        val file = File(runtimeHome, item.fileName)
                        GeoFileStatus(item, if (file.exists()) file.lastModified() else null)
                    }
                }
        }
    val lastUpdated = geoStatuses.mapNotNull { it.lastModified }.maxOrNull()
    val lastUpdatedText = remember(lastUpdated) { formatGeoLastUpdated(lastUpdated) }
    AppScaffold(
        topBar = {
            TopBar(
                title = YumeTxt.Settings.UiSettings.MetaFeatures,
                scrollBehavior = scrollBehavior,
            )
        }
    ) { innerPadding ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
        ) {
            item { MetaNavigationSection(navigator) }
            item { Spacer(Modifier.height(UiDp.dp16)) }
            item { MetaTrafficStatisticsSection(navigator) }
            item { Spacer(Modifier.height(UiDp.dp16)) }
            item {
                GeoXOnlineUpdateSection(
                    context = context,
                    scope = downloadScope,
                    downloadClient = downloadClient,
                    lastUpdatedText = lastUpdatedText,
                    onDownloaded = { geoRefreshKey++ },
                )
            }
        }
    }
}

/** Connection entries. */
@Composable
private fun MetaNavigationSection(navigator: Navigator) {
    Title(YumeTxt.Connection.Title)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.Connection.Title,
            behavior = AppSettingsBehavior.Navigate { navigator.push(Route.Connection) },
        )
    }
}

/** Entry point to the traffic statistics page. */
@Composable
private fun MetaTrafficStatisticsSection(navigator: Navigator) {
    Title(YumeTxt.TrafficStatistics.Title)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.TrafficStatistics.Title,
            behavior = AppSettingsBehavior.Navigate { navigator.push(Route.TrafficStatistics) },
        )
    }
}

/** GeoX online update row plus the formatted last-update summary under it. */
@Composable
private fun GeoXOnlineUpdateSection(
    context: Context,
    scope: CoroutineScope,
    downloadClient: SubStoreDownloadClient,
    lastUpdatedText: String,
    onDownloaded: () -> Unit,
) {
    Title(YumeTxt.MetaFeature.GeoX.OnlineUpdateTitle)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.MetaFeature.GeoX.OnlineUpdateTitle,
            behavior =
                AppSettingsBehavior.Navigate {
                    downloadGeoXFiles(
                        context = context,
                        scope = scope,
                        downloadClient = downloadClient,
                        items = geoXItems,
                        onComplete = onDownloaded,
                    )
                },
        )
    }
    SectionSummary(YumeTxt.MetaFeature.GeoX.OnlineUpdateSummary.format(lastUpdatedText))
}

private fun formatGeoLastUpdated(timestamp: Long?): String =
    if (timestamp == null || timestamp <= 0L) "—" else formatDateTime(timestamp, "yyyy-MM-dd HH:mm")

private fun downloadGeoXFiles(
    context: Context,
    scope: CoroutineScope,
    downloadClient: SubStoreDownloadClient,
    items: List<GeoXItem>,
    onComplete: () -> Unit = {},
) {
    scope.launch {
        var successCount = 0
        withContext(Dispatchers.IO) {
            val runtimeHome = context.runtimeHomeDir
            runtimeHome.mkdirs()
            items.forEach { item ->
                val targetFile = File(runtimeHome, item.fileName)
                if (downloadClient.download(item.url, targetFile)) {
                    successCount++
                }
            }
        }
        onComplete()
        context.toast(YumeTxt.MetaFeature.Download.DownloadComplete.format(successCount, items.size))
    }
}
