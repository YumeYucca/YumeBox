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
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.TopBar
import com.github.yumeyucca.yumebox.presentation.search.PageSearchState
import com.github.yumeyucca.yumebox.presentation.search.SearchAction
import io.github.yumeyucca.lucide.Gift
import io.github.yumeyucca.lucide.ListFilter
import io.github.yumeyucca.lucide.Lucide

/**
 * Proxy uses system back only. Search, resources and sort share the trailing action group; search is always present,
 * so the group list can be searched as well as a node page.
 */
@Composable
internal fun ProxyTopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    onResourcesClick: (() -> Unit)?,
    onSortClick: () -> Unit,
    search: PageSearchState? = null,
    searchEnabled: Boolean = true,
) {
    TopBar(
        title = title,
        scrollBehavior = scrollBehavior,
        actions = {
            if (searchEnabled) search?.SearchAction(YumeTxt.Component.Editor.Action.Search)
            if (onResourcesClick != null) {
                AppBarIconButton(onClick = onResourcesClick) {
                    AppIcon(
                        imageVector = Lucide.Gift,
                        contentDescription = YumeTxt.Providers.TabTitle,
                    )
                }
            }
            AppBarIconButton(onClick = onSortClick) {
                AppIcon(
                    imageVector = Lucide.ListFilter,
                    contentDescription = YumeTxt.Proxy.Action.Sort,
                )
            }
        },
    )
}
