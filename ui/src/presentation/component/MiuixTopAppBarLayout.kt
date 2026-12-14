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

// Adapted from Yumehub's MiuixTopAppBarLayout (compose-miuix-ui ea1b935d).
// Copyright 2026, compose-miuix-ui contributors. SPDX-License-Identifier: Apache-2.0
package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.tween
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import io.github.neoruaa.glasmio.core.GlasmioTheme
import kotlin.math.roundToInt
import kotlinx.coroutines.launch
import top.yukonga.miuix.kmp.anim.folmeSpring
import top.yukonga.miuix.kmp.basic.ScrollBehavior
import top.yukonga.miuix.kmp.basic.TopAppBarDefaults
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.theme.MiuixTheme

/** One measured header. A null behavior is a fixed compact bar, including the editor. */
@Composable
internal fun MiuixTopAppBarLayout(
    title: String,
    behavior: ScrollBehavior?,
    modifier: Modifier,
    titleAlpha: () -> Float,
    navigation: @Composable () -> Unit,
    actions: @Composable () -> Unit,
) {
    val state = behavior?.state
    val compact by remember(state) { derivedStateOf { state == null || state.collapsedFraction * 3f >= 1f } }
    val smallTitleAlpha = remember(state) { Animatable(if (compact) 1f else 0f) }
    val translation = remember(state) { Animatable(if (compact) 0f else 20f) }
    LaunchedEffect(state, compact) {
        val spec = folmeSpring<Float>(damping = 1f, response = if (compact) 0.3f else 0.15f)
        launch { smallTitleAlpha.animateTo(if (compact) 1f else 0f, spec) }
        launch { translation.animateTo(if (compact) 0f else 20f, spec) }
    }
    val color by animateColorAsState(AppTheme.scheme.content, tween(50), label = "barTitle")
    val inset = GlassTopAppBarDefaults.HorizontalPadding
    val titlePadding = TopAppBarDefaults.TitlePadding
    Layout(
        modifier =
            modifier.windowInsetsPadding(WindowInsets.systemBars.only(WindowInsetsSides.Top)).pointerInput(Unit) {
                detectTapGestures { /* Don't tap through the header. */ }
            },
        content = {
            Box(Modifier.padding(start = inset)) { navigation() }
            Box(Modifier.padding(end = inset)) { actions() }
            Box(
                Modifier.then(if (compact) Modifier else Modifier.clearAndSetSemantics {}).graphicsLayer {
                    alpha = smallTitleAlpha.value * titleAlpha()
                    translationY = translation.value
                }
            ) {
                AppText(
                    text = title,
                    modifier = Modifier.padding(horizontal = titlePadding),
                    style =
                        MiuixTheme.textStyles.title3.copy(fontFamily = GlasmioTheme.typography.bodyLarge.fontFamily),
                    fontWeight = FontWeight.Medium,
                    color = color,
                    softWrap = false,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            if (state != null) {
                AppText(
                    text = title,
                    modifier =
                        Modifier.fillMaxWidth()
                            .then(if (compact) Modifier.clearAndSetSemantics {} else Modifier)
                            .onSizeChanged {
                                val limit = -it.height.toFloat()
                                if (state.heightOffsetLimit != limit) state.heightOffsetLimit = limit
                            }
                            .clipToBounds()
                            .graphicsLayer {
                                this.alpha = (1f - (state.collapsedFraction * 3f).coerceIn(0f, 1f)) * titleAlpha()
                                translationY = state.heightOffset
                            }
                            .padding(horizontal = titlePadding)
                            .padding(top = 16.dp),
                    style = GlasmioTheme.typography.headlineLarge,
                    color = color,
                    softWrap = false,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        },
    ) { slots, constraints ->
        val loose = constraints.copy(minWidth = 0, minHeight = 0)
        val leading = slots[0].measure(loose)
        val remaining = (constraints.maxWidth - leading.width).coerceAtLeast(0)
        val trailing = slots[1].measure(loose.copy(maxWidth = remaining))
        val available = remaining - trailing.width
        val small = slots[2].measure(loose.copy(maxWidth = (available * 0.9f).roundToInt()))
        val large = slots.getOrNull(3)?.measure(loose)
        val expansion = large?.height ?: 0
        val offset = (state?.heightOffset ?: 0f).coerceIn(-expansion.toFloat(), 0f)
        val collapsed = TopAppBarDefaults.CollapsedHeight.roundToPx()
        val center = collapsed / 2
        val height =
            maxOf(collapsed + expansion + offset.roundToInt(), center + small.height / 2) +
                TopAppBarDefaults.LargeTitleBottomPadding.roundToPx()
        layout(constraints.maxWidth, height) {
            leading.placeRelative(0, center - leading.height / 2)
            trailing.placeRelative(constraints.maxWidth - trailing.width, center - trailing.height / 2)
            val latestStart = constraints.maxWidth - trailing.width - small.width
            val x = ((constraints.maxWidth - small.width) / 2).coerceIn(leading.width, latestStart)
            small.placeRelative(x, center - small.height / 2)
            large?.placeRelative(0, collapsed)
        }
    }
}
