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

import androidx.compose.foundation.layout.RowScope
import androidx.compose.runtime.Composable
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalTopBarBackdrop
import top.yukonga.miuix.kmp.basic.ScrollBehavior
import top.yukonga.miuix.kmp.glass.GlassTopAppBar
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.theme.MiuixTheme

/**
 * Route top bar: Miuix's own [GlassTopAppBar], the band included — the library draws [GlassTopAppBarDefaults.bandBrush]
 * (`surface`, solid where it meets the status bar and fading out past the bar's bottom edge by
 * [GlassTopAppBarDefaults.BandOverhang]) and only shows it once page content has slid under the bar, so a page at rest
 * carries no chrome. The large title collapses into the centred compact title as content scrolls under it.
 *
 * Hosts that provide [LocalTopBarBackdrop] (see `GlassScaffold`) get frosted chrome; hosts without it get the library's
 * solid fallback. Controls sit at the library's own [GlassTopAppBarDefaults.HorizontalPadding] inset; put them in
 * Miuix's `GlassIconButton` so they inherit the bar's material.
 */
@Composable
fun TopBar(
    title: String,
    scrollBehavior: ScrollBehavior,
    modifier: Modifier = Modifier,
    navigationIcon: @Composable () -> Unit = {},
    actions: @Composable RowScope.() -> Unit = {},
    bottomContent: @Composable () -> Unit = {},
) {
    GlassTopAppBar(
        title = title,
        modifier = modifier,
        backdrop = LocalTopBarBackdrop.current,
        scrollBehavior = scrollBehavior,
        bandBrush = GlassTopAppBarDefaults.bandBrush(MiuixTheme.colorScheme.surface),
        navigationIcon = navigationIcon,
        actions = actions,
        bottomContent = bottomContent,
    )
}

/**
 * Padding the collapsed top bar leaves above the content: the full space-12 gap while expanded, zero once collapsed.
 * The collapse fraction is read inside a derived state, so scrolling only invalidates whatever consumes the padding
 * instead of recomposing the page.
 */
@Composable
fun rememberCollapsedTopPadding(scrollBehavior: ScrollBehavior): State<Dp> =
    remember(scrollBehavior) {
        derivedStateOf { AppTheme.spacing.space12 * (1f - scrollBehavior.state.collapsedFraction) }
    }
