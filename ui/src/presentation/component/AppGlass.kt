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
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.unit.Dp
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

typealias AppLayerBackdrop = LayerBackdrop

typealias AppBlurColors = BlurColors

typealias AppBlendColorEntry = BlendColorEntry

typealias AppBlurBlendMode = BlurBlendMode

typealias AppRuntimeShader = RuntimeShader

@Composable fun rememberAppLayerBackdrop(): AppLayerBackdrop = rememberLayerBackdrop()

fun Modifier.appLayerBackdrop(backdrop: AppLayerBackdrop): Modifier = layerBackdrop(backdrop)

fun Modifier.appTextureBlur(
    backdrop: AppLayerBackdrop,
    shape: Shape,
    blurRadius: Float,
    colors: AppBlurColors,
    contentBlendMode: BlendMode = BlendMode.SrcOver,
): Modifier =
    textureBlur(
        backdrop = backdrop,
        shape = shape,
        blurRadius = blurRadius,
        colors = colors,
        contentBlendMode = contentBlendMode,
    )

@Composable fun Modifier.appSquircleClip(radius: Dp): Modifier = squircleClip(radius)

@Composable
fun Modifier.appSquircleBackground(
    color: Color,
    radius: Dp,
): Modifier = squircleBackground(color, radius)

@Composable
fun Modifier.appSquircleSurface(
    color: Color,
    radius: Dp,
): Modifier = squircleSurface(color, radius)

@Composable
fun Modifier.appSquircleBorder(
    width: Dp,
    color: Color,
    cornerRadius: Dp,
): Modifier = squircleBorder(width = width, color = color, cornerRadius = cornerRadius)

/** True when the device can run the glass shaders; every glass surface has a solid fallback for older devices. */
fun appRuntimeShaderSupported(): Boolean = isRuntimeShaderSupported()

fun appRuntimeShader(fragment: String): AppRuntimeShader = RuntimeShader(fragment)

fun AppRuntimeShader.appBrush(): Brush = asBrush()

/** Physical corner radius reported by the device, used to keep the Moe home chrome in step with the screen. */
@Composable fun appCornerRadius(): Dp = getRoundedCorner()

fun appSinkFeedback(): Indication = SinkFeedback()
