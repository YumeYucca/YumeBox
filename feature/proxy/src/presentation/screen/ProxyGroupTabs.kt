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
 */

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.scrollable
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.presentation.component.AppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.component.SegmentedTabRow
import com.github.yumeyucca.yumebox.presentation.component.appPageScroll
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import kotlin.math.roundToInt

internal const val ProxyTabsKey = "__proxy_category_tabs__"
private val TabHeight = UiDp.dp40

/** Height of the docked tabs row, the clearance a bottom-docked overlay needs to stay off it. */
internal val ProxyTabRowHeight: Dp = TabHeight + ProxyRowInset

/** Only the space for the tabs travels with each page. */
internal fun LazyListScope.proxyTabsSlot() {
    item(key = ProxyTabsKey) { Spacer(Modifier.height(ProxyTabRowHeight)) }
}

/** One row inside the body capture, outside both the pager and the group/detail transition. */
@Composable
internal fun ProxyGroupTabs(
    labels: List<String>,
    selectedIndex: Int,
    onSelect: (Int) -> Unit,
    listState: LazyListState,
    scrollBehavior: AppScrollBehavior,
) {
    Layout(
        content = {
            SegmentedTabRow(
                tabs = labels,
                selectedTabIndex = selectedIndex,
                onTabSelected = onSelect,
                tabHeight = TabHeight,
                showShadow = false,
                modifier =
                    Modifier.background(AppTheme.scheme.surface)
                        .appPageScroll(scrollBehavior, listState)
                        .scrollable(state = listState, orientation = Orientation.Vertical, reverseDirection = true)
                        .padding(horizontal = AppTheme.spacing.screenHorizontal),
            )
        }
    ) { measurables, constraints ->
        val row = measurables.single().measure(constraints.copy(minHeight = 0))
        layout(row.width, constraints.maxHeight) {
            val info = listState.layoutInfo
            val slot = info.visibleItemsInfo.firstOrNull()
            if (slot?.key == ProxyTabsKey) {
                val y = slot.offset - info.viewportStartOffset + scrollBehavior.overscrollOffset.roundToInt()
                row.placeRelative(0, y)
            }
        }
    }
}
