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

@file:Suppress("UnusedSymbol")

package com.github.yumeyucca.yumebox.presentation.theme

import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance
import top.yukonga.miuix.kmp.theme.MiuixTheme

data class LogLevelColors(
    val debug: Color = Color(0xFF9E9E9E),
    val warning: Color = Color(0xFFFF9800),
    val error: Color = Color(0xFFF44336),
    val neutral: Color = Color(0xFF9E9E9E),
)

data class LatencyColors(
    val fast: Color = Color(0xFF007906),
    val moderate: Color = Color(0xFFFFB300),
    val slow: Color = Color(0xFFE53935),
    val timeout: Color = Color(0xFF9E9E9E),
)

data class ProtocolColors(
    val tcp: Color = Color(0xFF2196F3),
    val udp: Color = Color(0xFF4CAF50),
    val http: Color = Color(0xFF9E9E9E),
    val https: Color = Color(0xFF00BCD4),
    val unknown: Color = Color(0xFF9E9E9E),
)

data class ConnectionColors(
    val chainArrow: Color = Color(0xFF6B7280),
    val chainInactiveText: Color = Color(0xFF6B7280),
    val chainActive: Color = Color(0xFF00BFA5),
)

data class StatusColors(
    val destructive: Color = Color(0xFFFF3B30),
    val destructiveContainer: Color = Color(0x1AFF3B30),
)

data class StateColors(
    val subtleDivider: Color = Color(0xFFC7C7CC),
    val neutralPlaceholderBackground: Color = Color(0xFFE0E0E0),
    /** Neutral container behind selectable profile / node chrome. */
    val inactiveSurface: ToneColors = ToneColors(light = Color(0xFFF7F7F7), dark = Color(0xFF131415)),
)

/** A palette entry that resolves to a different colour per theme brightness. */
data class ToneColors(
    val light: Color,
    val dark: Color,
)

data class MoeColors(
    val pingExcellent: Color = Color(0xFF0E7A34),
    val pingWarning: Color = Color(0xFFB87900),
)

/**
 * Colours the text-selection action menu paints over the code surface. The editor's own syntax/background palette lives
 * in `feature/editor` (CursorPalette); do not mirror it here.
 */
data class EditorColors(
    val darkTextActionBackground: Color = Color(0xFF2D2D2D),
    val darkTextActionIcon: Color = Color(0xFFD4D4D4),
    val lightTextActionBackground: Color = Color(0xFFF0F0F0),
    val lightTextActionIcon: Color = Color(0xFF333333),
)

data class AppColors(
    val logLevel: LogLevelColors = LogLevelColors(),
    val latency: LatencyColors = LatencyColors(),
    val protocol: ProtocolColors = ProtocolColors(),
    val connection: ConnectionColors = ConnectionColors(),
    val status: StatusColors = StatusColors(),
    val state: StateColors = StateColors(),
    val title: ToneColors = ToneColors(light = Color(0xFF636363), dark = Color(0xFF9E9E9E)),
    val moe: MoeColors = MoeColors(),
    val editor: EditorColors = EditorColors(),
)

/** 当前主题是否处于暗色模式（以背景亮度为准）。 */
@Composable fun isDarkTheme(): Boolean = isDarkSurface(MiuixTheme.colorScheme.background)

/**
 * 绘制在 [color] 上的内容是否需要浅色前景。
 *
 * 用于任意表面色（例如壁纸推导色、首页内容底色）。若该颜色本身就是主题背景，请改用 [isDarkTheme]。
 */
fun isDarkSurface(color: Color): Boolean = color.luminance() < 0.5f

/** 按当前主题明暗取用该调色板条目。 */
@Composable fun ToneColors.resolve(): Color = if (isDarkTheme()) dark else light

/** 可选卡片（配置 / 节点）共用的中性底色。 */
@Composable fun inactiveSurfaceColor(): Color = AppTheme.colors.state.inactiveSurface.resolve()
