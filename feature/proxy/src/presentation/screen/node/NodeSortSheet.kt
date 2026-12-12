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

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.presentation.screen.node

import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.ProxySortMode
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheet
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheetConfirmAction
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide

internal val NodeSortModes = listOf(ProxySortMode.DEFAULT, ProxySortMode.BY_NAME, ProxySortMode.BY_LATENCY)

/**
 * The sort modes as the notification-settings choice list: rows stage [draft] and the header's check confirms it, so
 * opening and dismissing without confirming leaves the current sort untouched. Rows carry a trailing check only, as the
 * notification options list does; a leading icon would add a second glyph per row.
 */
@Composable
internal fun NodeSortSheet(
    show: Boolean,
    sortMode: ProxySortMode,
    onSortSelected: (ProxySortMode) -> Unit,
    onDismiss: () -> Unit,
) {
    var draft by remember(show) { mutableStateOf(sortMode) }
    AppBottomSheet(
        show = show,
        title = YumeTxt.Proxy.Action.Sort,
        onDismissRequest = onDismiss,
        endAction = {
            AppBottomSheetConfirmAction(
                onClick = {
                    if (draft != sortMode) onSortSelected(draft)
                    onDismiss()
                },
            )
        },
    ) {
        GlasmioGroupedList {
            NodeSortModes.forEachIndexed { index, mode ->
                val selected = mode == draft
                GlasmioListRow(
                    title = mode.displayName,
                    modifier =
                        Modifier.semantics {
                            role = Role.RadioButton
                            this.selected = selected
                        },
                    trailing = {
                        if (selected) {
                            AppIcon(
                                Lucide.Check,
                                contentDescription = null,
                                modifier = Modifier.size(20.dp),
                                tint = GlasmioTheme.colors.content,
                            )
                        }
                    },
                    showDisclosure = false,
                    showTopSeparator = index > 0,
                    onClick = { draft = mode },
                )
            }
        }
    }
}
