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

package com.github.yumeyucca.yumebox.presentation.theme

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import com.github.yumeyucca.yumebox.core.model.MoeSidebarStyle
import com.github.yumeyucca.yumebox.core.model.MoeSidebarStyle.Blend
import com.github.yumeyucca.yumebox.presentation.component.AppLayerBackdrop
import top.yukonga.miuix.kmp.blur.BlendColorEntry
import top.yukonga.miuix.kmp.blur.BlurBlendMode
import top.yukonga.miuix.kmp.blur.BlurDefaults
import top.yukonga.miuix.kmp.blur.textureBlur

object YumeBlur {
    @Composable
    fun Modifier.glassSurface(backdrop: AppLayerBackdrop, shape: Shape, style: MoeSidebarStyle): Modifier {
        val dark = isDarkTheme()
        val blendColors = remember(style.blend, dark) { style.blend.colors(dark) }
        return textureBlur(
            backdrop = backdrop.delegate,
            shape = shape,
            blurRadius = style.blurRadiusDp,
            noiseCoefficient = style.noiseCoefficient,
            colors =
                BlurDefaults.blurColors(
                    blendColors = blendColors,
                    brightness = style.brightness,
                    contrast = style.contrast,
                    saturation = style.saturation,
                ),
        )
    }

    // Adapted from Miuix v0.9.5-rc06 BlurDemo and ColorBlendToken (Apache-2.0).
    // Copyright 2026, compose-miuix-ui contributors
    private fun Blend.colors(dark: Boolean): List<BlendColorEntry> =
        when (this) {
            Blend.None -> emptyList()
            Blend.InfoThin ->
                if (dark) listOf(BlendColorEntry(Color(0x801E1E1E), BlurBlendMode.PlusDarker))
                else listOf(BlendColorEntry(Color(0x801E1E1E), BlurBlendMode.PlusLighter))
            Blend.InfoRegular ->
                if (dark) listOf(BlendColorEntry(Color(0xB3141414), BlurBlendMode.PlusDarker))
                else listOf(BlendColorEntry(Color(0xB3141414), BlurBlendMode.PlusLighter))
            Blend.ColoredThin ->
                if (dark)
                    listOf(
                        BlendColorEntry(Color(0x1A9C9C9C), BlurBlendMode.ColorBurn),
                        BlendColorEntry(Color(0x337A7A7A), BlurBlendMode.PlusDarker),
                    )
                else
                    listOf(
                        BlendColorEntry(Color(0x991C1C1C), BlurBlendMode.Overlay),
                        BlendColorEntry(Color(0x802B2B2B), BlurBlendMode.SoftLight),
                    )
            Blend.ColoredRegular ->
                if (dark)
                    listOf(
                        BlendColorEntry(Color(0x70000000), BlurBlendMode.Overlay),
                        BlendColorEntry(Color(0x14000000), BlurBlendMode.SrcOver),
                    )
                else
                    listOf(
                        BlendColorEntry(Color(0x803F3F3F), BlurBlendMode.Overlay),
                        BlendColorEntry(Color(0x1CE6E6E6), BlurBlendMode.PlusLighter),
                    )
            Blend.ColoredThick ->
                if (dark)
                    listOf(
                        BlendColorEntry(Color(0x667A7A7A), BlurBlendMode.ColorBurn),
                        BlendColorEntry(Color(0x33747474), BlurBlendMode.Overlay),
                        BlendColorEntry(Color(0x322B2B2B), BlurBlendMode.SrcOver),
                    )
                else
                    listOf(
                        BlendColorEntry(Color(0xE6BDBDBD), BlurBlendMode.Overlay),
                        BlendColorEntry(Color(0x992B2B2B), BlurBlendMode.ColorDodge),
                        BlendColorEntry(Color(0x339C9C9C), BlurBlendMode.SrcOver),
                    )
            Blend.PuredRegular ->
                if (dark)
                    listOf(
                        BlendColorEntry(Color(0x75000000), BlurBlendMode.ColorBurn),
                        BlendColorEntry(Color(0x52000000), BlurBlendMode.SrcOver),
                    )
                else
                    listOf(
                        BlendColorEntry(Color(0x340034F9), BlurBlendMode.Overlay),
                        BlendColorEntry(Color(0xB3FFFFFF), BlurBlendMode.HardLight),
                    )
            Blend.PuredThick ->
                if (dark)
                    listOf(
                        BlendColorEntry(Color(0x4C000000), BlurBlendMode.ColorBurn),
                        BlendColorEntry(Color(0x80030303), BlurBlendMode.SrcOver),
                    )
                else
                    listOf(
                        BlendColorEntry(Color(0x4D000000), BlurBlendMode.Overlay),
                        BlendColorEntry(Color(0x80000000), BlurBlendMode.SrcOver),
                    )
            Blend.OverlayThin ->
                listOf(
                    BlendColorEntry(Color(0x4DA9A9A9), BlurBlendMode.Luminosity),
                    BlendColorEntry(Color(0x1A9C9C9C), BlurBlendMode.PlusDarker),
                )
            Blend.OverlayThick ->
                if (dark)
                    listOf(
                        BlendColorEntry(Color(0x66A8A8A8), BlurBlendMode.Luminosity),
                        BlendColorEntry(Color(0x999C9C9C), BlurBlendMode.PlusDarker),
                    )
                else
                    listOf(
                        BlendColorEntry(Color(0xA8A8A8A8), BlurBlendMode.Luminosity),
                        BlendColorEntry(Color(0xFF9A9A9A), BlurBlendMode.Overlay),
                    )
        }
}
