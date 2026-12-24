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

@file:Suppress("UnusedSymbol", "CanBeParameter")

package com.github.yumeyucca.yumebox.screen.settings

import android.app.Application
import androidx.lifecycle.viewModelScope
import com.github.yumeyucca.yumebox.BuildInfo
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.MoeSidebarStyle
import com.github.yumeyucca.yumebox.core.model.ThemeMode
import com.github.yumeyucca.yumebox.core.runtime.moeWallpaperFile
import com.github.yumeyucca.yumebox.core.util.stateInWhileSubscribed
import com.github.yumeyucca.yumebox.data.controller.AppSettingsController
import com.github.yumeyucca.yumebox.data.model.AppLanguage
import com.github.yumeyucca.yumebox.data.model.NotificationLineContent
import com.github.yumeyucca.yumebox.data.store.AppSettingsStore
import com.github.yumeyucca.yumebox.data.store.FeatureStore
import com.github.yumeyucca.yumebox.data.store.Preference
import com.github.yumeyucca.yumebox.presentation.base.ContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import com.github.yumeyucca.yumebox.presentation.theme.DEFAULT_THEME_SEED_ARGB
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.runtime.api.XiaomiAutoStart
import com.github.yumeyucca.yumebox.runtime.service.notification.HyperOsIsland
import com.github.yumeyucca.yumebox.runtime.service.shizuku.ShizukuManager
import com.github.yumeyucca.yumebox.update.AppUpdateChannel
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

data class AppSettingsUiState(
    val behavior: AppSettingsViewModel.BehaviorSectionState = AppSettingsViewModel.BehaviorSectionState(),
    val interfaceSection: AppSettingsViewModel.InterfaceSectionState = AppSettingsViewModel.InterfaceSectionState(),
    val shizuku: AppSettingsViewModel.ShizukuAccessState = AppSettingsViewModel.ShizukuAccessState(),
    val privacy: AppSettingsViewModel.PrivacySectionState = AppSettingsViewModel.PrivacySectionState(),
    val network: AppSettingsViewModel.NetworkSectionState = AppSettingsViewModel.NetworkSectionState(),
    val moeHome: AppSettingsViewModel.MoeHomeSectionState = AppSettingsViewModel.MoeHomeSectionState(),
    override val isLoading: Boolean = false,
    override val error: String? = null,
    override val message: String? = null,
) : LoadableState<AppSettingsUiState> {
    override fun withLoading(loading: Boolean): AppSettingsUiState = copy(isLoading = loading)

    override fun withError(error: String?): AppSettingsUiState = copy(error = error)

    override fun withMessage(message: String?): AppSettingsUiState = copy(message = message)
}

class AppSettingsViewModel(
    private val application: Application,
    private val settings: AppSettingsStore,
    private val featureStore: FeatureStore,
    private val controller: AppSettingsController,
    private val shizukuManager: ShizukuManager,
    private val wallpaperImporter: MoeWallpaperImporter,
) : ContractStateViewModel<AppSettingsUiState, Unit>(AppSettingsUiState()) {
    val themeMode: Preference<ThemeMode> = settings.themeMode
    val appLanguage: Preference<AppLanguage> = settings.appLanguage
    val themeSeedColorArgb: Preference<Long> = settings.themeAccentColorArgb
    val automaticRestart: Preference<Boolean> = settings.automaticRestart
    val autoUpdateCurrentProfileOnStart: Preference<Boolean> = settings.autoUpdateCurrentProfileOnStart
    val excludeFromRecents: Preference<Boolean> = settings.excludeFromRecents
    val showTrafficNotification: Preference<Boolean> = settings.showTrafficNotification
    val liveUpdatesEnabled: Preference<Boolean> = settings.liveUpdatesEnabled
    val notificationFirstLine: Preference<NotificationLineContent> = settings.notificationFirstLine
    val notificationSecondLine: Preference<NotificationLineContent> = settings.notificationSecondLine
    val notificationFirstLineText: Preference<String> = settings.notificationFirstLineText
    val notificationSecondLineText: Preference<String> = settings.notificationSecondLineText
    val liquidGlassEnabled: Preference<Boolean> = settings.liquidGlassEnabled
    val smoothCornerEnabled: Preference<Boolean> = settings.smoothCornerEnabled
    val blurEnabled: Preference<Boolean> = settings.blurEnabled
    val reduceTransparency: Preference<Boolean> = settings.reduceTransparency
    val classicHomeEnabled: Preference<Boolean> = settings.classicHomeEnabled
    val useSystemWallpaper: Preference<Boolean> = settings.useSystemWallpaper
    val moeWallpaperUri: Preference<String> = settings.moeWallpaperUri
    val moeWallpaperSourceUri: Preference<String> = settings.moeWallpaperSourceUri
    val moeWallpaperZoom: Preference<Float> = settings.moeWallpaperZoom
    val moeWallpaperBiasX: Preference<Float> = settings.moeWallpaperBiasX
    val moeWallpaperBiasY: Preference<Float> = settings.moeWallpaperBiasY
    val moeHomeQuote: Preference<String> = settings.moeHomeQuote
    val moeHomeQuoteAuthor: Preference<String> = settings.moeHomeQuoteAuthor
    val moeSidebarExpanded: Preference<Boolean> = settings.moeSidebarExpanded
    val moeSidebarStyle = settings.moeSidebarStyle.state
    val moeStatusBarSpacing: Preference<Boolean> = settings.moeStatusBarSpacing
    val splitLeftRatio: Preference<Float> = settings.splitLeftRatio
    val pageScale: Preference<Float> = settings.pageScale
    val predictiveBackEnabled: Preference<Boolean> = settings.predictiveBackEnabled
    val predictiveBackMaxProgress: Preference<Float> = settings.predictiveBackMaxProgress
    val exitUiWhenBackground: Preference<Boolean> = featureStore.exitUiWhenBackground
    val superIslandEnabled: Preference<Boolean> = settings.superIslandEnabled

    val customUserAgent: Preference<String> = settings.customUserAgent
    val autoCheckUpdate: Preference<Boolean> = settings.autoCheckUpdate
    val updateChannel: Preference<String> = settings.updateChannel

    data class BehaviorSectionState(
        val automaticRestart: Boolean = false,
        val autoUpdateCurrentProfileOnStart: Boolean = false,
    )

    private val behaviorSectionState: StateFlow<BehaviorSectionState> =
        combine(automaticRestart.state, autoUpdateCurrentProfileOnStart.state) { restart, autoUpdate ->
                BehaviorSectionState(
                    automaticRestart = restart,
                    autoUpdateCurrentProfileOnStart = autoUpdate,
                )
            }
            .stateInWhileSubscribed(
                viewModelScope,
                BehaviorSectionState(
                    automaticRestart = automaticRestart.value,
                    autoUpdateCurrentProfileOnStart = autoUpdateCurrentProfileOnStart.value,
                ),
            )

    data class InterfaceSectionState(
        val themeMode: ThemeMode = ThemeMode.Auto,
        val appLanguage: AppLanguage = AppLanguage.System,
        val themeSeedColorArgb: Long = DEFAULT_THEME_SEED_ARGB,
        val liquidGlassEnabled: Boolean = false,
        val pageScale: Float = 1f,
        val classicHomeEnabled: Boolean = false,
        val useSystemWallpaper: Boolean = true,
    )

    private val interfaceSectionState: StateFlow<InterfaceSectionState> =
        combine(
                combine(themeMode.state, appLanguage.state, themeSeedColorArgb.state) { theme, lang, seed ->
                    InterfaceSectionState(
                        themeMode = theme,
                        appLanguage = lang,
                        themeSeedColorArgb = seed,
                    )
                },
                combine(
                    liquidGlassEnabled.state,
                    pageScale.state,
                    classicHomeEnabled.state,
                    useSystemWallpaper.state,
                ) { glass, scale, classic, systemWallpaper ->
                    InterfaceSectionExtras(
                        liquidGlassEnabled = glass,
                        pageScale = scale,
                        classicHomeEnabled = classic,
                        useSystemWallpaper = systemWallpaper,
                    )
                },
            ) { base, extra ->
                base.copy(
                    liquidGlassEnabled = extra.liquidGlassEnabled,
                    pageScale = extra.pageScale,
                    classicHomeEnabled = extra.classicHomeEnabled,
                    useSystemWallpaper = extra.useSystemWallpaper,
                )
            }
            .stateInWhileSubscribed(
                viewModelScope,
                InterfaceSectionState(
                    themeMode = themeMode.value,
                    appLanguage = appLanguage.value,
                    themeSeedColorArgb = themeSeedColorArgb.value,
                    liquidGlassEnabled = liquidGlassEnabled.value,
                    pageScale = pageScale.value,
                    classicHomeEnabled = classicHomeEnabled.value,
                    useSystemWallpaper = useSystemWallpaper.value,
                ),
            )

    private data class InterfaceSectionExtras(
        val liquidGlassEnabled: Boolean,
        val pageScale: Float,
        val classicHomeEnabled: Boolean,
        val useSystemWallpaper: Boolean,
    )

    /** Live Shizuku / Super Island access for the service section. */
    data class ShizukuAccessState(
        val islandSupported: Boolean = false,
        val running: Boolean = false,
        val granted: Boolean = false,
    ) {
        val statusText: String
            get() =
                when {
                    !running -> YumeTxt.AppSettings.ServiceSection.ShizukuStatusUnavailable
                    !granted -> YumeTxt.AppSettings.ServiceSection.ShizukuStatusPending
                    else -> YumeTxt.AppSettings.ServiceSection.ShizukuStatusGranted
                }
    }

    private val _shizukuAccess = MutableStateFlow(ShizukuAccessState(islandSupported = HyperOsIsland.isSupported()))
    private val shizukuAccess: StateFlow<ShizukuAccessState> = _shizukuAccess.asStateFlow()

    /** Called when the section appears and on every resume. */
    fun refreshShizukuAccess() {
        _shizukuAccess.value = readShizukuAccess()
    }

    private fun readShizukuAccess(): ShizukuAccessState {
        val running = shizukuManager.isRunning()
        return ShizukuAccessState(
            islandSupported = _shizukuAccess.value.islandSupported,
            running = running,
            granted = running && shizukuManager.hasPermission(),
        )
    }

    /** Opens Shizuku, reports readiness, or requests the permission, depending on the live state. */
    fun onShizukuAccessClick() {
        val access = readShizukuAccess().also { _shizukuAccess.value = it }
        when {
            !access.running -> {
                if (!shizukuManager.openShizuku(application)) {
                    application.toast(YumeTxt.AppSettings.ServiceSection.ShizukuNotRunning)
                }
            }

            access.granted -> {
                application.toast(YumeTxt.AppSettings.ServiceSection.ShizukuReady)
            }

            else -> {
                shizukuManager.requestPermission { allowed ->
                    viewModelScope.launch {
                        refreshShizukuAccess()
                        application.toast(
                            if (allowed) {
                                YumeTxt.AppSettings.ServiceSection.ShizukuReady
                            } else {
                                YumeTxt.AppSettings.ServiceSection.ShizukuPermissionRequired
                            }
                        )
                    }
                }
            }
        }
    }

    data class PrivacySectionState(val excludeFromRecents: Boolean = false)

    private val privacySectionState: StateFlow<PrivacySectionState> =
        excludeFromRecents.state
            .map { exclude -> PrivacySectionState(excludeFromRecents = exclude) }
            .stateInWhileSubscribed(
                viewModelScope,
                PrivacySectionState(excludeFromRecents = excludeFromRecents.value),
            )

    data class NetworkSectionState(
        val autoCheckUpdate: Boolean = true,
        val customUserAgent: String = "",
        val updateChannel: AppUpdateChannel = AppUpdateChannel.Release,
    )

    private val networkSectionState: StateFlow<NetworkSectionState> =
        combine(
                customUserAgent.state,
                autoCheckUpdate.state,
                updateChannel.state,
            ) { userAgent, autoCheck, channel ->
                NetworkSectionState(
                    autoCheckUpdate = autoCheck,
                    customUserAgent = userAgent,
                    updateChannel = AppUpdateChannel.resolve(channel, BuildInfo.UPDATE_CHANNEL),
                )
            }
            .stateInWhileSubscribed(
                viewModelScope,
                NetworkSectionState(
                    autoCheckUpdate = autoCheckUpdate.value,
                    customUserAgent = customUserAgent.value,
                    updateChannel = AppUpdateChannel.resolve(updateChannel.value, BuildInfo.UPDATE_CHANNEL),
                ),
            )

    data class MoeHomeSectionState(
        val themeMode: ThemeMode = ThemeMode.Auto,
        val classicHomeEnabled: Boolean = false,
        val useSystemWallpaper: Boolean = true,
        val moeHomeQuote: String = "",
        val sidebarExpanded: Boolean = false,
    )

    private val moeHomeSectionState: StateFlow<MoeHomeSectionState> =
        combine(
                themeMode.state,
                classicHomeEnabled.state,
                useSystemWallpaper.state,
                moeHomeQuote.state,
                moeSidebarExpanded.state,
            ) { theme, classic, systemWallpaper, quote, sidebar ->
                MoeHomeSectionState(
                    themeMode = theme,
                    classicHomeEnabled = classic,
                    useSystemWallpaper = systemWallpaper,
                    moeHomeQuote = quote,
                    sidebarExpanded = sidebar,
                )
            }
            .stateInWhileSubscribed(
                viewModelScope,
                MoeHomeSectionState(
                    themeMode = themeMode.value,
                    classicHomeEnabled = classicHomeEnabled.value,
                    useSystemWallpaper = useSystemWallpaper.value,
                    moeHomeQuote = moeHomeQuote.value,
                    sidebarExpanded = moeSidebarExpanded.value,
                ),
            )

    override val uiState: StateFlow<AppSettingsUiState> =
        combine(
                combine(behaviorSectionState, privacySectionState) { behavior, privacy -> behavior to privacy },
                interfaceSectionState,
                shizukuAccess,
                networkSectionState,
                moeHomeSectionState,
            ) { (behavior, privacy), interfaceSection, shizuku, network, moe ->
                AppSettingsUiState(
                    behavior = behavior,
                    interfaceSection = interfaceSection,
                    shizuku = shizuku,
                    privacy = privacy,
                    network = network,
                    moeHome = moe,
                )
            }
            .stateInWhileSubscribed(
                viewModelScope,
                AppSettingsUiState(
                    behavior = behaviorSectionState.value,
                    interfaceSection = interfaceSectionState.value,
                    shizuku = shizukuAccess.value,
                    privacy = privacySectionState.value,
                    network = networkSectionState.value,
                    moeHome = moeHomeSectionState.value,
                ),
            )

    fun onThemeModeChange(mode: ThemeMode) = themeMode.set(mode)

    fun onThemeSeedColorChange(argb: Long) = themeSeedColorArgb.set(argb)

    fun onAppLanguageChange(language: AppLanguage) = controller.applyAppLanguage(language)

    fun onLiquidGlassEnabledChange(enabled: Boolean) = liquidGlassEnabled.set(enabled)

    fun onSmoothCornerEnabledChange(enabled: Boolean) = smoothCornerEnabled.set(enabled)

    fun onBlurEnabledChange(enabled: Boolean) = blurEnabled.set(enabled)

    fun onReduceTransparencyChange(enabled: Boolean) = reduceTransparency.set(enabled)

    fun onPredictiveBackMaxProgressChange(progress: Float) = predictiveBackMaxProgress.set(progress.coerceIn(1f, 100f))

    fun onPredictiveBackEnabledChange(enabled: Boolean) = predictiveBackEnabled.set(enabled)

    fun onUseSystemWallpaperChange(enabled: Boolean) = useSystemWallpaper.set(enabled)

    /**
     * Persists the selected Moe wallpaper by copying [sourceUri] into the app-private files dir and storing the
     * resulting `file://` path as [moeWallpaperUri], while remembering the original source in [moeWallpaperSourceUri]
     * for lazy re-import. If the copy fails the original source URI is persisted directly (degraded but working) and a
     * toast is shown.
     */
    fun applyMoeWallpaper(
        sourceUri: String,
        onApplied: () -> Unit,
    ) {
        viewModelScope.launch {
            useSystemWallpaper.set(false)
            val localPath = wallpaperImporter.importToLocal(application, sourceUri)
            if (localPath != null) {
                moeWallpaperUri.set(localPath)
                moeWallpaperSourceUri.set(sourceUri)
            } else {
                moeWallpaperUri.set(sourceUri)
                moeWallpaperSourceUri.set(sourceUri)
                application.toast(YumeTxt.AppSettings.Interface.HomeWallpaperImportFailed)
            }
            onApplied()
        }
    }

    fun onMoeWallpaperCropChange(
        zoom: Float,
        biasX: Float,
        biasY: Float,
    ) {
        moeWallpaperZoom.set(zoom.coerceIn(1f, 5f))
        moeWallpaperBiasX.set(biasX.coerceIn(-1f, 1f))
        moeWallpaperBiasY.set(biasY.coerceIn(-1f, 1f))
    }

    fun onMoeHomeQuoteChange(quote: String) = moeHomeQuote.set(quote)

    fun onMoeHomeQuoteAuthorChange(author: String) = moeHomeQuoteAuthor.set(author)

    fun onMoeSidebarExpandedChange(expanded: Boolean) = moeSidebarExpanded.set(expanded)

    fun onMoeSidebarStyleChange(style: MoeSidebarStyle) = settings.moeSidebarStyle.set(style)

    fun onMoeStatusBarSpacingChange(enabled: Boolean) = moeStatusBarSpacing.set(enabled)

    fun onSplitLeftRatioChange(ratio: Float) = splitLeftRatio.set(ratio.coerceIn(0.05f, 0.95f))

    fun clearMoeWallpaperUri(onCleared: () -> Unit = {}) {
        viewModelScope.launch {
            withContext(Dispatchers.IO) { runCatching { application.moeWallpaperFile().delete() } }
            moeWallpaperUri.set("")
            moeWallpaperSourceUri.set("")
            onMoeWallpaperCropChange(zoom = 1f, biasX = 0f, biasY = 0f)
            onCleared()
        }
    }

    fun onPageScaleChange(scale: Float) = pageScale.set(scale)

    /**
     * One switch owns boot autostart. On MIUI/HyperOS the ROM additionally gates the boot dispatch behind a private
     * autostart switch, so enabling sends the user there when it is still off.
     */
    fun onAutomaticRestartChange(enabled: Boolean) {
        automaticRestart.set(enabled)
        if (!enabled || !XiaomiAutoStart.isSupported()) return
        if (XiaomiAutoStart.readState(application) == XiaomiAutoStart.State.ENABLED) return
        application.toast(YumeTxt.AppSettings.Behavior.SystemAutoStartGrantToast)
        XiaomiAutoStart.openSettings(application)
    }

    fun onAutoUpdateCurrentProfileOnStartChange(enabled: Boolean) = autoUpdateCurrentProfileOnStart.set(enabled)

    fun onExcludeFromRecentsChange(exclude: Boolean) = excludeFromRecents.set(exclude)

    fun onShowTrafficNotificationChange(show: Boolean) = showTrafficNotification.set(show)

    fun onLiveUpdatesEnabledChange(enabled: Boolean) = liveUpdatesEnabled.set(enabled)

    fun onNotificationFirstLineChange(content: NotificationLineContent) = notificationFirstLine.set(content)

    fun onNotificationSecondLineChange(content: NotificationLineContent) = notificationSecondLine.set(content)

    fun onNotificationFirstLineTextChange(text: String) = notificationFirstLineText.set(text)

    fun onNotificationSecondLineTextChange(text: String) = notificationSecondLineText.set(text)

    fun onSuperIslandEnabledChange(enabled: Boolean) = superIslandEnabled.set(enabled)

    fun applyCustomUserAgent(userAgent: String) = controller.applyCustomUserAgent(userAgent)

    fun onAutoCheckUpdateChange(enabled: Boolean) = autoCheckUpdate.set(enabled)

    fun onUpdateChannelChange(channel: AppUpdateChannel) = updateChannel.set(channel.key)
}
