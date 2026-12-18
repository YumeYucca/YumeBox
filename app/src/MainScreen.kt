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

import android.app.Activity
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import com.arkivanov.decompose.extensions.compose.subscribeAsState
import com.github.yumeyucca.yumebox.app.util.buildRemotePanelUrl
import com.github.yumeyucca.yumebox.app.util.requiresLocalNetworkPermission
import com.github.yumeyucca.yumebox.data.model.SubStorePanel
import com.github.yumeyucca.yumebox.data.store.FeatureStore
import com.github.yumeyucca.yumebox.data.store.RemoteControllerStore
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.LocalDetailNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.PaneRestingRoute
import com.github.yumeyucca.yumebox.presentation.navigation.RouteStack
import com.github.yumeyucca.yumebox.presentation.navigation.WindowLayoutMode
import com.github.yumeyucca.yumebox.presentation.navigation.rememberMainPageModel
import com.github.yumeyucca.yumebox.presentation.navigation.rememberWindowLayoutMode
import com.github.yumeyucca.yumebox.presentation.screen.ProxyPage
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarDestination
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarTrailingActionState
import com.github.yumeyucca.yumebox.presentation.shell.LocalBottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.shell.LocalHandlePageChange
import com.github.yumeyucca.yumebox.presentation.shell.LocalMainPagerState
import com.github.yumeyucca.yumebox.presentation.shell.MainPagerState
import com.github.yumeyucca.yumebox.screen.home.HomeViewModel
import com.github.yumeyucca.yumebox.screen.moe.LocalUseSystemWallpaper
import com.github.yumeyucca.yumebox.screen.moe.MoeHomePage
import com.github.yumeyucca.yumebox.screen.profiles.ProfilesPager
import com.github.yumeyucca.yumebox.screen.settings.AppSettingsViewModel
import org.koin.androidx.compose.koinViewModel
import org.koin.compose.koinInject
import timber.log.Timber

@Composable
internal fun MainScreen(
    navigator: Navigator,
    initialDestination: BottomBarDestination,
    onDestinationSettled: (BottomBarDestination) -> Unit,
    rootStack: RouteStack,
    detailStack: RouteStack,
) {
    val detailNavigator = detailStack.navigator
    val context = LocalContext.current
    val windowLayoutMode = rememberWindowLayoutMode()
    val appSettingsViewModel = koinViewModel<AppSettingsViewModel>()
    val homeViewModel = koinViewModel<HomeViewModel>()
    val homeState = homeViewModel.uiState.collectAsState()
    val nodesEverReady by remember(homeState) { derivedStateOf { homeState.value.nodesEverReady } }
    val vpnPrepareIntent by remember(homeState) { derivedStateOf { homeState.value.vpnPrepareIntent } }
    val featureStore = koinInject<FeatureStore>()
    val remoteControllerStore = koinInject<RemoteControllerStore>()
    val localNetworkGate = rememberLocalNetworkGate()
    val pageModel =
        rememberMainPageModel(
            initialDestination = initialDestination,
            everReady = nodesEverReady,
        )
    val mainPagerState = pageModel.pager

    val splitLeftFraction by appSettingsViewModel.splitLeftRatio.state.collectAsState()
    val moeWallpaperUri by appSettingsViewModel.moeWallpaperUri.state.collectAsState()
    val moeWallpaperZoom by appSettingsViewModel.moeWallpaperZoom.state.collectAsState()
    val moeWallpaperBiasX by appSettingsViewModel.moeWallpaperBiasX.state.collectAsState()
    val moeWallpaperBiasY by appSettingsViewModel.moeWallpaperBiasY.state.collectAsState()
    val useSystemWallpaper by appSettingsViewModel.useSystemWallpaper.state.collectAsState()
    val selectedPanelType by featureStore.selectedPanelType.state.collectAsState()
    val panelProtocol by featureStore.panelProtocol.state.collectAsState()
    val panelUrl =
        remember(selectedPanelType, panelProtocol) {
            SubStorePanel.fromIndex(selectedPanelType)?.url(panelProtocol).orEmpty()
        }
    val openNetworkPanel: () -> Unit =
        remember(panelUrl, context, remoteControllerStore, localNetworkGate) {
            {
                panelUrl
                    .takeIf { it.isNotBlank() }
                    ?.let { panel ->
                        val backend = remoteControllerStore.activeBackend() ?: CoreProcess.localControllerBackend()
                        val targetUrl = backend?.let { buildRemotePanelUrl(panel, it) } ?: panel
                        localNetworkGate.run(
                            requiresPermission = backend?.requiresLocalNetworkPermission() == true,
                            action = { WebViewActivity.start(context, targetUrl) },
                        )
                    }
            }
        }
    val onSplitLeftFractionChange: (Float) -> Unit =
        remember(appSettingsViewModel) { appSettingsViewModel::onSplitLeftRatioChange }
    val settledDestination = pageModel.settled
    val bottomBarVisible = pageModel.bottomBarVisible

    val vpnPermissionLauncher =
        rememberLauncherForActivityResult(contract = ActivityResultContracts.StartActivityForResult()) { result ->
            homeViewModel.onVpnPermissionResult(result.resultCode == Activity.RESULT_OK)
        }

    LaunchedEffect(vpnPrepareIntent) {
        val intent = vpnPrepareIntent ?: return@LaunchedEffect
        val shown = runCatching {
            vpnPermissionLauncher.launch(intent)
        }
            .onFailure { Timber.e(it, "Could not show the VPN consent prompt") }
            .isSuccess
        homeViewModel.consumeVpnPrepareIntent()
        if (!shown) homeViewModel.onVpnPermissionResult(false)
    }

    val handlePageChange: (BottomBarDestination) -> Unit = remember(pageModel) { pageModel::show }

    LaunchedEffect(initialDestination, pageModel) {
        if (pageModel.settled != initialDestination) {
            pageModel.show(initialDestination)
        }
    }

    val usesSplitShell = windowLayoutMode.usesSplitShell

    LaunchedEffect(settledDestination) {
        onDestinationSettled(settledDestination)
        if (pageModel.previousSettled == settledDestination) return@LaunchedEffect
        if (settledDestination != BottomBarDestination.Proxy && detailNavigator.currentRoute != PaneRestingRoute) {
            detailNavigator.replaceAll(listOf(PaneRestingRoute))
        }
    }

    MainScreenBackHandler(
        mainPagerState = mainPagerState,
        rootStack = rootStack,
        detailStack = detailStack,
        splitShell = usesSplitShell,
        onPopDetail = { detailNavigator.pop() },
    )

    val bottomBarTrailingAction = remember { BottomBarTrailingActionState() }
    CompositionLocalProvider(
        LocalDetailNavigator provides if (usesSplitShell) detailNavigator else null,
        LocalBottomBarTrailingAction provides bottomBarTrailingAction,
        LocalMainPagerState provides mainPagerState,
        LocalHandlePageChange provides handlePageChange,
        LocalUseSystemWallpaper provides useSystemWallpaper,
    ) {
        MainContentHost(
            windowLayoutMode = windowLayoutMode,
            mainPagerState = mainPagerState,
            tabs = pageModel.tabs,
            bottomBarVisible = bottomBarVisible,
            home =
                MoeHomeFrame(
                    wallpaperUri = moeWallpaperUri,
                    wallpaperZoom = moeWallpaperZoom,
                    wallpaperBiasX = moeWallpaperBiasX,
                    wallpaperBiasY = moeWallpaperBiasY,
                    pageProgress = pageModel.homeVisibility,
                ),
            detailStack = detailStack,
            splitLeftFraction = splitLeftFraction,
            onSplitLeftFractionChange = onSplitLeftFractionChange,
            onOpenPanel = openNetworkPanel,
        )
    }
}

@Composable
private fun MainScreenBackHandler(
    mainPagerState: MainPagerState,
    rootStack: RouteStack,
    detailStack: RouteStack,
    splitShell: Boolean,
    onPopDetail: () -> Unit,
) {
    val root by rootStack.value.subscribeAsState()
    val detail by detailStack.value.subscribeAsState()
    val canPopRoute = root.backStack.isNotEmpty()
    val canPopDetail = splitShell && detail.backStack.isNotEmpty()
    val canReturnHome = mainPagerState.selectedPage != 0 && !canPopRoute && !canPopDetail
    BackHandler(enabled = canReturnHome) { mainPagerState.animateToPage(0) }
    BackHandler(enabled = canPopDetail) { onPopDetail() }
}

/**
 * One frame of the Moe home's animated chrome: the wallpaper transform plus the page progress that fades it in. These
 * values always travel together, so the pager hosts forward them as a single value instead of one parameter each.
 */
@Immutable
internal data class MoeHomeFrame(
    val wallpaperUri: String,
    val wallpaperZoom: Float,
    val wallpaperBiasX: Float,
    val wallpaperBiasY: Float,
    val pageProgress: State<Float>,
)

@Immutable
internal data class MainRootPageState(
    val destination: BottomBarDestination,
    val mainInnerPadding: PaddingValues,
    val home: MoeHomeFrame,
    val isActive: Boolean,
    val windowLayoutMode: WindowLayoutMode,
    val onOpenPanel: () -> Unit,
)

@Composable
internal fun MainRootPageContent(state: MainRootPageState) {
    when (state.destination) {
        BottomBarDestination.Home -> {
            MoeHomePage(
                wallpaperUri = state.home.wallpaperUri,
                wallpaperZoom = state.home.wallpaperZoom,
                wallpaperBiasX = state.home.wallpaperBiasX,
                wallpaperBiasY = state.home.wallpaperBiasY,
                isActive = state.isActive,
                pageProgress = state.home.pageProgress,
                onOpenPanel = state.onOpenPanel,
                windowLayoutMode = state.windowLayoutMode,
            )
        }

        BottomBarDestination.Proxy -> {
            ProxyPage(
                mainInnerPadding = state.mainInnerPadding,
                isActive = state.isActive,
            )
        }

        BottomBarDestination.Config -> {
            ProfilesPager(mainInnerPadding = state.mainInnerPadding, isActive = state.isActive)
        }
    }
}
