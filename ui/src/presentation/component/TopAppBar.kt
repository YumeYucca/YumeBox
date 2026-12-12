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

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.runtime.Composable
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.presentation.search.SearchActionButton
import com.github.yumeyucca.yumebox.presentation.search.SearchPager
import com.github.yumeyucca.yumebox.presentation.search.SearchPagerState
import com.github.yumeyucca.yumebox.presentation.search.rememberSearchBarAlpha
import com.github.yumeyucca.yumebox.presentation.search.rememberSearchTitleAlpha
import com.github.yumeyucca.yumebox.presentation.search.searchBarTransition
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalTopBarBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.glass.GlassTopAppBar
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.theme.MiuixTheme

/**
 * Route top bar: Miuix's own [GlassTopAppBar], the band included — the library draws [GlassTopAppBarDefaults.bandBrush]
 * (`surface`, solid where it meets the status bar and fading out past the bar's bottom edge by
 * [GlassTopAppBarDefaults.BandOverhang]) and only shows it once page content has slid under the bar, so a page at rest
 * carries no chrome. The large title collapses into the centred compact title as content scrolls under it.
 *
 * Hosts that provide [LocalTopBarBackdrop] (see `AppScaffold`) get frosted chrome; hosts without it get the library's
 * solid fallback. Controls sit at the library's own [GlassTopAppBarDefaults.HorizontalPadding] inset; put them in
 * [AppIconButton] with [AppIconButtonStyle.Glass] so they inherit the bar's material.
 */
@Composable
fun TopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    modifier: Modifier = Modifier,
    navigationIcon: @Composable () -> Unit = {},
    actions: @Composable RowScope.() -> Unit = {},
    search: SearchPagerState? = null,
    bottomContent: @Composable () -> Unit = {},
) {
    // With a [search] state the bar gets the glass search entrance: a search button, and the bar fading, shrinking
    // and blurring away while the overlay's pill springs in (see [SearchPager]).
    val searchExpanded = search?.wantsOverlay == true
    val searchBarAlpha = rememberSearchBarAlpha(searchExpanded)
    val barState = scrollBehavior.delegate.state
    val barCollapsed by remember(barState) { derivedStateOf { barState.heightOffset == barState.heightOffsetLimit } }
    val searchTitleAlpha = rememberSearchTitleAlpha(searchExpanded, barCollapsed)
    GlassTopAppBar(
        title = title,
        modifier = modifier,
        contentModifier =
            if (search != null) {
                Modifier.searchBarTransition(searchExpanded, barAlpha = { searchBarAlpha.value })
            } else {
                Modifier
            },
        titleAlpha =
            if (search != null) searchTitleAlpha
            else {
                { 1f }
            },
        backdrop = LocalTopBarBackdrop.current?.delegate,
        scrollBehavior = scrollBehavior.delegate,
        bandBrush = GlassTopAppBarDefaults.bandBrush(MiuixTheme.colorScheme.surface),
        navigationIcon = navigationIcon,
        actions = {
            if (search != null) {
                Row(horizontalArrangement = Arrangement.spacedBy(UiDp.dp8)) {
                    search.SearchActionButton()
                    actions()
                }
            } else {
                actions()
            }
        },
        bottomContent = bottomContent,
    )
}

/**
 * Padding the collapsed top bar leaves above the content: the full space-12 gap while expanded, zero once collapsed.
 * The collapse fraction is read inside a derived state, so scrolling only invalidates whatever consumes the padding
 * instead of recomposing the page.
 */
@Composable
fun rememberCollapsedTopPadding(scrollBehavior: AppScrollBehavior): State<Dp> =
    remember(scrollBehavior) {
        derivedStateOf { AppTheme.spacing.space12 * (1f - scrollBehavior.collapsedFraction) }
    }
