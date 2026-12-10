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

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.SearchPagerState
import com.github.yumeyucca.yumebox.presentation.component.TopBar
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ListChevronsUpDown
import com.github.yumeyucca.yumebox.presentation.icon.yume.Speed
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.basic.ScrollBehavior
import top.yukonga.miuix.kmp.glass.GlassIconButton
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.glass.glassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchorContent
import top.yukonga.miuix.kmp.theme.MiuixTheme

/**
 * 顶栏只做 chrome:"更多"按钮带着页面根提供的 [menuAnchor],弹窗本体由页面根组合(顶栏会裁掉自己的内容)。
 *
 * 测速等页面命令在导航栏尾部的独立操作里,顶栏只留这一枚菜单触发钮。
 */
@Composable
internal fun ProxyTopBar(
    title: String,
    scrollBehavior: ScrollBehavior,
    // 菜单的锚点与展开态留在页面根,这里只负责触发。
    menuAnchor: GlassPopupAnchor,
    onMenuClick: () -> Unit,
    // 非空时顶栏带玻璃搜索按钮,并在搜索模式下淡出。
    search: SearchPagerState? = null,
) {
    TopBar(
        title = title,
        scrollBehavior = scrollBehavior,
        search = search,
        actions = {
            GlassIconButton(
                onClick = onMenuClick,
                modifier =
                    Modifier.glassPopupAnchor(
                        anchor = menuAnchor,
                        cornerRadius = GlassTopAppBarDefaults.ButtonSize / 2,
                        floating = true,
                    ),
            ) {
                Icon(
                    imageVector = Yume.ListChevronsUpDown,
                    contentDescription = YumeTxt.Proxy.Action.Sort,
                    modifier = Modifier.size(UiDp.dp22).glassPopupAnchorContent(menuAnchor),
                    tint = MiuixTheme.colorScheme.onSurface,
                )
            }
        },
    )
}
