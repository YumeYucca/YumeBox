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
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppGlassDefaults
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppPopupAnchor
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.TopBar
import com.github.yumeyucca.yumebox.presentation.component.appPopupAnchor
import com.github.yumeyucca.yumebox.presentation.component.appPopupAnchorContent
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ListChevronsUpDown
import com.github.yumeyucca.yumebox.presentation.search.SearchPagerState

/** Proxy uses system back only. Search and sort share the trailing group. */
@Composable
internal fun ProxyTopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    menuAnchor: AppPopupAnchor,
    onMenuClick: () -> Unit,
    search: SearchPagerState? = null,
) {
    TopBar(
        title = title,
        onBack = null,
        scrollBehavior = scrollBehavior,
        search = search,
        actions = {
            AppBarIconButton(
                onClick = onMenuClick,
                modifier =
                    Modifier.appPopupAnchor(
                        anchor = menuAnchor,
                        cornerRadius = AppGlassDefaults.ButtonSize / 2,
                        floating = scrollBehavior.isContentScrolled,
                    ),
            ) {
                AppIcon(
                    imageVector = Yume.ListChevronsUpDown,
                    contentDescription = YumeTxt.Proxy.Action.Sort,
                    modifier = Modifier.appPopupAnchorContent(menuAnchor),
                )
            }
        },
    )
}
