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

import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Indication
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import top.yukonga.miuix.kmp.basic.Scaffold
import top.yukonga.miuix.kmp.basic.SmallTopAppBar
import top.yukonga.miuix.kmp.basic.ToolbarPosition
import top.yukonga.miuix.kmp.utils.overScrollVertical
import top.yukonga.miuix.kmp.utils.pressable
import top.yukonga.miuix.kmp.utils.scrollEndHaptic

/** Toolbar slot position of [GlassScaffold]'s floating toolbar. */
typealias AppToolbarPosition = ToolbarPosition

/** Route-level scaffold, kept for screens that build their own pane instead of [GlassScaffold]. */
@Composable
fun AppScaffold(
    modifier: Modifier = Modifier,
    content: @Composable (PaddingValues) -> Unit,
) {
    Scaffold(modifier = modifier, content = content)
}

/** Compact top bar for pages that scroll their own list without the glass band. */
@Composable
fun AppSmallTopAppBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    modifier: Modifier = Modifier,
    color: Color = AppTheme.scheme.surface,
    titleColor: Color = AppTheme.scheme.content,
) {
    SmallTopAppBar(
        title = title,
        scrollBehavior = scrollBehavior,
        modifier = modifier,
        color = color,
        titleColor = titleColor,
    )
}

/** Android's bounce-at-the-end scroll feel, applied to a page's lazy list. */
fun Modifier.appOverScrollVertical(): Modifier = overScrollVertical()

fun Modifier.appScrollEndHaptic(): Modifier = scrollEndHaptic()

fun Modifier.appPressable(
    interactionSource: MutableInteractionSource,
    indication: Indication?,
): Modifier = pressable(interactionSource = interactionSource, indication = indication)
