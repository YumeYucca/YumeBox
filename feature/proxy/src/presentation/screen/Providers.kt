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

package com.github.yumeyucca.yumebox.presentation.screen

import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.sp
import com.github.yumeyucca.yumebox.common.util.formatDateTime
import com.github.yumeyucca.yumebox.common.util.toast
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Provider
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppProgress
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.EmptyScene
import com.github.yumeyucca.yumebox.presentation.component.EmptyState
import com.github.yumeyucca.yumebox.presentation.component.ScreenLazyColumn
import com.github.yumeyucca.yumebox.presentation.component.ScrollingTabSlot
import com.github.yumeyucca.yumebox.presentation.component.Title
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProvidersViewModel
import com.github.yumeyucca.yumebox.presentation.viewmodel.providerKey
import io.github.neoruaa.glasmio.glass.glasmioMenuAnchor
import io.github.neoruaa.glasmio.glass.rememberGlasmioMenuAnchorState
import io.github.neoruaa.glasmio.ui.GlasmioMenu
import io.github.neoruaa.glasmio.ui.GlasmioMenuItem
import io.github.yumeyucca.lucide.ChevronDown
import io.github.yumeyucca.lucide.CloudDownload
import io.github.yumeyucca.lucide.Lucide

@Composable
internal fun ProvidersPageContent(
    viewModel: ProvidersViewModel,
    listState: LazyListState,
    contentPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
) {
    val providers by viewModel.providers.collectAsState()
    val runtime by viewModel.runtime.collectAsState()
    val running = runtime.running
    val state by viewModel.uiState.collectAsState()
    val context = LocalContext.current
    LaunchedEffect(running, runtime.owner, runtime.generation, runtime.profileUuid) {
        viewModel.refreshProviders()
    }
    LaunchedEffect(state.message) {
        state.message?.let {
            context.toast(it)
            viewModel.clearMessage()
        }
    }
    LaunchedEffect(state.error) {
        state.error?.let {
            context.toast(it, Toast.LENGTH_LONG)
            viewModel.clearError()
        }
    }

    // The originating card can leave the viewport while the system picker is open.
    var pending by rememberSaveable { mutableStateOf<Provider?>(null) }
    val picker =
        rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
            val provider = pending
            pending = null
            if (provider != null && uri != null) viewModel.uploadProviderFile(provider, uri)
        }
    val upload: (Provider) -> Unit = {
        pending = it
        picker.launch("*/*")
    }
    val (proxies, rules) =
        remember(providers) { providers.partition { it.type == Provider.Type.Proxy } }
    // SmallTitle and AppCard already supply their own horizontal insets.
    ScreenLazyColumn(
        lazyListState = listState,
        scrollBehavior = scrollBehavior,
        innerPadding = PaddingValues(
            top = contentPadding.calculateTopPadding(),
            bottom = contentPadding.calculateBottomPadding(),
        ),
    ) {
        item(key = ProxyTabsKey) { ScrollingTabSlot() }
        when {
            running && !state.hasLoaded ->
                item {
                    Column(
                        modifier = Modifier.fillMaxWidth().padding(vertical = UiDp.dp24),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(UiDp.dp8),
                    ) {
                        AppProgress()
                        AppText(YumeTxt.Providers.Loading, style = AppTheme.type.subtitle)
                    }
                }
            !running || providers.isEmpty() ->
                item {
                    EmptyState(
                        scene = if (running) EmptyScene.Inbox else EmptyScene.Offline,
                        title =
                            if (running) YumeTxt.Providers.Empty.NoProviders
                            else YumeTxt.Providers.Empty.NotRunning,
                        description =
                            if (running) YumeTxt.Providers.Empty.NoProvidersHint
                            else YumeTxt.Providers.Empty.NotRunningHint,
                        modifier = Modifier.fillParentMaxHeight(.8f),
                    )
                }
            else -> {
                providerSection(proxies, state.updatingProviders, viewModel::updateProvider, upload)
                providerSection(rules, state.updatingProviders, viewModel::updateProvider, upload)
            }
        }
    }
}

private fun LazyListScope.providerSection(
    providers: List<Provider>,
    updating: Set<String>,
    update: (Provider) -> Unit,
    upload: (Provider) -> Unit,
) {
    val type = providers.firstOrNull()?.type ?: return
    item(key = type) {
        val title =
            when (type) {
                Provider.Type.Proxy -> YumeTxt.Providers.Type.ProxyProviders
                Provider.Type.Rule -> YumeTxt.Providers.Type.RuleProviders
            }
        Title(title.format(providers.size))
    }
    items(providers, key = ::providerKey, contentType = { "provider" }) { provider ->
        ProviderCard(
            provider = provider,
            updating = updating.isNotEmpty() && providerKey(provider) in updating,
            onUpdate = { update(provider) },
            onUpload = { upload(provider) },
        )
    }
}

@Composable
private fun ProviderCard(
    provider: Provider,
    updating: Boolean,
    onUpdate: () -> Unit,
    onUpload: () -> Unit,
) {
    val vehicle =
        when (provider.vehicleType) {
            Provider.VehicleType.HTTP -> YumeTxt.Providers.VehicleType.Http
            Provider.VehicleType.File -> YumeTxt.Providers.VehicleType.File
            Provider.VehicleType.Inline -> YumeTxt.Providers.VehicleType.Inline
            Provider.VehicleType.Compatible -> YumeTxt.Providers.VehicleType.Compatible
        }
    val subtitle =
        remember(vehicle, provider.updatedAt) {
            if (provider.updatedAt > 0)
                "$vehicle  •  ${formatDateTime(provider.updatedAt, "MM-dd HH:mm")}"
            else vehicle
        }
    AppCard(
        modifier = Modifier.padding(vertical = UiDp.dp4),
        insideMargin = PaddingValues(horizontal = UiDp.dp16, vertical = UiDp.dp12),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp8),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(UiDp.dp4)) {
                AppText(
                    provider.name,
                    style = AppTheme.type.body1,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                AppText(
                    subtitle,
                    style = AppTheme.type.body2,
                    color = AppTheme.scheme.secondaryContent,
                )
            }
            if (
                provider.vehicleType == Provider.VehicleType.HTTP ||
                    provider.vehicleType == Provider.VehicleType.File
            ) {
                ProviderAction(
                    canUpload =
                        provider.vehicleType == Provider.VehicleType.File &&
                            provider.path.isNotBlank(),
                    updating = updating,
                    onUpdate = onUpdate,
                    onUpload = onUpload,
                )
            }
        }
    }
}

@Composable
private fun ProviderAction(
    canUpload: Boolean,
    updating: Boolean,
    onUpdate: () -> Unit,
    onUpload: () -> Unit,
) {
    var expanded by remember(canUpload, updating) { mutableStateOf(false) }
    val anchor = rememberGlasmioMenuAnchorState()
    val actions = YumeTxt.Providers.Action
    val tint = AppTheme.scheme.secondaryContent
    Box {
        AppIconButton(
            modifier =
                Modifier.height(UiDp.dp35)
                    .background(tint.copy(alpha = AppTheme.opacity.subtle), CircleShape)
                    .then(if (canUpload) Modifier.glasmioMenuAnchor(anchor) else Modifier),
            enabled = !updating,
            onClick = { if (canUpload) expanded = true else onUpdate() },
        ) {
            Row(
                modifier = Modifier.padding(horizontal = UiDp.dp10),
                horizontalArrangement = Arrangement.spacedBy(UiDp.dp2),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                AppIcon(
                    imageVector = if (canUpload) Lucide.ChevronDown else Lucide.CloudDownload,
                    contentDescription = null,
                    tint = tint,
                    modifier = Modifier.size(UiDp.dp20),
                )
                AppText(
                    text = if (canUpload) actions.Operation else actions.Update,
                    modifier = Modifier.padding(end = UiDp.dp3),
                    color = tint,
                    fontWeight = FontWeight.Medium,
                    fontSize = 15.sp,
                    maxLines = 1,
                )
            }
        }
        if (canUpload) {
            GlasmioMenu(
                expanded = expanded,
                onExpandedChange = { expanded = it },
                itemCount = 2,
                menuAnchorState = anchor,
                externalAnchorBounds = anchor.liveBounds,
                anchor = {},
            ) { backdrop, close ->
                GlasmioMenuItem(
                    title = actions.Update,
                    backdrop = backdrop,
                    onClick = {
                        close()
                        onUpdate()
                    },
                )
                GlasmioMenuItem(
                    title = actions.Upload,
                    backdrop = backdrop,
                    onClick = {
                        close()
                        onUpload()
                    },
                )
            }
        }
    }
}
