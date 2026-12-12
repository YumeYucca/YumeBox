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

import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.component.TopBar
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ListChevronsUpDown
import com.github.yumeyucca.yumebox.presentation.search.SearchPagerState
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

/**
 * 顶栏只做 chrome:菜单锚点留在页面根。策略组和节点组的切换在分组列表里,不进顶栏——`bottomContent` 的高度会计进大标题的折叠量,tab 会跟着被顶上去。
 *
 * 测速等页面命令在导航栏尾部的独立操作里,顶栏只留这一枚菜单触发钮。
 */
@Composable
internal fun ProxyTopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    // 菜单的锚点与展开态留在页面根,这里只负责触发。
    menuAnchor: AppPopupAnchor,
    onMenuClick: () -> Unit,
    // 非空时顶栏带玻璃搜索按钮,并在搜索模式下淡出。
    search: SearchPagerState? = null,
) {
    TopBar(
        title = title,
        scrollBehavior = scrollBehavior,
        search = search,
        actions = {
            AppIconButton(
                onClick = onMenuClick,
                style = AppIconButtonStyle.Glass,
                modifier =
                    Modifier.appPopupAnchor(
                        anchor = menuAnchor,
                        cornerRadius = AppGlassDefaults.ButtonSize / 2,
                        floating = scrollBehavior.contentOffset < -1f,
                    ),
            ) {
                AppIcon(
                    imageVector = Yume.ListChevronsUpDown,
                    contentDescription = YumeTxt.Proxy.Action.Sort,
                    modifier = Modifier.size(UiDp.dp22).appPopupAnchorContent(menuAnchor),
                    tint = AppTheme.scheme.content,
                )
            }
        },
    )
}
