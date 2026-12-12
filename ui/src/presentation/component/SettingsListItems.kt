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
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 *
 */

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Shape
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

internal val LocalSettingsSegmentShape = compositionLocalOf<Shape?> { null }

private val SettingsSegmentOuterRadius = UiDp.dp24
private val SettingsSegmentInnerRadius = UiDp.dp4
private val SettingsSegmentGap = UiDp.dp2

/**
 * KSU-style Material 3 settings group. The separation between rows is intentional whitespace, not a divider: outer rows
 * use 24dp corners and inner rows use 4dp corners.
 */
@Composable
fun SettingsSegmentedColumn(
    modifier: Modifier = Modifier,
    content: List<@Composable () -> Unit>,
) {
    if (content.isEmpty()) return

    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(SettingsSegmentGap),
    ) {
        content.forEachIndexed { index, itemContent ->
            val shape =
                RoundedCornerShape(
                    topStart = if (index == 0) SettingsSegmentOuterRadius else SettingsSegmentInnerRadius,
                    topEnd = if (index == 0) SettingsSegmentOuterRadius else SettingsSegmentInnerRadius,
                    bottomStart =
                        if (index == content.lastIndex) SettingsSegmentOuterRadius else SettingsSegmentInnerRadius,
                    bottomEnd =
                        if (index == content.lastIndex) SettingsSegmentOuterRadius else SettingsSegmentInnerRadius,
                )
            CompositionLocalProvider(LocalSettingsSegmentShape provides shape) { itemContent() }
        }
    }
}
