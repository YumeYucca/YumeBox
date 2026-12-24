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

import androidx.compose.foundation.Indication
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.GraphicsLayerScope
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import io.github.neoruaa.glasmio.glass.render.Backdrop as GlassBackdrop
import top.yukonga.miuix.kmp.blur.Backdrop as MiuixBlurBackdrop
import top.yukonga.miuix.kmp.blur.BlendColorEntry
import top.yukonga.miuix.kmp.blur.BlurBlendMode
import top.yukonga.miuix.kmp.blur.BlurColors
import top.yukonga.miuix.kmp.blur.LayerBackdrop
import top.yukonga.miuix.kmp.blur.layerBackdrop
import top.yukonga.miuix.kmp.blur.rememberLayerBackdrop
import top.yukonga.miuix.kmp.blur.textureBlur
import top.yukonga.miuix.kmp.material.RuntimeShader
import top.yukonga.miuix.kmp.material.asBrush
import top.yukonga.miuix.kmp.material.isRuntimeShaderSupported
import top.yukonga.miuix.kmp.squircle.squircleBackground
import top.yukonga.miuix.kmp.squircle.squircleBorder
import top.yukonga.miuix.kmp.squircle.squircleClip
import top.yukonga.miuix.kmp.squircle.squircleSurface
import top.yukonga.miuix.kmp.utils.SinkFeedback
import top.yukonga.miuix.kmp.utils.getRoundedCorner

/** A capture shared by app glass components; only the renderer can access the underlying layer. */
@Stable class AppLayerBackdrop internal constructor(internal val delegate: LayerBackdrop)

class AppBlurColors(blendColors: List<AppBlendColorEntry> = emptyList()) {
    internal val delegate =
        BlurColors(blendColors = blendColors.map { BlendColorEntry(it.color, it.blendMode.delegate) })
}

data class AppBlendColorEntry(val color: Color, val blendMode: AppBlurBlendMode = AppBlurBlendMode.SrcOver)

enum class AppBlurBlendMode(internal val delegate: BlurBlendMode) {
    SrcOver(BlurBlendMode.SrcOver),
    ColorDodge(BlurBlendMode.ColorDodge),
    LinearLight(BlurBlendMode.LinearLight),
    Lab(BlurBlendMode.Lab),
    ColorBurn(BlurBlendMode.ColorBurn),
    Luminosity(BlurBlendMode.Luminosity),
    PlusDarker(BlurBlendMode.PlusDarker),
    Overlay(BlurBlendMode.Overlay),
    HardLight(BlurBlendMode.HardLight),
}

class AppRuntimeShader internal constructor(internal val delegate: RuntimeShader) {
    fun setFloatUniform(name: String, value: Float) = delegate.setFloatUniform(name, value)

    fun setFloatUniform(name: String, values: FloatArray) = delegate.setFloatUniform(name, values)
}

@Composable
fun rememberAppLayerBackdrop(): AppLayerBackdrop {
    val backdrop = rememberLayerBackdrop()
    return remember(backdrop) { AppLayerBackdrop(backdrop) }
}

/** Samples a Glasmio capture through the Miuix blur API, so one recording feeds both pipelines. */
@Stable
class MiuixBackdrop internal constructor(private val source: GlassBackdrop) : MiuixBlurBackdrop {
    override val isCoordinatesDependent: Boolean
        get() = source.isCoordinatesDependent

    override fun DrawScope.drawBackdrop(
        density: Density,
        coordinates: LayoutCoordinates?,
        layerBlock: (GraphicsLayerScope.() -> Unit)?,
        downscaleFactor: Float,
    ) {
        scale(1f / downscaleFactor, pivot = Offset.Zero) {
            with(source) { drawBackdrop(density, coordinates, layerBlock) }
        }
    }
}

@Composable
fun rememberMiuixBackdrop(backdrop: GlassBackdrop?): MiuixBlurBackdrop? =
    remember(backdrop) { backdrop?.let(::MiuixBackdrop) }

fun Modifier.appLayerBackdrop(backdrop: AppLayerBackdrop): Modifier = layerBackdrop(backdrop.delegate)

fun Modifier.appTextureBlur(
    backdrop: AppLayerBackdrop,
    shape: Shape,
    blurRadius: Float,
    colors: AppBlurColors,
    contentBlendMode: BlendMode = BlendMode.SrcOver,
): Modifier =
    textureBlur(
        backdrop = backdrop.delegate,
        shape = shape,
        blurRadius = blurRadius,
        colors = colors.delegate,
        contentBlendMode = contentBlendMode,
    )

@Composable fun Modifier.appSquircleClip(radius: Dp): Modifier = squircleClip(radius)

@Composable
fun Modifier.appSquircleBackground(
    color: Color,
    radius: Dp,
): Modifier = squircleBackground(color, radius)

@Composable
fun Modifier.appSquircleBackground(
    color: Color,
    topStart: Dp,
    topEnd: Dp,
    bottomEnd: Dp,
    bottomStart: Dp,
): Modifier =
    squircleBackground(color, topStart = topStart, topEnd = topEnd, bottomEnd = bottomEnd, bottomStart = bottomStart)

@Composable
fun Modifier.appSquircleSurface(
    color: Color,
    radius: Dp,
): Modifier = squircleSurface(color, radius)

@Composable
fun Modifier.appSquircleSurface(
    color: Color,
    topStart: Dp,
    topEnd: Dp,
    bottomEnd: Dp,
    bottomStart: Dp,
): Modifier =
    squircleSurface(color, topStart = topStart, topEnd = topEnd, bottomEnd = bottomEnd, bottomStart = bottomStart)

@Composable
fun Modifier.appSquircleBorder(
    width: Dp,
    color: Color,
    cornerRadius: Dp,
): Modifier = squircleBorder(width = width, color = color, cornerRadius = cornerRadius)

/** True when the device can run the glass shaders; every glass surface has a solid fallback for older devices. */
fun appRuntimeShaderSupported(): Boolean = isRuntimeShaderSupported()

fun appRuntimeShader(fragment: String): AppRuntimeShader = AppRuntimeShader(RuntimeShader(fragment))

fun AppRuntimeShader.appBrush(): Brush = delegate.asBrush()

/** Physical corner radius reported by the device, used to keep the Moe home chrome in step with the screen. */
@Composable fun appCornerRadius(): Dp = getRoundedCorner()

fun appSinkFeedback(): Indication = SinkFeedback()
