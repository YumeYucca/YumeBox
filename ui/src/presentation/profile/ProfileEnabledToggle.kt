/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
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

package com.github.yumeyucca.yumebox.presentation.profile

import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.yumeyucca.lucide.CircleCheck
import io.github.yumeyucca.lucide.CircleDashed
import io.github.yumeyucca.lucide.Lucide

/** Enable toggle badge in the top-right corner of a profile card. */
@Composable
internal fun ProfileEnabledToggle(
    isActive: Boolean,
    enabled: Boolean,
    activeColor: Color,
    onToggle: () -> Unit,
    modifier: Modifier = Modifier,
) {
    ProfileEnabledToggleVisual(
        isActive = isActive,
        enabled = enabled,
        activeColor = activeColor,
        modifier =
            modifier.toggleable(
                value = isActive,
                enabled = enabled,
                role = Role.Switch,
                interactionSource = remember { MutableInteractionSource() },
                indication = null,
                onValueChange = { onToggle() },
            ),
    )
}

@Composable
internal fun ProfileEnabledToggleVisual(
    isActive: Boolean,
    enabled: Boolean,
    activeColor: Color,
    modifier: Modifier = Modifier,
) {
    val colorScheme = AppTheme.scheme
    val strings = YumeTxt.Component.ProfileCard

    Box(
        modifier = modifier.size(UiDp.dp28).clip(CircleShape).alpha(if (enabled) 1f else 0.45f),
        contentAlignment = Alignment.Center,
    ) {
        AppIcon(
            imageVector = if (isActive) Lucide.CircleCheck else Lucide.CircleDashed,
            contentDescription = if (isActive) strings.CurrentProfile else strings.NotEnabled,
            tint = if (isActive) activeColor else colorScheme.secondaryContent,
            modifier = Modifier.size(UiDp.dp22),
        )
    }
}
