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

/**
 * Every route uses the same progressive blur over the body captured by [AppScaffold]. [GlassTopAppBar] supplies its own
 * fading surface when the backdrop or shader is unavailable. Glass actions inherit the bar's material.
 */
@Composable
fun TopBar(
    title: String,
    scrollBehavior: AppScrollBehavior,
    modifier: Modifier = Modifier,
    navigationIcon: @Composable () -> Unit = {},
    actions: @Composable RowScope.() -> Unit = {},
    search: SearchPagerState? = null,
    expandable: Boolean = true,
    isContentScrolled: Boolean = scrollBehavior.isContentScrolled,
    titleAlpha: () -> Float = { 1f },
    bottomContent: @Composable () -> Unit = {},
) {
    // With a [search] state the bar gets the glass search entrance: a search button, and the bar fading, shrinking
    // and blurring away while the overlay's pill springs in (see [SearchPager]).
    val searchExpanded = search?.wantsOverlay == true
    val resolvedTitleAlpha =
        if (search == null) {
            titleAlpha
        } else {
            val state = scrollBehavior.delegate.state
            val collapsed by remember(state) { derivedStateOf { state.heightOffset == state.heightOffsetLimit } }
            rememberSearchTitleAlpha(searchExpanded, collapsed)
        }
    GlassTopAppBar(
        title = title,
        isContentScrolled = isContentScrolled,
        expandable = expandable,
        progressiveBlur = true,
        modifier = modifier,
        contentModifier =
            if (search != null) {
                val searchBarAlpha = rememberSearchBarAlpha(searchExpanded)
                Modifier.searchBarTransition(searchExpanded, barAlpha = { searchBarAlpha.value })
            } else {
                Modifier
            },
        titleAlpha = resolvedTitleAlpha,
        backdrop = LocalTopBarBackdrop.current?.delegate,
        scrollBehavior = scrollBehavior.delegate,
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
