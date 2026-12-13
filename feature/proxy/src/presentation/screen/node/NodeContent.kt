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

package com.github.yumeyucca.yumebox.presentation.screen.node

import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.core.model.Proxy
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.domain.model.isSelectable
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

/** 节点行的唯一点击语义:可选中分组点击即选中;不可选中的分组(自动选择/负载均衡)没有可选 目标,点击改测速。分组页、sheet 页和多列网格共用这一份,不再各写一遍 if。 */
internal fun nodeClickHandler(
    group: ProxyGroupInfo,
    onSelectProxy: (String) -> Unit,
    onTestDelay: () -> Unit,
): (String) -> Unit = { proxyName ->
    if (group.isSelectable) {
        onSelectProxy(proxyName)
    } else {
        onTestDelay()
    }
}

/** One node card per proxy, keyed by name, with the page's vertical gutter between rows. */
internal fun LazyListScope.nodeCardItems(
    proxies: List<Proxy>,
    selectedProxyName: String,
    onProxyClick: ((String) -> Unit)? = null,
    onProxyTest: ((String) -> Unit)? = null,
    testingProxyNames: Set<String> = emptySet(),
    itemVerticalPadding: Dp = UiDp.dp0,
) {
    itemsIndexed(
        items = proxies,
        key = { _, proxy -> proxy.name },
        contentType = { _, _ -> "NodeCard1" },
    ) { _, proxy ->
        NodeCard(
            proxy = proxy,
            isSelected = proxy.name == selectedProxyName,
            onClick = onProxyClick,
            onTestClick = onProxyTest,
            isDelayTesting = testingProxyNames.contains(proxy.name),
            showCountryFlag = true,
            modifier = Modifier.animateItem().padding(vertical = itemVerticalPadding),
        )
    }
}
