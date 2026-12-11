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

import androidx.compose.animation.core.AnimationSpec
import androidx.compose.runtime.Composable
import top.yukonga.miuix.kmp.basic.MiuixScrollBehavior
import top.yukonga.miuix.kmp.basic.ScrollBehavior

/** Page scroll behaviour passed to [GlassScaffold] and [TopBar]; screens never name the library type. */
typealias AppScrollBehavior = ScrollBehavior

@Composable fun rememberAppScrollBehavior(): AppScrollBehavior = MiuixScrollBehavior()

/** Scroll behaviour that snaps with a custom spec instead of the default spring. */
@Composable
fun rememberAppScrollBehavior(snapAnimationSpec: AnimationSpec<Float>?): AppScrollBehavior =
    MiuixScrollBehavior(snapAnimationSpec = snapAnimationSpec)
