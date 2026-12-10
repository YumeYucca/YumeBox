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

package com.github.yumeyucca.yumebox

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.PROXY_SHEET_HEIGHT_FRACTION_DEFAULT
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.SheetHeaderIconButton
import com.github.yumeyucca.yumebox.presentation.component.rememberSurfaceBackdrop
import com.github.yumeyucca.yumebox.presentation.screen.SelectedGroupController
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeGroupSheetContent
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeSheetContent
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeSortMenu
import com.github.yumeyucca.yumebox.presentation.screen.node.ProvideProxyDelayFlows
import com.github.yumeyucca.yumebox.presentation.screen.rememberProxyGroupSelectionState
import com.github.yumeyucca.yumebox.presentation.screen.rememberSelectedGroupController
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.util.rememberSavedListState
import com.github.yumeyucca.yumebox.presentation.viewmodel.DelayTestState
import com.github.yumeyucca.yumebox.presentation.viewmodel.ProxyViewModel
import com.github.yumeyucca.yumebox.runtime.client.ProxyGroupSyncSource
import org.koin.androidx.compose.koinViewModel
import top.yukonga.miuix.kmp.blur.LayerBackdrop
import top.yukonga.miuix.kmp.blur.layerBackdrop
import top.yukonga.miuix.kmp.glass.GlassBottomSheet
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchorContent
import top.yukonga.miuix.kmp.glass.rememberGlassPopupAnchor
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Back
import top.yukonga.miuix.kmp.icon.symbol.ConnectionSpeed
import top.yukonga.miuix.kmp.icon.symbol.Sort1
import top.yukonga.miuix.kmp.theme.MiuixTheme

/** Kept off the tail of the sheet enter/exit so the two panes never overlap mid-flight. */
private const val SheetTransitionTrimMillis = 20

@Composable
fun ProxySheetContent(
    onDismiss: () -> Unit,
    proxyViewModel: ProxyViewModel = koinViewModel(),
) {
    val proxyGroups by proxyViewModel.sortedProxyGroups.collectAsState()
    val delayTests by proxyViewModel.delayTests.collectAsState()
    val sortMode by proxyViewModel.sortMode.collectAsState()

    val showSheet = remember { mutableStateOf(true) }
    val showSortPopup = remember { mutableStateOf(false) }
    val sortPopupAnchor = rememberGlassPopupAnchor()
    val selectionController = rememberSelectedGroupController()
    val groupSelection =
        rememberProxyGroupSelectionState(
            proxyGroups = proxyGroups,
            onRefreshGroup = proxyViewModel::refreshGroup,
            retainLastKnownGroup = true,
            controller = selectionController,
        )
    val selectedGroupName = groupSelection.selectedGroupName
    val groupListState = rememberLazyListState()
    val nodeListState = rememberSavedListState(selectedGroupName)
    val sheetColor = MiuixTheme.colorScheme.surface
    // The glass buttons sample the sheet surface plus the list, so the surface has to be there.
    val sheetContentBackdrop = rememberSurfaceBackdrop(sheetColor)

    Box(modifier = Modifier.fillMaxSize()) {
        ProxySheetHost(
            proxyViewModel = proxyViewModel,
            showSheet = showSheet,
            showSortPopup = showSortPopup,
            title = proxyGroups.groupNamed(selectionController.name)?.name ?: YumeTxt.Proxy.Title,
            sheetColor = sheetColor,
            startAction = {
                SheetSortAction(
                    hasGroup = selectionController.name != null,
                    anchor = sortPopupAnchor,
                    onOpenSortMenu = { showSortPopup.value = true },
                    onClearSelection = selectionController::clear,
                )
            },
            endAction = { SheetTestAction(onTest = { proxyViewModel.testDelay(selectionController.name) }) },
            onDismissFinished = onDismiss,
        ) {
            Box(Modifier.fillMaxWidth().layerBackdrop(sheetContentBackdrop)) {
                ProxySheetPanes(
                    selection = selectionController,
                    proxyGroups = proxyGroups,
                    retainedGroup = groupSelection.displayGroup,
                    delayTests = delayTests,
                    groupListState = groupListState,
                    nodeListState = nodeListState,
                    proxyViewModel = proxyViewModel,
                )
            }
        }
        // The panel is composed by the page root, not by the sheet: a sheet clips its contents
        // and the menu layers are page-sized.
        NodeSortMenu(
            show = showSortPopup.value,
            onDismiss = { showSortPopup.value = false },
            anchor = sortPopupAnchor,
            sortMode = sortMode,
            onSortSelected = proxyViewModel::setSortMode,
        )
    }
}

/** The sheet shell: enter/exit animation, the pinned header and the list underneath it. */
@Composable
private fun ProxySheetHost(
    proxyViewModel: ProxyViewModel,
    showSheet: MutableState<Boolean>,
    showSortPopup: MutableState<Boolean>,
    title: String,
    sheetColor: Color,
    startAction: @Composable () -> Unit,
    endAction: @Composable () -> Unit,
    onDismissFinished: () -> Unit,
    content: @Composable BoxScope.() -> Unit,
) {
    DisposableEffect(Unit) {
        proxyViewModel.ensureCoreLoaded(true, source = ProxyGroupSyncSource.Sheet)
        onDispose { proxyViewModel.ensureCoreLoaded(false, source = ProxyGroupSyncSource.Sheet) }
    }

    val dismissSheet = remember {
        {
            showSortPopup.value = false
            showSheet.value = false
        }
    }
    GlassBottomSheet(
        show = showSheet.value,
        // The panel never samples the page (solid fill); its actions use the library's slots.
        backdrop = null,
        containerColor = sheetColor,
        title = title,
        startAction = startAction,
        endAction = endAction,
        onDismissRequest = { dismissSheet() },
        onDismissFinished = onDismissFinished,
        enableWindowDim = true,
        enableNestedScroll = false,
    ) {
        Box(Modifier.fillMaxWidth()) { content() }
    }
}

/** Pager between the group list and the nodes of the selected group. */
@Composable
private fun ProxySheetPanes(
    selection: SelectedGroupController,
    proxyGroups: List<ProxyGroupInfo>,
    retainedGroup: ProxyGroupInfo?,
    delayTests: DelayTestState,
    groupListState: LazyListState,
    nodeListState: LazyListState,
    proxyViewModel: ProxyViewModel,
) {
    ProvideProxyDelayFlows(proxyViewModel) {
        AnimatedContent(
            targetState = selection.name,
            transitionSpec = { proxySheetContentTransform(selection.name != null) },
            label = "notification_node_sheet_content",
        ) { targetGroupName ->
            val targetGroup =
                proxyGroups.groupNamed(targetGroupName) ?: retainedGroup?.takeIf { it.name == targetGroupName }
            if (targetGroup == null) {
                SheetGroupPane(
                    groups = proxyGroups,
                    delayTests = delayTests,
                    listState = groupListState,
                    onGroupClick = selection::selectGroup,
                    onGroupTest = { group -> proxyViewModel.testDelay(group.name) },
                )
            } else {
                SheetNodePane(
                    group = targetGroup,
                    delayTests = delayTests,
                    selectedGroupName = selection.name,
                    listState = nodeListState,
                    proxyViewModel = proxyViewModel,
                )
            }
        }
    }
}

private fun proxySheetTransition(
    enterSlideMillis: Int,
    exitSlideMillis: Int,
    enterOffsetX: (Int) -> Int,
    exitOffsetX: (Int) -> Int,
    enterFadeMillis: Int = AnimationSpecs.Proxy.SheetFadeInDuration,
): ContentTransform =
    (slideInHorizontally(
        animationSpec = tween(durationMillis = enterSlideMillis, easing = AnimationSpecs.Legacy),
        initialOffsetX = enterOffsetX,
    ) + fadeIn(animationSpec = tween(durationMillis = enterFadeMillis))) togetherWith
        (slideOutHorizontally(
            animationSpec = tween(durationMillis = exitSlideMillis, easing = AnimationSpecs.Legacy),
            targetOffsetX = exitOffsetX,
        ) + fadeOut(animationSpec = tween(durationMillis = AnimationSpecs.Proxy.SheetFadeOutDuration)))

/** Sort button of the sheet header; the panel itself is composed by the page root. */
@Composable
private fun SheetSortAction(
    hasGroup: Boolean,
    anchor: GlassPopupAnchor,
    onOpenSortMenu: () -> Unit,
    onClearSelection: () -> Unit,
) {
    AnimatedContent(
        targetState = hasGroup,
        transitionSpec = {
            val motion = AnimationSpecs.Proxy
            val forward = targetState
            proxySheetTransition(
                enterSlideMillis =
                    if (forward) {
                        motion.SheetSlideInDuration
                    } else {
                        motion.SheetSlideOutDuration
                    },
                exitSlideMillis = motion.SheetSlideOutDuration,
                enterOffsetX = { width -> if (forward) width / 3 else -width / 3 },
                exitOffsetX = { width -> if (forward) -width / 3 else width / 3 },
            )
        },
        label = "notification_node_sheet_start_action",
    ) { showBackAction ->
        if (showBackAction) {
            SheetHeaderIconButton(
                icon = MiuixIcons.Symbol.Back,
                contentDescription = YumeTxt.Component.Navigation.Back,
                onClick = onClearSelection,
            )
        } else {
            SheetHeaderIconButton(
                icon = MiuixIcons.Symbol.Sort1,
                contentDescription = YumeTxt.Proxy.Action.Sort,
                onClick = onOpenSortMenu,
                iconModifier =
                    Modifier.glassPopupAnchor(
                            anchor = anchor,
                            cornerRadius = 12.dp,
                        )
                        .glassPopupAnchorContent(anchor),
            )
        }
    }
}

/** Speed-test button of the sheet header. */
@Composable
private fun SheetTestAction(onTest: () -> Unit) {
    SheetHeaderIconButton(
        icon = MiuixIcons.Symbol.ConnectionSpeed,
        contentDescription = YumeTxt.Proxy.Action.Test,
        onClick = onTest,
    )
}

/** Group list shown while no group is selected. */
@Composable
private fun SheetGroupPane(
    groups: List<ProxyGroupInfo>,
    delayTests: DelayTestState,
    listState: LazyListState,
    onGroupClick: (ProxyGroupInfo) -> Unit,
    onGroupTest: (ProxyGroupInfo) -> Unit,
) {
    NodeGroupSheetContent(
        groups = groups,
        onGroupClick = onGroupClick,
        onGroupTest = onGroupTest,
        testingGroupNames = delayTests.groupNames,
        sheetHeightFraction = PROXY_SHEET_HEIGHT_FRACTION_DEFAULT,
        listState = listState,
    )
}

/** Node list of the selected group. */
@Composable
private fun SheetNodePane(
    group: ProxyGroupInfo,
    delayTests: DelayTestState,
    selectedGroupName: String?,
    listState: LazyListState,
    proxyViewModel: ProxyViewModel,
) {
    NodeSheetContent(
        group = group,
        testingGroupNames = delayTests.groupNames,
        delayTestProgress = proxyViewModel.delayTestProgress,
        // Non-selectable groups route the click to a delay test inside NodeSheetContent already.
        onSelectProxy = { proxyName -> proxyViewModel.selectProxy(group.name, proxyName) },
        onTestDelay = { selectedGroupName?.let(proxyViewModel::testDelay) },
        testingProxyNames = delayTests.proxyNames,
        onTestProxyDelay = proxyViewModel::testProxyDelay,
        sheetHeightFraction = PROXY_SHEET_HEIGHT_FRACTION_DEFAULT,
        listState = listState,
    )
}

private fun List<ProxyGroupInfo>.groupNamed(name: String?): ProxyGroupInfo? = name?.let { wanted ->
    firstOrNull { group -> group.name == wanted }
}

/** Slide and fade for the sheet's group/node pager, in both directions. */
private fun proxySheetContentTransform(forward: Boolean): ContentTransform {
    val motion = AnimationSpecs.Proxy
    return if (forward) {
        proxySheetTransition(
            enterSlideMillis = motion.SheetSlideInDuration,
            exitSlideMillis = motion.SheetSlideOutDuration,
            enterOffsetX = { fullWidth -> fullWidth },
            exitOffsetX = { fullWidth -> -fullWidth / 3 },
        )
    } else {
        proxySheetTransition(
            enterSlideMillis = motion.SheetSlideOutDuration,
            exitSlideMillis = motion.SheetSlideInDuration - SheetTransitionTrimMillis,
            enterOffsetX = { fullWidth -> -fullWidth / 3 },
            exitOffsetX = { fullWidth -> fullWidth },
            enterFadeMillis = motion.SheetFadeInDuration - SheetTransitionTrimMillis,
        )
    }
}
