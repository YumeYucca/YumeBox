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
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiSp

/**
 * The one pill chip: a tinted capsule with a small label and an optional leading slot. Every tag, keyword and status
 * label goes through here, so the shape, type and padding change in one place.
 */
@Composable
fun AppChip(
    text: String,
    modifier: Modifier = Modifier,
    color: Color = AppTheme.scheme.accent,
    background: Color = color.copy(alpha = AppTheme.opacity.subtle),
    onClick: (() -> Unit)? = null,
    enabled: Boolean = true,
    leading: (@Composable () -> Unit)? = null,
) {
    val spacing = AppTheme.spacing
    val capsule =
        Modifier.clip(RoundedCornerShape(AppTheme.radii.full)).background(background).let { base ->
            if (onClick == null) base
            else {
                base.clickable(
                    interactionSource = remember { MutableInteractionSource() },
                    indication = appSinkFeedback(),
                    enabled = enabled,
                    onClick = onClick,
                )
            }
        }
    Row(
        modifier = modifier.then(capsule).padding(horizontal = spacing.space4, vertical = spacing.space2),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(spacing.space2),
    ) {
        leading?.invoke()
        AppText(text = text, style = AppTheme.type.footnote1.copy(fontSize = UiSp.sp10), color = color)
    }
}
