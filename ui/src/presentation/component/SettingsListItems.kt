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

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ArrowRight
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

private val LocalSettingsItemShape = compositionLocalOf<Shape> { RoundedCornerShape(24.dp) }

private val SettingsSegmentOuterRadius = 24.dp
private val SettingsSegmentInnerRadius = 4.dp
private val SettingsSegmentGap = 2.dp

/**
 * KSU-style settings group. The separation between rows is intentional whitespace, not a divider: outer rows use 24dp
 * corners and inner rows use 4dp corners.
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
            CompositionLocalProvider(LocalSettingsItemShape provides shape) { itemContent() }
        }
    }
}

/**
 * One-line settings item with a leading icon and trailing chevron.
 *
 * The item has no card of its own: its background and shape come from the surrounding segmented column, matching
 * KernelSU's `SegmentedListItem` layout.
 */
@Composable
fun SettingsListItem(
    icon: ImageVector,
    title: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    trailingContent: (@Composable () -> Unit)? = null,
) {
    Box(
        modifier =
            modifier
                .fillMaxWidth()
                .clip(LocalSettingsItemShape.current)
                .background(AppTheme.scheme.surfaceContainer)
                .clickable(onClick = onClick)
                .padding(horizontal = UiDp.dp16, vertical = UiDp.dp12)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp12),
        ) {
            AppIcon(
                imageVector = icon,
                contentDescription = null,
                tint = AppTheme.scheme.content,
                modifier = Modifier.size(UiDp.dp24),
            )
            AppText(
                text = title,
                modifier = Modifier.weight(1f),
                color = AppTheme.scheme.content,
                fontWeight = FontWeight.SemiBold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            trailingContent?.invoke()
            AppIcon(
                imageVector = Yume.ArrowRight,
                contentDescription = null,
                tint = AppTheme.scheme.tertiaryContent,
                modifier = Modifier.size(UiDp.dp24),
            )
        }
    }
}
