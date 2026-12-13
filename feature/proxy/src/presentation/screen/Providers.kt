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

@file:Suppress("FunctionName", "KotlinConstantConditions")

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.common.util.formatDateTime
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Provider
import com.github.yumeyucca.yumebox.presentation.component.EmptyScene
import com.github.yumeyucca.yumebox.presentation.component.EmptyState
import com.github.yumeyucca.yumebox.presentation.component.LazyGroupedRow
import com.github.yumeyucca.yumebox.presentation.component.Title
import com.github.yumeyucca.yumebox.presentation.component.appOverScrollVertical
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProvidersViewModel
import com.github.yumeyucca.yumebox.presentation.viewmodel.providerKey
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioListValuePill
import org.koin.androidx.compose.koinViewModel

private fun Provider.VehicleType.localizedDisplayName(): String =
    when (this) {
        Provider.VehicleType.HTTP -> YumeTxt.Providers.VehicleType.Http
        Provider.VehicleType.File -> YumeTxt.Providers.VehicleType.File
        Provider.VehicleType.Inline -> YumeTxt.Providers.VehicleType.Inline
        Provider.VehicleType.Compatible -> YumeTxt.Providers.VehicleType.Compatible
    }

internal data class ProviderSection(
    val title: String,
    val providers: List<Provider>,
)

/** Splits the controller list into the two sections the sheet shows, in a stable order. */
@Composable
internal fun rememberProviderSections(providers: List<Provider>): List<ProviderSection> =
    remember(providers) {
        val (proxyProviders, ruleProviders) = providers.partition { it.type == Provider.Type.Proxy }
        buildList {
            if (proxyProviders.isNotEmpty()) {
                add(
                    ProviderSection(
                        title = YumeTxt.Providers.Type.ProxyProviders.format(proxyProviders.size),
                        providers = proxyProviders,
                    )
                )
            }
            if (ruleProviders.isNotEmpty()) {
                add(
                    ProviderSection(
                        title = YumeTxt.Providers.Type.RuleProviders.format(ruleProviders.size),
                        providers = ruleProviders,
                    )
                )
            }
        }
    }

/**
 * Sheet body for [ProvidersSheet]: plain grouped rows, with each provider's actions written directly on its row. The
 * sheet header owns the section tabs; this list only renders the section it was given.
 */
@Suppress("KotlinConstantConditions")
@Composable
internal fun ProvidersContent(
    viewModel: ProvidersViewModel = koinViewModel(),
    sections: List<ProviderSection>,
    activeSectionIndex: Int,
    contentPadding: PaddingValues = PaddingValues(),
    listState: LazyListState = rememberLazyListState(),
) {
    // One launcher for the whole list; a launcher per row registers N activity results on entry.
    var pendingUploadProvider by remember { mutableStateOf<Provider?>(null) }
    val filePicker =
        rememberLauncherForActivityResult(contract = ActivityResultContracts.GetContent()) { uri ->
            val provider = pendingUploadProvider
            pendingUploadProvider = null
            if (uri != null && provider != null) {
                viewModel.uploadProviderFile(provider, uri)
            }
        }
    val requestUpload: (Provider) -> Unit = { provider ->
        pendingUploadProvider = provider
        filePicker.launch("*/*")
    }

    val isRunning by viewModel.isRunning.collectAsState()
    val uiState by viewModel.uiState.collectAsState()

    if (!isRunning) {
        EmptyState(
            scene = EmptyScene.Offline,
            title = YumeTxt.Providers.Empty.NotRunning,
            description = YumeTxt.Providers.Empty.NotRunningHint,
            modifier = Modifier.fillMaxSize().padding(contentPadding),
        )
        return
    }
    // The first query owns the sheet's progress placeholder; until it answers there is nothing to lay out here.
    if (!uiState.hasLoaded) return
    if (sections.isEmpty()) {
        EmptyState(
            scene = EmptyScene.Inbox,
            title = YumeTxt.Providers.Empty.NoProviders,
            description = YumeTxt.Providers.Empty.NoProvidersHint,
            modifier = Modifier.fillMaxSize().padding(contentPadding),
        )
        return
    }

    val section = sections.getOrNull(activeSectionIndex) ?: return
    LazyColumn(
        state = listState,
        // The sheet body is a sibling of the sheet's own drag surface: without the rubber band an edge drag collapses
        // the sheet instead of bouncing, and the list hands its leftover velocity straight to it.
        modifier = Modifier.fillMaxSize().appOverScrollVertical(),
        contentPadding = contentPadding,
        overscrollEffect = null,
    ) {
        if (sections.size == 1) {
            item(key = "__provider_section_title__") {
                Title(section.title)
            }
        }
        itemsIndexed(
            items = section.providers,
            key = { _, provider -> providerKey(provider) },
            contentType = { _, _ -> "provider" },
        ) { index, provider ->
            LazyGroupedRow(index = index, count = section.providers.size) {
                ProviderRow(
                    provider = provider,
                    showTopSeparator = index > 0,
                    // Skip the key concatenation on the common path: the set is empty unless something is running.
                    isUpdating =
                        uiState.updatingProviders.isNotEmpty() &&
                            providerKey(provider) in uiState.updatingProviders,
                    onUpdate = { viewModel.updateProvider(provider) },
                    onUpload = { requestUpload(provider) },
                )
            }
        }
    }
}

@Composable
private fun ProviderRow(
    provider: Provider,
    showTopSeparator: Boolean,
    isUpdating: Boolean,
    onUpdate: () -> Unit,
    onUpload: () -> Unit,
) {
    val subtitle =
        remember(provider.vehicleType, provider.updatedAt) {
            buildString {
                append(provider.vehicleType.localizedDisplayName())
                if (provider.updatedAt > 0) {
                    append(" • ")
                    append(formatTimestamp(provider.updatedAt))
                }
            }
        }

    // REST list payloads do not include path (website/api/openapi.json). Gate by vehicleType
    // instead: HTTP always updates via PUT; File can upload only when path is known (local import
    // path). Inline/Compatible have no actions.
    val canUpdate =
        provider.vehicleType == Provider.VehicleType.HTTP || provider.vehicleType == Provider.VehicleType.File
    val canUpload = provider.vehicleType == Provider.VehicleType.File && provider.path.isNotBlank()

    GlasmioListRow(
        title = provider.name,
        subtitle = subtitle,
        showTopSeparator = showTopSeparator,
        showDisclosure = false,
        trailing = {
            Row(
                horizontalArrangement = Arrangement.spacedBy(UiDp.dp8),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                if (canUpload) {
                    GlasmioListValuePill(
                        text = YumeTxt.Providers.Action.Upload,
                        onClick = onUpload,
                        enabled = !isUpdating,
                    )
                }
                if (canUpdate) {
                    GlasmioListValuePill(
                        text = YumeTxt.Providers.Action.Update,
                        onClick = onUpdate,
                        enabled = !isUpdating,
                    )
                }
            }
        },
    )
}

private fun formatTimestamp(ts: Long): String = formatDateTime(ts, "MM-dd HH:mm")
