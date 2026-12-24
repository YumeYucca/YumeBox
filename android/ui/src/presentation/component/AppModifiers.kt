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

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.keyframes
import androidx.compose.foundation.Indication
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.graphicsLayer
import top.yukonga.miuix.kmp.utils.overScrollVertical
import top.yukonga.miuix.kmp.utils.pressable

/** Android's bounce-at-the-end scroll feel, applied to a page's lazy list. */
fun Modifier.appOverScrollVertical(): Modifier = overScrollVertical()

fun Modifier.appPressable(
    interactionSource: MutableInteractionSource,
    indication: Indication?,
): Modifier = pressable(interactionSource = interactionSource, indication = indication)

@Composable
fun Modifier.appSelectionBounce(selected: Boolean = true): Modifier {
    if (!selected) return this
    val scale = remember { Animatable(0.72f) }
    LaunchedEffect(Unit) {
        scale.animateTo(
            targetValue = 1f,
            animationSpec =
                keyframes {
                    durationMillis = 260
                    1.1f at 150 using FastOutSlowInEasing
                },
        )
    }
    return graphicsLayer {
        scaleX = scale.value
        scaleY = scale.value
    }
}
