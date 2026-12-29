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

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Provider
import com.github.yumeyucca.yumebox.data.model.ProxySortMode
import com.github.yumeyucca.yumebox.presentation.component.AnimatedAppBarActionGroup
import com.github.yumeyucca.yumebox.presentation.component.AppBarAction
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.TopBar
import com.github.yumeyucca.yumebox.presentation.search.PageSearchState
import com.github.yumeyucca.yumebox.presentation.search.SearchAction
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProvidersViewModel
import io.github.neoruaa.glasmio.glass.glasmioMenuAnchor
import io.github.neoruaa.glasmio.glass.rememberGlasmioMenuAnchorState
import io.github.neoruaa.glasmio.ui.GlasmioMenu
import io.github.neoruaa.glasmio.ui.GlasmioMenuItem
import io.github.neoruaa.glasmio.ui.GlasmioMenuSeparator
import io.github.yumeyucca.lucide.CloudDownload
import io.github.yumeyucca.lucide.ListFilter
import io.github.yumeyucca.lucide.Lucide

private val ProxySortModes = listOf(ProxySortMode.DEFAULT, ProxySortMode.BY_NAME, ProxySortMode.BY_LATENCY)

/** Proxy actions share one trailing group; the page context adds or removes whole slots. */
@Composable
internal fun ProxyTopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    sortMode: ProxySortMode,
    onSortSelected: (ProxySortMode) -> Unit,
    showGroupTabs: Boolean,
    onShowGroupTabsChange: (Boolean) -> Unit,
    search: PageSearchState,
    providers: ProvidersViewModel?,
    searchEnabled: Boolean = true,
) {
    var sortExpanded by remember(providers) { mutableStateOf(false) }
    val sortAnchor = rememberGlasmioMenuAnchorState()
    TopBar(
        title = title,
        scrollBehavior = scrollBehavior,
        actionsContent = {
            AnimatedAppBarActionGroup(
                actions =
                    listOf(
                        AppBarAction(key = "search", visible = searchEnabled) { visible ->
                            search.SearchAction(
                                contentDescription = YumeTxt.Component.Editor.Action.Search,
                                enabled = visible,
                            )
                        },
                        AppBarAction(key = "action", visible = true) { _ ->
                            if (providers != null) {
                                UpdateAllAction(providers)
                                return@AppBarAction
                            }
                            AppBarIconButton(
                                onClick = { sortExpanded = true },
                                modifier = Modifier.glasmioMenuAnchor(sortAnchor) { sortExpanded = true },
                            ) {
                                AppIcon(
                                    imageVector = Lucide.ListFilter,
                                    contentDescription = YumeTxt.Proxy.Action.Sort,
                                )
                                GlasmioMenu(
                                    expanded = sortExpanded,
                                    onExpandedChange = { sortExpanded = it },
                                    itemCount = ProxySortModes.size + 1,
                                    separatorCount = 1,
                                    menuAnchorState = sortAnchor,
                                    expandFromAnchor = Alignment.End,
                                    externalAnchorBounds = sortAnchor.liveBounds,
                                    anchor = {},
                                ) { menuBackdrop, close ->
                                    ProxySortModes.forEach { mode ->
                                        GlasmioMenuItem(
                                            title = mode.displayName,
                                            onClick = {
                                                if (mode != sortMode) onSortSelected(mode)
                                                close()
                                            },
                                            checked = mode == sortMode,
                                            backdrop = menuBackdrop,
                                        )
                                    }
                                    GlasmioMenuSeparator()
                                    GlasmioMenuItem(
                                        title = YumeTxt.Proxy.Action.ShowGroupTabs,
                                        onClick = {
                                            onShowGroupTabsChange(!showGroupTabs)
                                            close()
                                        },
                                        checked = showGroupTabs,
                                        backdrop = menuBackdrop,
                                    )
                                }
                            }
                        },
                    )
            )
        },
    )
}

@Composable
private fun UpdateAllAction(viewModel: ProvidersViewModel) {
    val state by viewModel.uiState.collectAsState()
    val providers = state.providers
    val hasHttp = remember(providers) { providers.any { it.vehicleType == Provider.VehicleType.HTTP } }
    AppBarIconButton(
        onClick = viewModel::updateAllProviders,
        enabled =
            state.runtime.running &&
                hasHttp &&
                !state.isLoading &&
                !state.isUpdatingAll &&
                state.updatingProviders.isEmpty(),
    ) {
        AppIcon(
            imageVector = Lucide.CloudDownload,
            contentDescription = YumeTxt.Providers.Action.UpdateAll,
        )
    }
}
