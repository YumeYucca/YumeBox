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

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.calculateEndPadding
import androidx.compose.foundation.layout.calculateStartPadding
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

@Composable
fun ScreenLazyColumn(
    scrollBehavior: AppScrollBehavior,
    innerPadding: PaddingValues,
    modifier: Modifier = Modifier,
    contentPadding: PaddingValues? = null,
    bottomPadding: Dp = UiDp.dp0,
    topPadding: Dp = UiDp.dp0,
    lazyListState: LazyListState = rememberLazyListState(),
    content: LazyListScope.() -> Unit,
) {
    val layoutDirection = LocalLayoutDirection.current
    val resolvedContentPadding =
        // `layoutDirection` is a key: the block converts the padding's start/end to left/right, so an
        // RTL switch has to recompute it.
        remember(contentPadding, innerPadding, topPadding, bottomPadding, layoutDirection) {
            contentPadding
                ?: PaddingValues(
                    top = innerPadding.calculateTopPadding() + topPadding,
                    bottom = innerPadding.calculateBottomPadding() + bottomPadding,
                    start = innerPadding.calculateStartPadding(layoutDirection),
                    end = innerPadding.calculateEndPadding(layoutDirection),
                )
        }
    LazyColumn(
        state = lazyListState,
        modifier = modifier.fillMaxSize().appPageScroll(scrollBehavior, lazyListState),
        contentPadding = resolvedContentPadding,
        overscrollEffect = null,
        content = content,
    )
}

/** Both paddings start at the window edge. The larger one already includes the gesture area. */
@Composable
fun combinePaddingValues(
    localPadding: PaddingValues,
    mainPadding: PaddingValues,
): PaddingValues {
    val layoutDirection = LocalLayoutDirection.current
    return PaddingValues(
        top = localPadding.calculateTopPadding(),
        bottom = maxOf(localPadding.calculateBottomPadding(), mainPadding.calculateBottomPadding()) + AppTheme.spacing.space24,
        start = localPadding.calculateStartPadding(layoutDirection),
        end = localPadding.calculateEndPadding(layoutDirection),
    )
}

/** A standalone page has a system navigation inset but no floating tab bar. */
@Composable
fun StandalonePageList(
    scrollBehavior: AppScrollBehavior,
    scaffoldPadding: PaddingValues,
    modifier: Modifier = Modifier,
    contentPadding: PaddingValues? = null,
    bottomPadding: Dp = UiDp.dp0,
    topPadding: Dp = UiDp.dp0,
    lazyListState: LazyListState = rememberLazyListState(),
    content: LazyListScope.() -> Unit,
) {
    ScreenLazyColumn(
        scrollBehavior = scrollBehavior,
        innerPadding = standalonePageInnerPadding(scaffoldPadding),
        modifier = modifier,
        contentPadding = contentPadding,
        bottomPadding = bottomPadding,
        topPadding = topPadding,
        lazyListState = lazyListState,
        content = content,
    )
}

@Composable
fun standalonePageInnerPadding(scaffoldPadding: PaddingValues): PaddingValues =
    combinePaddingValues(
        localPadding = scaffoldPadding,
        mainPadding = rememberStandalonePageMainPadding(),
    )

@Composable
fun rememberStandalonePageMainPadding(): PaddingValues =
    WindowInsets.navigationBars.only(WindowInsetsSides.Bottom).asPaddingValues()
