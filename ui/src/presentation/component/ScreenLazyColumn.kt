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
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp

/** The first visible row: its key and how far it is scrolled past the viewport start. */
private data class LazyTopAnchor(
    val key: Any,
    val offset: Int,
)

private fun LazyListState.captureTopAnchor(): LazyTopAnchor? {
    val info = layoutInfo
    // A preceding row can still be drawn inside the top padding, behind the glass title.
    val index = firstVisibleItemIndex
    val top = info.visibleItemsInfo.firstOrNull { it.index == index } ?: return null
    return LazyTopAnchor(key = top.key, offset = firstVisibleItemScrollOffset)
}

/**
 * Keeps the row the reader is looking at in place across a data change (a filter, a re-sort, a page swap).
 *
 * Key-less rows are handled by [LazyListScrollPosition](https://cs.android.com/androidx/platform/frameworks/support/+/androidx-main:compose/foundation/foundation/src/commonMain/kotlin/androidx/compose/foundation/lazy/LazyListScrollPosition.kt;bpv=0;bpt=1):
 * it remembers the key of the first visible row and re-resolves its index after the change. Rows whose key left the
 * data cannot be re-resolved, so the list falls back to the remembered index — which may now point at a different row
 * or past the end. This remembers the key *and* its offset and scrolls back only when the layout landed elsewhere.
 *
 * Pass the keys in the order the list renders them, including any fixed leading rows. The effect re-runs on
 * [itemKeys], so non-string keys (arbitrary row identity) work as well as the string keys the proxy lists use.
 */
@Composable
fun KeepLazyListTopAnchorOnDataChange(
    listState: LazyListState,
    itemKeys: List<*>,
) {
    var pendingAnchor by remember(listState) { mutableStateOf<LazyTopAnchor?>(null) }

    LaunchedEffect(itemKeys) {
        val anchor = pendingAnchor ?: return@LaunchedEffect
        val targetIndex = itemKeys.indexOf(anchor.key)
        if (targetIndex >= 0) {
            val now = listState.captureTopAnchor()
            if (now?.key != anchor.key || now.offset != anchor.offset) {
                listState.scrollToItem(targetIndex, anchor.offset)
            }
        }
        pendingAnchor = null
    }

    DisposableEffect(listState, itemKeys) {
        onDispose { pendingAnchor = listState.captureTopAnchor() }
    }
}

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
    val resolvedContentPadding =
        remember(contentPadding, innerPadding, topPadding, bottomPadding) {
            contentPadding
                ?: object : PaddingValues {
                    override fun calculateLeftPadding(layoutDirection: LayoutDirection): Dp =
                        innerPadding.calculateLeftPadding(layoutDirection)

                    override fun calculateTopPadding(): Dp =
                        innerPadding.calculateTopPadding() + topPadding

                    override fun calculateRightPadding(layoutDirection: LayoutDirection): Dp =
                        innerPadding.calculateRightPadding(layoutDirection)

                    override fun calculateBottomPadding(): Dp =
                        innerPadding.calculateBottomPadding() + bottomPadding
                }
        }
    // The modifier goes on the list itself, so the page's own appPageScroll stays outside it and still reads the overscroll
    // notch.
    LazyColumn(
        state = lazyListState,
        modifier = Modifier.fillMaxSize().appPageScroll(scrollBehavior, lazyListState),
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
    val extraBottom = AppTheme.spacing.space24
    return remember(localPadding, mainPadding, extraBottom) {
        object : PaddingValues {
            override fun calculateLeftPadding(layoutDirection: LayoutDirection): Dp =
                localPadding.calculateLeftPadding(layoutDirection)

            override fun calculateTopPadding(): Dp = localPadding.calculateTopPadding()

            override fun calculateRightPadding(layoutDirection: LayoutDirection): Dp =
                localPadding.calculateRightPadding(layoutDirection)

            override fun calculateBottomPadding(): Dp =
                maxOf(localPadding.calculateBottomPadding(), mainPadding.calculateBottomPadding()) + extraBottom
        }
    }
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
