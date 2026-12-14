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

@file:Suppress("FunctionName", "KotlinDeprecation")

package com.github.yumeyucca.yumebox.screen.moe

import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.BatteryManager
import android.widget.Toast
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.statusBars
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.LocalView
import androidx.core.view.WindowCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.util.PollingTimerSpecs
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.presentation.component.recordAppPageBody
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.Bolt
import com.github.yumeyucca.yumebox.presentation.icon.yume.PackageCheck
import com.github.yumeyucca.yumebox.presentation.icon.yume.Palette
import com.github.yumeyucca.yumebox.presentation.icon.yume.Zashboard
import com.github.yumeyucca.yumebox.presentation.navigation.LocalDetailNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.LocalNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.navigation.WindowLayoutMode
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarDestination
import com.github.yumeyucca.yumebox.presentation.shell.LocalHandlePageChange
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.isDark
import com.github.yumeyucca.yumebox.presentation.util.findActivity
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.screen.home.HomeProxyControlState
import com.github.yumeyucca.yumebox.screen.home.HomeViewModel
import com.github.yumeyucca.yumebox.screen.settings.AppSettingsViewModel
import com.github.yumeyucca.yumebox.screen.settings.MoeWallpaperImporter
import com.github.yumeyucca.yumebox.update.AppUpdateSheet
import com.github.yumeyucca.yumebox.update.AppUpdateViewModel
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.koin.androidx.compose.koinViewModel

// The moe home backs its translucent cards with paper white in light mode; the themed surface
// reads as grey next to the wallpaper.
private val MoeHomeSurfaceLight = Color.White

@Composable
fun MoeHomePage(
    wallpaperUri: String,
    wallpaperZoom: Float = 1f,
    wallpaperBiasX: Float = 0f,
    wallpaperBiasY: Float = 0f,
    isActive: Boolean,
    /** Pager progress, handed down as state and read where it is drawn. */
    pageProgress: State<Float>,
    onOpenPanel: (() -> Unit)? = null,
    windowLayoutMode: WindowLayoutMode = WindowLayoutMode.Compact,
) {
    val homeViewModel = koinViewModel<HomeViewModel>()
    val appUpdateViewModel = koinViewModel<AppUpdateViewModel>()
    val appSettingsViewModel = koinViewModel<AppSettingsViewModel>()
    val context = LocalContext.current
    val wallpaperRevision by MoeWallpaperImporter.localRevision.collectAsState()
    val hapticFeedback = LocalHapticFeedback.current
    val scope = rememberCoroutineScope()
    val lifecycleOwner = LocalLifecycleOwner.current

    val screen by homeViewModel.uiState.collectAsState()
    val appUpdate by appUpdateViewModel.uiState.collectAsState()
    val update = appUpdate.update
    val appSettings = appSettingsViewModel.uiState.collectAsState()
    val moe by remember(appSettings) { derivedStateOf { appSettings.value.moeHome } }
    val moeHomeQuoteAuthor by appSettingsViewModel.moeHomeQuoteAuthor.state.collectAsState()
    val sidebarExpanded = moe.sidebarExpanded
    val statusBarSpacing by appSettingsViewModel.moeStatusBarSpacing.state.collectAsState()

    val statusBarInset = WindowInsets.statusBars.asPaddingValues().calculateTopPadding()
    val statusBarTop = if (statusBarSpacing) statusBarInset else MoeUi.Hero.containerHorizontalInset
    // The window picks the layout once here; neither layout composable inspects the window mode.
    val homeLayout =
        if (windowLayoutMode.usesSplitShell) {
            MoeHomeLayoutMode.Tablet
        } else {
            MoeHomeLayoutMode.Phone
        }

    val batteryPercent = rememberMoeBatteryPercent(context)
    var showHomeSettingsSheet by remember { mutableStateOf(false) }
    var homeSettingsSession by remember { mutableIntStateOf(0) }
    var showUpdateSheet by remember { mutableStateOf(false) }
    var wallpaperRefreshKey by remember { mutableIntStateOf(0) }

    // A refresh started from the update button must close when the check finds no release. The
    // button's action is remembered separately, so keying the sheet state on the version code
    // left it pointing at a stale state object.
    LaunchedEffect(update?.versionCode, appUpdate.isLoading) {
        if (update == null && !appUpdate.isLoading) showUpdateSheet = false
    }

    LaunchedEffect(isActive) {
        homeViewModel.setHomeScreenActive(isActive)
        if (isActive) {
            homeViewModel.reconcileRuntimeState()
        }
    }

    DisposableEffect(homeViewModel) { onDispose { homeViewModel.setHomeScreenActive(false) } }

    DisposableEffect(lifecycleOwner, homeViewModel, isActive) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME) {
                homeViewModel.reconcileRuntimeState()
                if (isActive) appUpdateViewModel.refresh()
                wallpaperRefreshKey++
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }
    LaunchedEffect(screen.uiError) {
        screen.uiError?.let { error ->
            context.toast(error, Toast.LENGTH_LONG)
            homeViewModel.consumeError()
        }
    }
    LaunchedEffect(screen.uiMessage) {
        screen.uiMessage?.let { message ->
            context.toast(message, Toast.LENGTH_SHORT)
            homeViewModel.consumeMessage()
        }
    }

    val isRunning = screen.controlState == HomeProxyControlState.Running
    // Tick at 1s only while visibly showing live running duration; otherwise update at minute boundaries.
    val nowState =
        produceState(
            initialValue = System.currentTimeMillis(),
            isActive,
            isRunning,
            screen.isRemoteController,
            lifecycleOwner,
        ) {
            if (!isActive) return@produceState
            lifecycleOwner.lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) {
                value = System.currentTimeMillis()
                if (isRunning && !screen.isRemoteController) {
                    PollingTimers.ticks(PollingTimerSpecs.MoeElapsedClock).collect {
                        value = System.currentTimeMillis()
                    }
                } else {
                    while (isActive) {
                        val current = System.currentTimeMillis()
                        val millisUntilNextMinute = 60_000L - (current % 60_000L)
                        delay(millisUntilNextMinute.coerceAtLeast(1_000L))
                        value = System.currentTimeMillis()
                    }
                }
            }
        }
    val isDarkHomeSurface = moe.themeMode.isDark()
    val contentSurface = if (isDarkHomeSurface) AppTheme.scheme.surface else MoeHomeSurfaceLight
    HomeStatusBarAppearance(
        isActive = isActive,
        statusBarSpacing = statusBarSpacing,
        isDarkHomeSurface = isDarkHomeSurface,
    )
    val handlePageChange = LocalHandlePageChange.current
    val rootNavigator = LocalNavigator.current
    val detailNavigator = LocalDetailNavigator.current
    // Settings is no longer a pager tab: the sidebar entry pushes it as a standalone page
    // (replacing the detail pane inside the tablet shell).
    val openSettingsPage: () -> Unit =
        remember(rootNavigator, detailNavigator) {
            val targetNavigator = detailNavigator ?: rootNavigator
            { targetNavigator.push(Route.Settings) }
        }
    val quoteText = moe.moeHomeQuote.ifBlank { YumeTxt.AppSettings.Interface.HomeQuoteDefault }
    val animatedSidebarToggleProgressState =
        animateFloatAsState(
            targetValue = if (sidebarExpanded) 1f else 0f,
            animationSpec =
                tween(
                    durationMillis = if (sidebarExpanded) 420 else 320,
                    easing =
                        if (sidebarExpanded) {
                            AnimationSpecs.EmphasizedDecelerate
                        } else {
                            AnimationSpecs.EmphasizedAccelerate
                        },
                ),
            label = "moe_sidebar_toggle",
        )

    // Order matters: stopping must never wait on the profile list, and a remote controller only
    // mirrors another device's state instead of toggling it.
    val handleProxyAction: () -> Unit = {
        val profile = screen.recommendedProfile
        when {
            screen.isRemoteController -> {}

            screen.controlState == HomeProxyControlState.Running -> {
                hapticFeedback.performHapticFeedback(HapticFeedbackType.VirtualKey)
                scope.launch { homeViewModel.stopProxy() }
            }

            !screen.controlState.canInteract -> {}

            profile == null || !screen.hasEnabledProfile -> {
                context.toast(YumeTxt.ProfilesVM.Error.ProfileNotExist, Toast.LENGTH_SHORT)
            }

            else -> {
                hapticFeedback.performHapticFeedback(HapticFeedbackType.VirtualKey)
                homeViewModel.startProxy(profileId = profile.uuid.toString(), mode = null)
            }
        }
    }

    // The long press, the palette entry and the edit sheet's wallpaper tile all land in the
    // appearance editor itself; picking a picture happens from the editor's own tool row.
    val openWallpaperEditor: () -> Unit =
        remember(rootNavigator, wallpaperUri, wallpaperZoom, wallpaperBiasX, wallpaperBiasY) {
            {
                rootNavigator.push(
                    Route.MoeWallpaperCrop(
                        wallpaperUri = wallpaperUri,
                        initialZoom = wallpaperZoom,
                        initialBiasX = wallpaperBiasX,
                        initialBiasY = wallpaperBiasY,
                    )
                )
            }
        }
    val homeSidebarIcons =
        remember(onOpenPanel, handlePageChange, openSettingsPage, openWallpaperEditor) {
            listOf(
                MoeSidebarIconItem(Yume.Zashboard) { onOpenPanel?.invoke() },
                MoeSidebarIconItem(Yume.PackageCheck) {
                    handlePageChange(BottomBarDestination.Config)
                },
                MoeSidebarIconItem(Yume.Bolt) { openSettingsPage() },
                MoeSidebarIconItem(Yume.Palette) {
                    hapticFeedback.performHapticFeedback(HapticFeedbackType.LongPress)
                    openWallpaperEditor()
                },
            )
        }

    val layoutState =
        MoeHomeLayoutState(
            wallpaperUri = wallpaperUri,
            wallpaperZoom = wallpaperZoom,
            wallpaperBiasX = wallpaperBiasX,
            wallpaperBiasY = wallpaperBiasY,
            statusBarTop = statusBarTop,
            pageProgress = pageProgress,
            sidebarProgress = pageProgress,
            sidebarToggleProgress = animatedSidebarToggleProgressState,
            batteryPercent = batteryPercent,
            sidebarIcons = homeSidebarIcons,
            contentSurface = contentSurface,
            isRunning = isRunning,
            runtimeStartedAt = screen.runtimeStartedAt,
            trafficNow = if (isRunning && isActive) screen.trafficNow else null,
            selectedServerName = screen.selectedServerName,
            selectedServerPing = screen.selectedServerPing,
            now = nowState,
            quote = quoteText,
            quoteAuthor = moeHomeQuoteAuthor,
            controlState = screen.controlState,
            canLaunch = screen.profilesLoaded && screen.profiles.isNotEmpty() && !screen.isRemoteController,
            isRemoteController = screen.isRemoteController,
            hasUpdate = update != null || appUpdate.isLoading,
            isFetchingUpdate = appUpdate.isLoading && update == null,
        )
    val currentToggleSidebar by
        rememberUpdatedState(
            newValue = {
                if (homeLayout == MoeHomeLayoutMode.Phone) {
                    appSettingsViewModel.onMoeSidebarExpandedChange(!sidebarExpanded)
                }
            }
        )
    val currentToggleProxy by rememberUpdatedState(handleProxyAction)
    val actions =
        remember(hapticFeedback, openWallpaperEditor) {
            MoeHomeActions(
                toggleSidebar = { currentToggleSidebar() },
                pickWallpaper = {
                    hapticFeedback.performHapticFeedback(HapticFeedbackType.LongPress)
                    openWallpaperEditor()
                },
                openSettings = {
                    homeSettingsSession++
                    showHomeSettingsSheet = true
                },
                toggleProxy = { currentToggleProxy() },
                openUpdate = { showUpdateSheet = true },
            )
        }
    CompositionLocalProvider(LocalWallpaperRefreshKey provides (wallpaperRefreshKey + wallpaperRevision.toInt())) {
        Box(Modifier.fillMaxSize().recordAppPageBody()) {
            with(actions) { MoeHomeLayout(layoutState, homeLayout) }
        }
    }

    MoeHomeSettingsSheet(
        show = showHomeSettingsSheet,
        session = homeSettingsSession,
        copy =
            MoeHomeCopy(
                quote = moe.moeHomeQuote,
                author = moeHomeQuoteAuthor,
            ),
        onSaveCopy = { edited ->
            appSettingsViewModel.onMoeHomeQuoteChange(edited.quote)
            appSettingsViewModel.onMoeHomeQuoteAuthorChange(edited.author)
        },
        onDismiss = { showHomeSettingsSheet = false },
    )

    AppUpdateSheet(
        show = showUpdateSheet,
        state = appUpdate,
        onDownload = appUpdateViewModel::startDownload,
        onDismiss = {
            showUpdateSheet = false
            appUpdateViewModel.cancelDownload()
        },
    )
}

/**
 * Light status-bar icons over the hero, and only while the home surface is actually showing. Leaving the page (or
 * turning the dynamic status-bar inset off) hands the icons back to the app-wide system-night-mode appearance, hence
 * the restore in [DisposableEffect].
 */
@Composable
private fun HomeStatusBarAppearance(
    isActive: Boolean,
    statusBarSpacing: Boolean,
    isDarkHomeSurface: Boolean,
) {
    val view = LocalView.current
    val activity = view.context.findActivity()
    val controller =
        remember(view, activity) {
            activity?.let { WindowCompat.getInsetsController(it.window, view) }
        }
    val heroOwnsStatusBar = isActive && !statusBarSpacing
    SideEffect {
        controller?.let { bar ->
            bar.isAppearanceLightStatusBars = !heroOwnsStatusBar && !isDarkHomeSurface
        }
    }
    // Remembered so dispose restores the latest appearance instead of the first composed one.
    val currentIsDarkHomeSurface by rememberUpdatedState(isDarkHomeSurface)
    DisposableEffect(controller) {
        onDispose {
            controller?.let { bar -> bar.isAppearanceLightStatusBars = !currentIsDarkHomeSurface }
        }
    }
}

@Composable
private fun rememberMoeBatteryPercent(context: Context): Int? {
    val percent by
        produceState<Int?>(initialValue = null, context) {
            value =
                withContext(Dispatchers.IO) {
                    val batteryIntent = context.registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
                    val level = batteryIntent?.getIntExtra(BatteryManager.EXTRA_LEVEL, -1) ?: -1
                    val scale = batteryIntent?.getIntExtra(BatteryManager.EXTRA_SCALE, -1) ?: -1
                    if (level >= 0 && scale > 0) {
                        ((level / scale.toFloat()) * 100).toInt().coerceIn(0, 100)
                    } else {
                        null
                    }
                }
        }
    return percent
}
