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
import androidx.compose.ui.graphics.toArgb
import com.materialkolor.palettes.TonalPalette
import top.yukonga.miuix.kmp.theme.Colors
import top.yukonga.miuix.kmp.theme.MiuixTheme
import top.yukonga.miuix.kmp.theme.darkColorScheme
import top.yukonga.miuix.kmp.theme.lightColorScheme

data class LogLevelColors(
    val debug: Color = Color(0xFF9E9E9E),
    val warning: Color = Color(0xFFFF9800),
    val error: Color = Color(0xFFF44336),
    val neutral: Color = Color(0xFF9E9E9E),
)

data class LatencyColors(
    val fast: ToneColors = ToneColors(light = Color(0xFF0E7A34), dark = Color(0xFF4AD394)),
    val moderate: ToneColors = ToneColors(light = Color(0xFFB87900), dark = Color(0xFFF0B84A)),
    val slow: ToneColors = ToneColors(light = Color(0xFFD9480F), dark = Color(0xFFFF7A59)),
    val timeout: ToneColors = ToneColors(light = Color(0xFF9C9CA3), dark = Color(0xFF9C9CA3)),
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

/** Default theme seed for the accent colour scheme. */
const val DEFAULT_THEME_SEED_ARGB: Long = 0xFF007339L

private val nodeTagTones =
    Color(DEFAULT_THEME_SEED_ARGB).let { seed ->
        ToneColors(
            light = seed.copy(red = seed.red * .95f, green = seed.green * .95f, blue = seed.blue * .95f),
            dark = seed,
        )
    }

@Composable fun nodeTagColor(): Color = nodeTagTones.resolve()

fun colorFromArgb(argb: Long): Color = Color(argb.toInt())

fun colorToArgbLong(color: Color): Long = color.toArgb().toLong()

/**
 * 取色只建一次色调板。[accent] 保留种子的色相和彩度，按钮和强调色从它取样。[quiet] 把彩度压到 12，容器和次级文字只带色相。[muted] 压到 6，禁用态接近中性。色调值是 Material 的 tone，0
 * 最暗、100 最亮。
 */
private class SeedTones(seed: Int) {
    val accent: TonalPalette = TonalPalette.fromInt(seed)
    val quiet: TonalPalette = TonalPalette.fromHueAndChroma(accent.hue, accent.chroma.coerceAtMost(12.0))
    val muted: TonalPalette = TonalPalette.fromHueAndChroma(accent.hue, accent.chroma.coerceAtMost(6.0))

    fun tone(palette: TonalPalette, tone: Int): Color = Color(palette.tone(tone))
}

/** 一个亮度下一组 tone。容器走 [SeedTones.quiet]，禁用态走 [SeedTones.muted]，其余走 [SeedTones.accent]。 */
private data class AccentTones(
    val primary: Int,
    val onPrimary: Int,
    val primaryVariant: Int,
    val onPrimaryVariant: Int,
    val container: Int,
    val onContainer: Int,
    val tertiary: Int,
    val onTertiary: Int,
    val tertiaryVariant: Int,
    val onBackground: Int,
    val disabled: Int,
    val onDisabled: Int,
    val disabledButton: Int,
    val disabledSlider: Int,
)

private val lightAccentTones = AccentTones(40, 100, 30, 95, 90, 10, 95, 10, 90, 30, 70, 100, 75, 80)

private val darkAccentTones = AccentTones(80, 20, 70, 10, 30, 90, 20, 90, 25, 80, 40, 80, 35, 45)

/**
 * 在 Miuix 默认方案上盖一层种子色。表面、背景、错误色保持库默认值，只替换强调色及其容器和禁用态。
 *
 * 每次调用都新建一份 [Colors]：Miuix 的方案是可变的，不能把同一份实例交给多个组合。色调板随种子新建。
 */
internal fun seedColorScheme(
    isDark: Boolean,
    seedArgb: Long = DEFAULT_THEME_SEED_ARGB,
): Colors {
    val tones = if (isDark) darkAccentTones else lightAccentTones
    val seed = SeedTones(seedArgb.toInt())
    return (if (isDark) darkColorScheme() else lightColorScheme()).copy(
        primary = seed.tone(seed.accent, tones.primary),
        onPrimary = seed.tone(seed.accent, tones.onPrimary),
        primaryVariant = seed.tone(seed.accent, tones.primaryVariant),
        onPrimaryVariant = seed.tone(seed.accent, tones.onPrimaryVariant),
        primaryContainer = seed.tone(seed.quiet, tones.container),
        onPrimaryContainer = seed.tone(seed.quiet, tones.onContainer),
        tertiaryContainer = seed.tone(seed.quiet, tones.tertiary),
        onTertiaryContainer = seed.tone(seed.quiet, tones.onTertiary),
        tertiaryContainerVariant = seed.tone(seed.quiet, tones.tertiaryVariant),
        onBackgroundVariant = seed.tone(seed.quiet, tones.onBackground),
        disabledPrimary = seed.tone(seed.muted, tones.disabled),
        disabledOnPrimary = seed.tone(seed.muted, tones.onDisabled),
        disabledPrimaryButton = seed.tone(seed.muted, tones.disabledButton),
        disabledOnPrimaryButton = seed.tone(seed.muted, tones.onDisabled),
        disabledPrimarySlider = seed.tone(seed.muted, tones.disabledSlider),
    )
}
