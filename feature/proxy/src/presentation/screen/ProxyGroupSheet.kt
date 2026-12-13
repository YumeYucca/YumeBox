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

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.DpSize
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheet
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.LazyGroupedRow
import com.github.yumeyucca.yumebox.presentation.component.appOverScrollVertical
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeGroupIcon
import com.github.yumeyucca.yumebox.presentation.screen.node.rememberProxyGroupIconUri
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.core.LocalGlassColors
import io.github.neoruaa.glasmio.core.LocalGroupedListIconColor
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioSegmentedControl
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide

/** The accessory opens the selected group's section. Row indices are local to that section. */
@Composable
internal fun ProxyGroupSheet(
    show: Boolean,
    sections: List<ProxyGroupSection>,
    activeGroupName: String?,
    onSelect: (ProxyGroupInfo) -> Unit,
    onDismiss: () -> Unit,
) {
    val currentSection =
        remember(sections, activeGroupName) {
            sections
                .indexOfFirst { section -> section.groups.any { it.name == activeGroupName } }
                .coerceAtLeast(0)
        }
    var selectedSection by
        rememberSaveable(activeGroupName, currentSection) { mutableIntStateOf(currentSection) }
    val index = selectedSection.takeIf { it in sections.indices } ?: currentSection
    val activeSection = sections.getOrNull(index)
    val listState = rememberLazyListState()
    LaunchedEffect(show, index, activeGroupName, sections.size) {
        if (!show || activeSection == null) return@LaunchedEffect
        val row = activeSection.groups.indexOfFirst { it.name == activeGroupName }
        listState.requestScrollToItem((row - 1).coerceAtLeast(0))
    }

    AppBottomSheet(
        show = show,
        title = YumeTxt.Proxy.Group.Title,
        startAction = null,
        onDismissRequest = onDismiss,
        sheetState = rememberGlasmioSheetState(skipPartiallyExpanded = false),
        insideMargin = DpSize.Zero,
        scrollable = false,
        tabs = {
            if (sections.size > 1) {
                GlasmioSegmentedControl(
                    items = sections.mapIndexed { tab, section -> tab to section.title },
                    selected = index,
                    onSelected = { selectedSection = it },
                    modifier =
                        Modifier.fillMaxWidth()
                            .padding(horizontal = UiDp.dp12, vertical = UiDp.dp8),
                )
            }
        },
    ) {
        LazyColumn(
            state = listState,
            modifier = Modifier.fillMaxSize().appOverScrollVertical(),
            contentPadding = PaddingValues(UiDp.dp12),
            overscrollEffect = null,
        ) {
            activeSection?.let { section ->
                itemsIndexed(
                    items = section.groups,
                    key = { _, group -> "group:${group.type}:${group.name}" },
                    contentType = { _, _ -> "group" },
                ) { row, group ->
                    val checked = group.name == activeGroupName
                    LazyGroupedRow(index = row, count = section.groups.size) {
                        GlasmioListRow(
                            title = group.name,
                            modifier = Modifier.semantics { selected = checked },
                            leading = {
                                NodeGroupIcon(
                                    iconUri = rememberProxyGroupIconUri(group),
                                    modifier =
                                        Modifier.size(UiDp.dp28).clip(RoundedCornerShape(UiDp.dp8)),
                                )
                            },
                            showTopSeparator = row > 0,
                            showDisclosure = false,
                            trailing = {
                                if (checked) {
                                    AppIcon(
                                        imageVector = Lucide.Check,
                                        contentDescription = null,
                                        modifier = Modifier.size(UiDp.dp20),
                                        tint =
                                            LocalGroupedListIconColor.current
                                                ?: LocalGlassColors.current.content,
                                    )
                                }
                            },
                            onClick = { onSelect(group) },
                        )
                    }
                }
            }
        }
    }
}
