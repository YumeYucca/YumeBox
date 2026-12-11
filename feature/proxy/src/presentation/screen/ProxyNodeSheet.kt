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

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.DpSize
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.PROXY_SHEET_HEIGHT_FRACTION_DEFAULT
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.SheetHeaderIconButton
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeSheetContent
import com.github.yumeyucca.yumebox.presentation.screen.node.sheetScrollOffsetPx
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import com.github.yumeyucca.yumebox.presentation.viewmodel.DelayTestState
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import top.yukonga.miuix.kmp.glass.GlassBottomSheet
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchorContent
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.ConnectionSpeed
import top.yukonga.miuix.kmp.icon.symbol.Sort1

/**
 * Nodes of one group. The sheet has no group list of its own, so the header is sort on the start side and a delay test
 * on the end side; dismissing it returns to whichever group list opened it.
 *
 * The sort menu is composed by the caller, outside the sheet, because the sheet clips its contents.
 */
@Composable
internal fun ProxyNodeGlassSheet(
    show: Boolean,
    group: ProxyGroupInfo?,
    sortAnchor: GlassPopupAnchor,
    onOpenSort: () -> Unit,
    delayTests: DelayTestState,
    listState: LazyListState,
    proxyViewModel: ProxyViewModel,
    onDismiss: () -> Unit,
    onDismissFinished: (() -> Unit)? = null,
) {
    val sheetGroup = group
    GlassBottomSheet(
        show = show && sheetGroup != null,
        backdrop = glassSurfaceBackdrop(),
        progressiveBlur = true,
        scrollOffset = { listState.sheetScrollOffsetPx() },
        insideMargin = DpSize(0.dp, 0.dp),
        title = sheetGroup?.name.orEmpty(),
        startAction = {
            Box(Modifier.padding(start = UiDp.dp12)) { ProxySheetSortAction(anchor = sortAnchor, onClick = onOpenSort) }
        },
        endAction = {
            Box(Modifier.padding(end = UiDp.dp12)) {
                ProxySheetTestAction(onClick = { sheetGroup?.let { proxyViewModel.testDelay(it.name) } })
            }
        },
        onDismissRequest = onDismiss,
        onDismissFinished = onDismissFinished,
        enableWindowDim = false,
        enableNestedScroll = false,
    ) { innerPadding ->
        if (sheetGroup != null) {
            NodeSheetContent(
                group = sheetGroup,
                testingGroupNames = delayTests.groupNames,
                delayTestProgress = proxyViewModel.delayTestProgress,
                onSelectProxy = { proxyName -> proxyViewModel.selectProxy(sheetGroup.name, proxyName) },
                onTestDelay = { proxyViewModel.testDelay(sheetGroup.name) },
                testingProxyNames = delayTests.proxyNames,
                onTestProxyDelay = proxyViewModel::testProxyDelay,
                sheetHeightFraction = PROXY_SHEET_HEIGHT_FRACTION_DEFAULT,
                listState = listState,
                topContentPadding = innerPadding.calculateTopPadding(),
                horizontalContentPadding = UiDp.dp12,
            )
        }
    }
}

/** Sort button of a proxy sheet header. The menu itself is composed by the page root. */
@Composable
internal fun ProxySheetSortAction(
    anchor: GlassPopupAnchor,
    onClick: () -> Unit,
) {
    SheetHeaderIconButton(
        icon = MiuixIcons.Symbol.Sort1,
        contentDescription = YumeTxt.Proxy.Action.Sort,
        onClick = onClick,
        iconModifier = Modifier.glassPopupAnchor(anchor = anchor, cornerRadius = 12.dp).glassPopupAnchorContent(anchor),
    )
}

/** Delay-test button of a proxy sheet header. */
@Composable
internal fun ProxySheetTestAction(onClick: () -> Unit) {
    SheetHeaderIconButton(
        icon = MiuixIcons.Symbol.ConnectionSpeed,
        contentDescription = YumeTxt.Proxy.Action.Test,
        onClick = onClick,
    )
}
