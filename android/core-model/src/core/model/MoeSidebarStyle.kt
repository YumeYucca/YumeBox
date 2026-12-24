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

package com.github.yumeyucca.yumebox.core.model

import kotlinx.serialization.Serializable

@Serializable
data class MoeSidebarStyle(
    val blend: Blend = Blend.ColoredThick,
    val blurRadiusDp: Float = 48f,
    val noiseCoefficient: Float = 0.0035f,
    val brightness: Float = -0.3f,
    val contrast: Float = 0.9f,
    val saturation: Float = 1.15f,
) {
    init {
        require(blurRadiusDp in RadiusRange && noiseCoefficient in NoiseRange)
        require(brightness in BrightnessRange && contrast in ContrastRange && saturation in SaturationRange)
    }

    enum class Blend {
        None,
        InfoThin,
        InfoRegular,
        ColoredThin,
        ColoredRegular,
        ColoredThick,
        PuredRegular,
        PuredThick,
        OverlayThin,
        OverlayThick,
    }

    companion object {
        val RadiusRange = 0f..100f
        val NoiseRange = 0f..0.1f
        val BrightnessRange = -1f..1f
        val ContrastRange = 0f..3f
        val SaturationRange = 0f..3f
    }
}
