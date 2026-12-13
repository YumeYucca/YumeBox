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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.kyant.capsule.ContinuousRoundedRectangle
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.glasmioGroupedListBackground

private val GroupedRowSingleShape = ContinuousRoundedRectangle(26.dp)
private val GroupedRowTopShape = ContinuousRoundedRectangle(topStart = 26.dp, topEnd = 26.dp)
private val GroupedRowBottomShape =
    ContinuousRoundedRectangle(bottomStart = 26.dp, bottomEnd = 26.dp)
private val GroupedRowMiddleShape = ContinuousRoundedRectangle(0.dp)

private fun groupedRowShape(index: Int, lastIndex: Int): ContinuousRoundedRectangle =
    when {
        index == 0 && index == lastIndex -> GroupedRowSingleShape
        index == 0 -> GroupedRowTopShape
        index == lastIndex -> GroupedRowBottomShape
        else -> GroupedRowMiddleShape
    }

/** Rounds only the outer corners of a group whose rows are separate lazy items. */
@Composable
fun LazyGroupedRow(
    index: Int,
    count: Int,
    modifier: Modifier = Modifier,
    content: @Composable ColumnScope.() -> Unit,
) {
    GlasmioGroupedList(
        modifier = modifier.glasmioGroupedListBackground(groupedRowShape(index, count - 1)),
        framed = false,
        content = content,
    )
}
