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

package com.github.yumeyucca.yumebox.screen.moe

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme

/** Shared color roles the guide mockups derive from the theme — one place instead of a block per composable. */
internal data class MockupPalette(
    val mask: Color,
    val maskStrong: Color,
    val recessed: Color,
    val onHero: Color,
    val frameBorder: Color,
    val cardVariant: Color,
    val surface: Color,
)

@Composable
internal fun mockupPalette(): MockupPalette {
    val opacity = AppTheme.opacity
    return MockupPalette(
        mask = AppTheme.scheme.content.copy(alpha = opacity.subtle),
        maskStrong = AppTheme.scheme.content.copy(alpha = opacity.subtleStrong),
        recessed = AppTheme.scheme.content.copy(alpha = opacity.verySubtle),
        onHero = AppTheme.scheme.surface.copy(alpha = opacity.secondaryText),
        frameBorder = AppTheme.scheme.outline.copy(alpha = opacity.surfaceSoft),
        cardVariant = AppTheme.scheme.surfaceVariant.copy(alpha = opacity.surfaceVariant),
        surface = AppTheme.scheme.surface,
    )
}

/** The rounded phone-frame shell all three mockups draw before their inner content. */
@Composable
internal fun MockupPhoneFrame(
    palette: MockupPalette,
    modifier: Modifier = Modifier,
    content: @Composable BoxScope.() -> Unit,
) {
    // Cap height so the guide dialog never overflows on tablets / landscape.
    // Portrait phone aspect (~0.46 w/h) is preserved within that cap.
    val density = LocalDensity.current
    val maxFrameHeight = with(density) { minOf(240.dp, (LocalWindowInfo.current.containerSize.height * 0.34f).toDp()) }
    BoxWithConstraints(
        modifier = modifier.fillMaxWidth(),
        contentAlignment = Alignment.Center,
    ) {
        val preferredWidth = maxWidth * 0.64f
        val heightFromWidth = preferredWidth / 0.46f
        val frameHeight = minOf(heightFromWidth, maxFrameHeight)
        val frameWidth = frameHeight * 0.46f
        Box(
            modifier =
                Modifier.width(frameWidth)
                    .height(frameHeight)
                    .clip(RoundedCornerShape(22.dp))
                    .background(palette.surface)
                    .border(1.5.dp, palette.frameBorder, RoundedCornerShape(22.dp))
                    .padding(7.dp),
            content = content,
        )
    }
}
