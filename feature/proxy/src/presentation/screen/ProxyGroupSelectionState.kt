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
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo

/**
 * 选中分组的唯一可变入口。
 *
 * 手机页把它存在 `rememberSaveable` 里,分栏 shell 把它交给 ViewModel,两侧只是同一个 holder 的两种构造。页面不再区分"选中项由谁托管"。
 */
@Stable
class SelectedGroupController
internal constructor(
    private val nameState: State<String?>,
    private val onSelect: (String?) -> Unit,
) {
    val name: String?
        get() = nameState.value

    fun selectGroup(group: ProxyGroupInfo) {
        onSelect(group.name)
    }
}

/** 页面自己保存选中项(手机页)。 */
@Composable
fun rememberSelectedGroupController(): SelectedGroupController {
    val nameState = rememberSaveable { mutableStateOf<String?>(null) }
    return remember(nameState) { SelectedGroupController(nameState) { next -> nameState.value = next } }
}

/** 选中项由调用方托管(分栏 shell 共享 ViewModel)。 */
@Composable
fun rememberSelectedGroupController(
    name: String?,
    onSelect: (String?) -> Unit,
): SelectedGroupController {
    val latestOnSelect by rememberUpdatedState(onSelect)
    val nameState = rememberUpdatedState(name)
    return remember { SelectedGroupController(nameState) { next -> latestOnSelect(next) } }
}

/**
 * The group the page renders: the controller's selection while it still exists in [proxyGroups], otherwise the first
 * group. Missing or stale selections are written back so the split panes, the switcher bar and the picker sheet never
 * disagree about what is open.
 */
@Composable
internal fun rememberActiveProxyGroup(
    proxyGroups: List<ProxyGroupInfo>,
    controller: SelectedGroupController,
): ProxyGroupInfo? {
    val name = controller.name
    val selected =
        remember(name, proxyGroups) {
            name?.let { groupName -> proxyGroups.firstOrNull { group -> group.name == groupName } }
        }
    LaunchedEffect(controller, selected, proxyGroups) {
        if (proxyGroups.isNotEmpty() && selected == null) {
            controller.selectGroup(proxyGroups.first())
        }
    }
    return selected ?: proxyGroups.firstOrNull()
}
