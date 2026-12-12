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
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.ProxySortMode
import com.github.yumeyucca.yumebox.presentation.component.AnimatedAppBarAction
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.TopBar
import com.github.yumeyucca.yumebox.presentation.search.PageSearchState
import com.github.yumeyucca.yumebox.presentation.search.SearchAction
import io.github.neoruaa.glasmio.glass.glasmioMenuAnchor
import io.github.neoruaa.glasmio.glass.rememberGlasmioMenuAnchorState
import io.github.neoruaa.glasmio.ui.GlasmioMenu
import io.github.neoruaa.glasmio.ui.GlasmioMenuItem
import io.github.yumeyucca.lucide.Gift
import io.github.yumeyucca.lucide.ListFilter
import io.github.yumeyucca.lucide.Lucide

private val ProxySortModes = listOf(ProxySortMode.DEFAULT, ProxySortMode.BY_NAME, ProxySortMode.BY_LATENCY)

/** Proxy actions share one trailing group; optional actions animate in place as the page context changes. */
@Composable
internal fun ProxyTopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    sortMode: ProxySortMode,
    onSortSelected: (ProxySortMode) -> Unit,
    onResourcesClick: (() -> Unit)?,
    search: PageSearchState? = null,
    searchEnabled: Boolean = true,
) {
    var sortExpanded by remember { mutableStateOf(false) }
    val sortAnchor = rememberGlasmioMenuAnchorState()
    TopBar(
        title = title,
        scrollBehavior = scrollBehavior,
        actions = {
            AnimatedAppBarAction(visible = searchEnabled && search != null) { size ->
                search?.SearchAction(
                    contentDescription = YumeTxt.Component.Editor.Action.Search,
                    size = size,
                )
            }
            AnimatedAppBarAction(visible = onResourcesClick != null) { size ->
                onResourcesClick?.let { onClick ->
                    AppBarIconButton(onClick = onClick, size = size) {
                        AppIcon(
                            imageVector = Lucide.Gift,
                            contentDescription = YumeTxt.Providers.TabTitle,
                        )
                    }
                }
            }
            AppBarIconButton(
                onClick = { sortExpanded = true },
                modifier = Modifier.glasmioMenuAnchor(sortAnchor) { sortExpanded = true },
            ) {
                AppIcon(
                    imageVector = Lucide.ListFilter,
                    contentDescription = YumeTxt.Proxy.Action.Sort,
                )
                // Composed inside the button so the empty menu anchor adds no slot to the action row. It morphs out of
                // this icon instead of waiting for a dialog window.
                GlasmioMenu(
                    expanded = sortExpanded,
                    onExpandedChange = { sortExpanded = it },
                    itemCount = ProxySortModes.size,
                    menuAnchorState = sortAnchor,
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
                }
            }
        },
    )
}
