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
 */

package com.github.yumeyucca.yumebox.screen.settings.backup

import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.data.store.*
import com.github.yumeyucca.yumebox.runtime.client.ProxyFacade
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileStore
import java.util.*

internal class BackupStoreAdapter(
    private val appSettings: AppSettingsStore,
    private val networkSettings: NetworkSettingsStore,
    private val featureSettings: FeatureStore,
    private val proxyDisplaySettings: ProxyDisplaySettingsStore,
    private val profileLinks: ProfileLinksStore,
    private val remoteController: RemoteControllerStore,
    private val proxyFacade: ProxyFacade,
    private val mmkvProvider: MMKVProvider,
    private val profileStore: ProfileStore,
    private val serviceStore: ServiceStore,
) {
    /**
     * [redactRemoteSecrets] is true for anything the user can share (export, merge base). The pre-restore rollback
     * keeps the secrets: that snapshot is the only recovery path after a failed restore has already cleared MMKV.
     */
    fun collectPayload(redactRemoteSecrets: Boolean = true): BackupPayload =
        BackupPayload(
            appSettings =
                AppSettingsBackup(
                    themeMode = appSettings.themeMode.value,
                    appLanguage = appSettings.appLanguage.value,
                    themeAccentColorArgb = appSettings.themeAccentColorArgb.value,
                    homePreviewGuideShown = appSettings.homePreviewGuideShown.value,
                    automaticRestart = appSettings.automaticRestart.value,
                    autoUpdateCurrentProfileOnStart = appSettings.autoUpdateCurrentProfileOnStart.value,
                    excludeFromRecents = appSettings.excludeFromRecents.value,
                    showTrafficNotification = appSettings.showTrafficNotification.value,
                    liveUpdatesEnabled = appSettings.liveUpdatesEnabled.value,
                    notificationFirstLine = appSettings.notificationFirstLine.value,
                    notificationSecondLine = appSettings.notificationSecondLine.value,
                    notificationFirstLineText = appSettings.notificationFirstLineText.value,
                    notificationSecondLineText = appSettings.notificationSecondLineText.value,
                    superIslandEnabled = appSettings.superIslandEnabled.value,
                    liquidGlassEnabled = appSettings.liquidGlassEnabled.value,
                    smoothCornerEnabled = appSettings.smoothCornerEnabled.value,
                    blurEnabled = appSettings.blurEnabled.value,
                    reduceTransparency = appSettings.reduceTransparency.value,
                    classicHomeEnabled = appSettings.classicHomeEnabled.value,
                    useSystemWallpaper = appSettings.useSystemWallpaper.value,
                    systemWallpaperPermissionRequested = appSettings.systemWallpaperPermissionRequested.value,
                    moeWallpaperUri = appSettings.moeWallpaperUri.value,
                    moeWallpaperSourceUri = appSettings.moeWallpaperSourceUri.value,
                    moeWallpaperZoom = appSettings.moeWallpaperZoom.value,
                    moeWallpaperBiasX = appSettings.moeWallpaperBiasX.value,
                    moeWallpaperBiasY = appSettings.moeWallpaperBiasY.value,
                    moeHomeQuote = appSettings.moeHomeQuote.value,
                    moeHomeQuoteAuthor = appSettings.moeHomeQuoteAuthor.value,
                    moeSidebarExpanded = appSettings.moeSidebarExpanded.value,
                    moeSidebarStyle = appSettings.moeSidebarStyle.value,
                    moeStatusBarSpacing = appSettings.moeStatusBarSpacing.value,
                    splitLeftRatio = appSettings.splitLeftRatio.value,
                    pageScale = appSettings.pageScale.value,
                    predictiveBackEnabled = appSettings.predictiveBackEnabled.value,
                    predictiveBackMaxProgress = appSettings.predictiveBackMaxProgress.value,
                    customUserAgent = appSettings.customUserAgent.value,
                    autoCheckUpdate = appSettings.autoCheckUpdate.value,
                    updateChannel = appSettings.updateChannel.value,
                ),
            networkSettings =
                NetworkSettingsBackup(
                    runMode = networkSettings.runMode.value,
                    bypassPrivateNetwork = networkSettings.bypassPrivateNetwork.value,
                    dnsHijack = networkSettings.dnsHijack.value,
                    allowBypass = networkSettings.allowBypass.value,
                    enableIPv6 = networkSettings.enableIPv6.value,
                    systemProxy = networkSettings.systemProxy.value,
                    disableAllOverride = networkSettings.disableAllOverride.value,
                    controlChannel = networkSettings.controlChannel.value,
                    tunStack = networkSettings.tunStack.value,
                    tunRouteExcludeAddress = networkSettings.tunRouteExcludeAddress.value,
                    tunIfName = networkSettings.tunIfName.value,
                    tunMtu = networkSettings.tunMtu.value,
                    tunAutoRoute = networkSettings.tunAutoRoute.value,
                    tunStrictRoute = networkSettings.tunStrictRoute.value,
                    tunAutoRedirect = networkSettings.tunAutoRedirect.value,
                    tunIncludeAndroidUser = networkSettings.tunIncludeAndroidUser.value,
                    tunDnsMode = networkSettings.tunDnsMode.value,
                    tunFakeIpRange = networkSettings.tunFakeIpRange.value,
                    tunFakeIpRange6 = networkSettings.tunFakeIpRange6.value,
                    accessControlMode = networkSettings.accessControlMode.value,
                    accessControlPackages = networkSettings.accessControlPackages.value,
                    accessControlSelectedFirst = networkSettings.accessControlSelectedFirst.value,
                    accessControlShowSystemApps = networkSettings.accessControlShowSystemApps.value,
                    accessControlSortMode = networkSettings.accessControlSortMode.value,
                    accessControlImportStrategy = networkSettings.accessControlImportStrategy.value,
                    wifiAutomationEnabled = networkSettings.wifiAutomationEnabled.value,
                    wifiAutomationLocationRequested = networkSettings.wifiAutomationLocationRequested.value,
                    wifiAutomationRules = networkSettings.wifiAutomationRules.value,
                    wifiAutomationOtherWifiAction = networkSettings.wifiAutomationOtherWifiAction.value,
                    wifiAutomationNoWifiAction = networkSettings.wifiAutomationNoWifiAction.value,
                    wifiAutomationOtherWifiProfileUuid = networkSettings.wifiAutomationOtherWifiProfileUuid.value,
                    wifiAutomationNoWifiProfileUuid = networkSettings.wifiAutomationNoWifiProfileUuid.value,
                ),
            featureSettings =
                FeatureSettingsBackup(
                    allowLanAccess = featureSettings.allowLanAccess.value,
                    backendPort = featureSettings.backendPort.value,
                    frontendPort = featureSettings.frontendPort.value,
                    selectedPanelType = featureSettings.selectedPanelType.value,
                    panelOpenMode = featureSettings.panelOpenMode.value,
                    panelProtocol = featureSettings.panelProtocol.value,
                    showWebControlInProxy = featureSettings.showWebControlInProxy.value,
                    exitUiWhenBackground = featureSettings.exitUiWhenBackground.value,
                    subStoreAutoCloseMode = featureSettings.subStoreAutoCloseMode.value,
                    isFirstOpen = featureSettings.isFirstOpen,
                ),
            proxyDisplaySettings =
                ProxyDisplaySettingsBackup(
                    sortMode = proxyDisplaySettings.sortMode.value,
                    displayMode = proxyDisplaySettings.displayMode.value,
                    proxyMode = proxyDisplaySettings.proxyMode.value,
                    sheetHeightFraction = proxyDisplaySettings.sheetHeightFraction.value,
                ),
            profileLinks =
                ProfileLinksBackup(
                    linkOpenMode = profileLinks.linkOpenMode.value,
                    links = profileLinks.links.value,
                    defaultLinkId = profileLinks.defaultLinkId.value,
                ),
            remoteController =
                RemoteControllerBackup(
                    controllerEnabled = remoteController.controllerEnabled.value,
                    backends =
                        if (redactRemoteSecrets) remoteController.backends.value.map { it.copy(secret = "") }
                        else remoteController.backends.value,
                    activeBackendId = remoteController.activeBackendId.value,
                ),
            profiles =
                ProfilesBackup(
                    imported = profileStore.loadImported().map(ImportedBackup::from),
                    profileOrder = profileStore.loadProfileOrder().map(UUID::toString),
                ),
            service = ServiceBackup(activeProfile = serviceStore.activeProfile?.toString()),
        )

    fun clearAndApply(payload: BackupPayload) {
        val previousRemoteBackends = remoteController.backends.value
        clearConfigurationStores()
        applyAppSettings(payload.appSettings)
        applyNetworkSettings(payload.networkSettings)
        applyFeatureSettings(payload.featureSettings)
        applyProxyDisplaySettings(payload.proxyDisplaySettings)
        applyProfileLinks(payload.profileLinks)
        applyRemoteController(payload.remoteController, previousRemoteBackends)
        applyProfiles(payload.profiles)
        serviceStore.activeProfile = payload.service.activeProfile?.let(UUID::fromString)
    }

    private fun clearConfigurationStores() {
        listOf(
                "settings",
                "network_settings",
                "substore",
                "proxy_display",
                "profile_links",
                "remote_controller",
                "service",
                "override_bindings",
            )
            .forEach { id -> mmkvProvider.getMMKV(id).clearAll() }
        profileStore.clear()
        refreshPreferenceCachesAfterRawClear()
    }

    private fun refreshPreferenceCachesAfterRawClear() {
        refreshAfterRawStoreClear(
            appSettings.themeMode,
            appSettings.appLanguage,
            appSettings.themeAccentColorArgb,
            appSettings.homePreviewGuideShown,
            appSettings.automaticRestart,
            appSettings.autoUpdateCurrentProfileOnStart,
            appSettings.excludeFromRecents,
            appSettings.showTrafficNotification,
            appSettings.liveUpdatesEnabled,
            appSettings.notificationFirstLine,
            appSettings.notificationSecondLine,
            appSettings.notificationFirstLineText,
            appSettings.notificationSecondLineText,
            appSettings.superIslandEnabled,
            appSettings.liquidGlassEnabled,
            appSettings.smoothCornerEnabled,
            appSettings.blurEnabled,
            appSettings.reduceTransparency,
            appSettings.classicHomeEnabled,
            appSettings.useSystemWallpaper,
            appSettings.systemWallpaperPermissionRequested,
            appSettings.moeWallpaperUri,
            appSettings.moeWallpaperSourceUri,
            appSettings.moeWallpaperZoom,
            appSettings.moeWallpaperBiasX,
            appSettings.moeWallpaperBiasY,
            appSettings.moeHomeQuote,
            appSettings.moeHomeQuoteAuthor,
            appSettings.moeSidebarExpanded,
            appSettings.moeSidebarStyle,
            appSettings.moeStatusBarSpacing,
            appSettings.splitLeftRatio,
            appSettings.pageScale,
            appSettings.predictiveBackEnabled,
            appSettings.predictiveBackMaxProgress,
            appSettings.customUserAgent,
            appSettings.autoCheckUpdate,
            appSettings.updateChannel,
        )
        refreshAfterRawStoreClear(
            networkSettings.runMode,
            networkSettings.bypassPrivateNetwork,
            networkSettings.dnsHijack,
            networkSettings.allowBypass,
            networkSettings.enableIPv6,
            networkSettings.systemProxy,
            networkSettings.disableAllOverride,
            networkSettings.controlChannel,
            networkSettings.tunStack,
            networkSettings.tunRouteExcludeAddress,
            networkSettings.tunIfName,
            networkSettings.tunMtu,
            networkSettings.tunAutoRoute,
            networkSettings.tunStrictRoute,
            networkSettings.tunAutoRedirect,
            networkSettings.tunIncludeAndroidUser,
            networkSettings.tunDnsMode,
            networkSettings.tunFakeIpRange,
            networkSettings.tunFakeIpRange6,
            networkSettings.accessControlMode,
            networkSettings.accessControlPackages,
            networkSettings.accessControlSelectedFirst,
            networkSettings.accessControlShowSystemApps,
            networkSettings.accessControlSortMode,
            networkSettings.accessControlImportStrategy,
            networkSettings.wifiAutomationEnabled,
            networkSettings.wifiAutomationLocationRequested,
            networkSettings.wifiAutomationRules,
            networkSettings.wifiAutomationOtherWifiAction,
            networkSettings.wifiAutomationNoWifiAction,
            networkSettings.wifiAutomationOtherWifiProfileUuid,
            networkSettings.wifiAutomationNoWifiProfileUuid,
        )
        refreshAfterRawStoreClear(
            featureSettings.allowLanAccess,
            featureSettings.backendPort,
            featureSettings.frontendPort,
            featureSettings.selectedPanelType,
            featureSettings.panelOpenMode,
            featureSettings.panelProtocol,
            featureSettings.showWebControlInProxy,
            featureSettings.exitUiWhenBackground,
            featureSettings.subStoreAutoCloseMode,
        )
        refreshAfterRawStoreClear(
            proxyDisplaySettings.sortMode,
            proxyDisplaySettings.displayMode,
            proxyDisplaySettings.proxyMode,
            proxyDisplaySettings.sheetHeightFraction,
        )
        refreshAfterRawStoreClear(
            profileLinks.linkOpenMode,
            profileLinks.links,
            profileLinks.defaultLinkId,
        )
        refreshAfterRawStoreClear(
            remoteController.controllerEnabled,
            remoteController.controllerAttached,
            remoteController.pausedLocalOwner,
            remoteController.pausedLocalMode,
            remoteController.backends,
            remoteController.activeBackendId,
        )
    }

    private fun applyAppSettings(value: AppSettingsBackup) {
        appSettings.themeMode.set(value.themeMode)
        appSettings.appLanguage.set(value.appLanguage)
        appSettings.themeAccentColorArgb.set(value.themeAccentColorArgb)
        appSettings.homePreviewGuideShown.set(value.homePreviewGuideShown)
        appSettings.automaticRestart.set(value.automaticRestart)
        appSettings.autoUpdateCurrentProfileOnStart.set(value.autoUpdateCurrentProfileOnStart)
        appSettings.excludeFromRecents.set(value.excludeFromRecents)
        appSettings.showTrafficNotification.set(value.showTrafficNotification)
        appSettings.liveUpdatesEnabled.set(value.liveUpdatesEnabled)
        appSettings.notificationFirstLine.set(value.notificationFirstLine)
        appSettings.notificationSecondLine.set(value.notificationSecondLine)
        appSettings.notificationFirstLineText.set(value.notificationFirstLineText)
        appSettings.notificationSecondLineText.set(value.notificationSecondLineText)
        appSettings.superIslandEnabled.set(value.superIslandEnabled)
        appSettings.liquidGlassEnabled.set(value.liquidGlassEnabled)
        appSettings.smoothCornerEnabled.set(value.smoothCornerEnabled)
        appSettings.blurEnabled.set(value.blurEnabled)
        appSettings.reduceTransparency.set(value.reduceTransparency)
        appSettings.classicHomeEnabled.set(value.classicHomeEnabled)
        appSettings.useSystemWallpaper.set(value.useSystemWallpaper)
        appSettings.systemWallpaperPermissionRequested.set(value.systemWallpaperPermissionRequested)
        appSettings.moeWallpaperUri.set(value.moeWallpaperUri)
        appSettings.moeWallpaperSourceUri.set(value.moeWallpaperSourceUri)
        appSettings.moeWallpaperZoom.set(value.moeWallpaperZoom)
        appSettings.moeWallpaperBiasX.set(value.moeWallpaperBiasX)
        appSettings.moeWallpaperBiasY.set(value.moeWallpaperBiasY)
        appSettings.moeHomeQuote.set(value.moeHomeQuote)
        appSettings.moeHomeQuoteAuthor.set(value.moeHomeQuoteAuthor)
        appSettings.moeSidebarExpanded.set(value.moeSidebarExpanded)
        appSettings.moeSidebarStyle.set(value.moeSidebarStyle)
        appSettings.moeStatusBarSpacing.set(value.moeStatusBarSpacing)
        appSettings.splitLeftRatio.set(value.splitLeftRatio)
        appSettings.pageScale.set(value.pageScale)
        appSettings.predictiveBackEnabled.set(value.predictiveBackEnabled)
        appSettings.predictiveBackMaxProgress.set(value.predictiveBackMaxProgress)
        appSettings.customUserAgent.set(value.customUserAgent)
        appSettings.autoCheckUpdate.set(value.autoCheckUpdate)
        appSettings.updateChannel.set(value.updateChannel)
    }

    private fun applyNetworkSettings(value: NetworkSettingsBackup) {
        networkSettings.runMode.set(value.runMode)
        networkSettings.bypassPrivateNetwork.set(value.bypassPrivateNetwork)
        networkSettings.dnsHijack.set(value.dnsHijack)
        networkSettings.allowBypass.set(value.allowBypass)
        networkSettings.enableIPv6.set(value.enableIPv6)
        networkSettings.systemProxy.set(value.systemProxy)
        networkSettings.disableAllOverride.set(value.disableAllOverride)
        networkSettings.controlChannel.set(value.controlChannel)
        networkSettings.tunStack.set(value.tunStack)
        networkSettings.tunRouteExcludeAddress.set(value.tunRouteExcludeAddress)
        networkSettings.tunIfName.set(value.tunIfName)
        networkSettings.tunMtu.set(value.tunMtu)
        networkSettings.tunAutoRoute.set(value.tunAutoRoute)
        networkSettings.tunStrictRoute.set(value.tunStrictRoute)
        networkSettings.tunAutoRedirect.set(value.tunAutoRedirect)
        networkSettings.tunIncludeAndroidUser.set(value.tunIncludeAndroidUser)
        networkSettings.tunDnsMode.set(value.tunDnsMode)
        networkSettings.tunFakeIpRange.set(value.tunFakeIpRange)
        networkSettings.tunFakeIpRange6.set(value.tunFakeIpRange6)
        networkSettings.accessControlMode.set(value.accessControlMode)
        networkSettings.accessControlPackages.set(value.accessControlPackages)
        networkSettings.accessControlSelectedFirst.set(value.accessControlSelectedFirst)
        networkSettings.accessControlShowSystemApps.set(value.accessControlShowSystemApps)
        networkSettings.accessControlSortMode.set(value.accessControlSortMode)
        networkSettings.accessControlImportStrategy.set(value.accessControlImportStrategy)
        networkSettings.wifiAutomationEnabled.set(value.wifiAutomationEnabled)
        networkSettings.wifiAutomationLocationRequested.set(value.wifiAutomationLocationRequested)
        networkSettings.wifiAutomationRules.set(value.wifiAutomationRules)
        networkSettings.wifiAutomationOtherWifiAction.set(value.wifiAutomationOtherWifiAction)
        networkSettings.wifiAutomationNoWifiAction.set(value.wifiAutomationNoWifiAction)
        networkSettings.wifiAutomationOtherWifiProfileUuid.set(value.wifiAutomationOtherWifiProfileUuid)
        networkSettings.wifiAutomationNoWifiProfileUuid.set(value.wifiAutomationNoWifiProfileUuid)
    }

    private fun applyFeatureSettings(value: FeatureSettingsBackup) {
        featureSettings.allowLanAccess.set(value.allowLanAccess)
        featureSettings.backendPort.set(value.backendPort)
        featureSettings.frontendPort.set(value.frontendPort)
        featureSettings.selectedPanelType.set(value.selectedPanelType)
        featureSettings.panelOpenMode.set(value.panelOpenMode)
        featureSettings.panelProtocol.set(value.panelProtocol)
        featureSettings.showWebControlInProxy.set(value.showWebControlInProxy)
        featureSettings.exitUiWhenBackground.set(value.exitUiWhenBackground)
        featureSettings.subStoreAutoCloseMode.set(value.subStoreAutoCloseMode)
        featureSettings.isFirstOpen = value.isFirstOpen
    }

    private fun applyProxyDisplaySettings(value: ProxyDisplaySettingsBackup) {
        proxyDisplaySettings.sortMode.set(value.sortMode)
        proxyDisplaySettings.displayMode.set(value.displayMode)
        proxyDisplaySettings.proxyMode.set(value.proxyMode)
        proxyDisplaySettings.sheetHeightFraction.set(value.sheetHeightFraction)
    }

    private fun applyProfileLinks(value: ProfileLinksBackup) {
        profileLinks.linkOpenMode.set(value.linkOpenMode)
        profileLinks.links.set(value.links)
        profileLinks.defaultLinkId.set(value.defaultLinkId)
    }

    private fun applyRemoteController(
        value: RemoteControllerBackup,
        previousBackends: List<RemoteBackend>,
    ) {
        val previousSecrets = previousBackends.associate { it.id to it.secret }
        remoteController.backends.set(
            value.backends.map { backend ->
                if (backend.secret.isBlank()) backend.copy(secret = previousSecrets[backend.id].orEmpty()) else backend
            }
        )
        remoteController.activeBackendId.set(value.activeBackendId)
        remoteController.controllerEnabled.set(value.controllerEnabled)
        proxyFacade.applyRemoteControllerState()
    }

    private fun applyProfiles(value: ProfilesBackup) {
        profileStore.saveImported(value.imported.map(ImportedBackup::toImported))
        profileStore.saveProfileOrder(value.profileOrder.map(UUID::fromString))
    }
}

internal fun mergeBackupPayload(local: BackupPayload, backup: BackupPayload): BackupPayload =
    local.copy(
        networkSettings =
            local.networkSettings.copy(
                tunRouteExcludeAddress =
                    mergeLocalFirst(
                        local.networkSettings.tunRouteExcludeAddress,
                        backup.networkSettings.tunRouteExcludeAddress,
                    ),
                tunIncludeAndroidUser =
                    mergeLocalFirst(
                        local.networkSettings.tunIncludeAndroidUser,
                        backup.networkSettings.tunIncludeAndroidUser,
                    ),
                accessControlPackages =
                    local.networkSettings.accessControlPackages + backup.networkSettings.accessControlPackages,
            ),
        profileLinks =
            local.profileLinks.copy(
                links =
                    mergeLocalFirst(
                        local.profileLinks.links,
                        backup.profileLinks.links,
                        ProfileLink::id,
                    ),
                defaultLinkId = local.profileLinks.defaultLinkId.ifBlank { backup.profileLinks.defaultLinkId },
            ),
        remoteController =
            local.remoteController.copy(
                backends =
                    mergeLocalFirst(
                        local.remoteController.backends,
                        backup.remoteController.backends,
                        RemoteBackend::id,
                    ),
                activeBackendId =
                    local.remoteController.activeBackendId.ifBlank { backup.remoteController.activeBackendId },
            ),
        profiles =
            local.profiles.copy(
                imported =
                    mergeLocalFirst(
                        local.profiles.imported,
                        backup.profiles.imported,
                        ImportedBackup::uuid,
                    ),
                profileOrder = mergeLocalFirst(local.profiles.profileOrder, backup.profiles.profileOrder),
            ),
        service = local.service.copy(activeProfile = local.service.activeProfile ?: backup.service.activeProfile),
    )

private fun <T> mergeLocalFirst(local: List<T>, backup: List<T>): List<T> = (local + backup).distinct()

private fun <T, K> mergeLocalFirst(
    local: List<T>,
    backup: List<T>,
    key: (T) -> K,
): List<T> = (local + backup).distinctBy(key)

internal fun refreshAfterRawStoreClear(vararg preferences: Preference<*>) {
    preferences.forEach { it.refresh() }
}
