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

package com.github.yumeyucca.yumebox.di

import com.github.yumeyucca.yumebox.BuildInfo
import com.github.yumeyucca.yumebox.MainActivity
import com.github.yumeyucca.yumebox.analytics.ANALYTICS_ENDPOINT
import com.github.yumeyucca.yumebox.app.util.AppLanguageManager
import com.github.yumeyucca.yumebox.core.model.ConnectionSnapshot
import com.github.yumeyucca.yumebox.core.runtime.StartupTaskCoordinator
import com.github.yumeyucca.yumebox.core.util.AutoStartSessionGate
import com.github.yumeyucca.yumebox.core.util.PollingTimers
import com.github.yumeyucca.yumebox.data.analytics.AnonymousAnalyticsReporter
import com.github.yumeyucca.yumebox.data.controller.*
import com.github.yumeyucca.yumebox.data.store.*
import com.github.yumeyucca.yumebox.data.store.room.createTrafficStatisticsDao
import com.github.yumeyucca.yumebox.data.update.AppUpdateRepository
import com.github.yumeyucca.yumebox.domain.model.ProxyDelayStore
import com.github.yumeyucca.yumebox.runtime.api.AppVisibilityTracker
import com.github.yumeyucca.yumebox.runtime.api.PreviewRuntimeControl
import com.github.yumeyucca.yumebox.runtime.api.RuntimeComponents
import com.github.yumeyucca.yumebox.runtime.api.RuntimeControl
import com.github.yumeyucca.yumebox.runtime.api.RuntimeCoreGateway
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.api.RuntimePreferences
import com.github.yumeyucca.yumebox.runtime.client.ProfilesRepository
import com.github.yumeyucca.yumebox.runtime.client.ProxyFacade
import com.github.yumeyucca.yumebox.runtime.client.session.ConnectionHistoryManager
import com.github.yumeyucca.yumebox.runtime.service.RuntimeCoordinator
import com.github.yumeyucca.yumebox.runtime.service.RuntimeFailureRecord
import com.github.yumeyucca.yumebox.runtime.service.RuntimeStatus
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.core.CoreArtifacts
import com.github.yumeyucca.yumebox.runtime.service.core.KernelManager
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonProbe
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonState
import com.github.yumeyucca.yumebox.runtime.service.profile.ImportedDao
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileConfigTester
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileProcessor
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileService
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileStore
import com.github.yumeyucca.yumebox.runtime.service.root.RootPackageShell
import com.github.yumeyucca.yumebox.runtime.service.session.RootRuntime
import com.github.yumeyucca.yumebox.runtime.service.session.SessionRuntimeSpecFactory
import com.github.yumeyucca.yumebox.runtime.service.shizuku.ShizukuManager
import com.github.yumeyucca.yumebox.screen.settings.MoeWallpaperImporter
import com.tencent.mmkv.MMKV
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.Flow
import org.koin.android.ext.koin.androidApplication
import org.koin.android.ext.koin.androidContext
import org.koin.core.module.Module
import org.koin.core.qualifier.named
import org.koin.dsl.module
import timber.log.Timber

const val APPLICATION_SCOPE_NAME = "applicationScope"

/** One named MMKV storage: the Koin qualifier and the on-disk id come from the same argument. */
private fun Module.mmkv(id: String) {
    single<MMKV>(named(id)) { get<MMKVProvider>().getMMKV(id) }
}

val appFoundationModule = module {
    single<CoroutineScope>(named(APPLICATION_SCOPE_NAME)) {
        CoroutineScope(
            SupervisorJob() +
                Dispatchers.Default +
                CoroutineExceptionHandler { _, error ->
                    Timber.e(error, "Uncaught failure in the application scope")
                }
        )
    }

    single { MMKVProvider() }
    mmkv("traffic_statistics")
    mmkv("service_cache")
    mmkv("settings")
    mmkv("network_settings")
    mmkv("remote_controller")
    mmkv("profile_links")
    mmkv("substore")
    mmkv("proxy_display")
    mmkv("profiles")
    mmkv("root_tun_state")

    single { AppSettingsStore(get(named("settings"))) }
    single { NetworkSettingsStore(get(named("network_settings"))) }
    single { RemoteControllerStore(get(named("remote_controller"))) }
    single { RuntimePreferencesStore(get(), get()) }
    single<RuntimePreferences> { get<RuntimePreferencesStore>() }
    single { ProfileLinksStore(get(named("profile_links"))) }
    single { FeatureStore(get(named("substore"))) }
    single { ProxyDisplaySettingsStore(get(named("proxy_display"))) }

    single { AutoStartSessionGate() }
    single { PollingTimers() }
    single { RootPackageShell() }
    single { ConnectionHistoryManager() }
    single { MoeWallpaperImporter() }
    single { AppLanguageManager() }
    single { StartupTaskCoordinator() }
    single { AppVisibilityTracker() }
    single { RuntimeComponents(android.content.ComponentName(androidContext(), MainActivity::class.java)) }
    single { ServiceStore() }
    single { RuntimeStatus() }
    single { ProfileStore(get(named("profiles"))) }
    single { ImportedDao(get()) }
    single { ShizukuManager() }
    single { RootDaemonState(get(named("root_tun_state"))) }
    single { RootDaemonProbe(get()) }
    single { RuntimeFailureRecord(get(named("service_cache"))) }
    single { KernelManager() }
    single { CoreArtifacts(get()) }
    single { ProfileConfigTester(get()) }
    single { ProfileProcessor(get(), get(), get(), get(), get()) }
    single { ProfileService(androidContext(), get(), get(), get(), get(), get()) }
    single { SessionRuntimeSpecFactory(androidContext(), get(), get(), get(), get()) }
    single { RootRuntime(get(), get(), get(), get(), get(), get(), get()) }
    single {
        RuntimeCoordinator(
            androidContext(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            get(),
            startupTasks = get(),
        )
    }
    single { ProxyDelayStore() }

    single { createTrafficStatisticsDao(androidApplication()) }
    single { TrafficStatisticsStore(get(named("traffic_statistics")), get()) }
}

val appDataRuntimeModule = module {
    single { AppUpdateRepository() }
    single {
        AnonymousAnalyticsReporter(
            mmkv = get<MMKVProvider>().getMMKV("settings"),
            endpoint = ANALYTICS_ENDPOINT,
            appVersion = BuildInfo.VERSION_NAME,
            versionCode = BuildInfo.VERSION_CODE,
        )
    }
    single { AppSettingsController(get(), applyLanguage = get<AppLanguageManager>()::apply) }
    single {
        val proxyFacade = get<ProxyFacade>()
        NetworkSettingsController(
            store = get(),
            isRunning = { proxyFacade.runtimeSnapshot.value.running },
            restartProxy = { mode -> proxyFacade.reloadProxy(mode) },
        )
    }
    single {
        val proxyFacade = get<ProxyFacade>()
        AccessControlController(
            store = get(),
            isRunning = { proxyFacade.isRunning.value },
            resolveActiveMode = {
                proxyFacade.runtimeSnapshot.value.let { snapshot ->
                    snapshot.runMode.takeIf {
                        snapshot.owner != RuntimeOwner.None && snapshot.owner != RuntimeOwner.RemoteController
                    }
                }
            },
            restartProxy = { mode -> proxyFacade.reloadProxy(mode) },
        )
    }
    single<RuntimeCoreGateway> { ServiceRuntimeCoreGateway(androidContext(), get(), get(), get()) }
    single {
        ProvidersController(
            context = androidContext(),
            queryProvidersAction = { get<RuntimeCoreGateway>().core().queryProviders() },
            updateProviderAction = { type, name ->
                get<RuntimeCoreGateway>().core().updateProvider(type, name)
            },
        )
    }

    single { ProfileBindingStore(androidContext()) }
    single<ProfileBindingProvider> { get<ProfileBindingStore>() }

    single { OverrideConfigStore(androidContext(), get()) }
    single<OverrideConfigProvider> { get<OverrideConfigStore>() }

    single { OverrideResolver(get(), get()) }
    single { OverrideService(androidContext(), get()) }
    single {
        val profilesRepository = get<ProfilesRepository>()
        ActiveProfileOverrideReloader(
            queryActiveProfile = { profilesRepository.queryActiveProfile() },
            bindingProvider = get(),
            overrideService = get(),
        )
    }

    single<RuntimeControl> { get<RuntimeCoordinator>() }
    single<PreviewRuntimeControl> { get<RuntimeCoordinator>() }
    single {
        val coordinator = get<RuntimeCoordinator>()
        ProxyFacade(
            context = androidContext(),
            preferences = get(),
            control = get(),
            previewControl = get(),
            gateway = get(),
            delayStore = get(),
            appVisibilityTracker = get(),
            pollingTimers = get(),
            connectionHistoryManager = get(),
            route = { coordinator.routeNow() },
        )
    }
    single { AppIdentityResolver(androidContext()) }
    single { ProfilesRepository(androidContext(), get()) }
    single {
        val proxyFacade = get<ProxyFacade>()
        AppTrafficStatisticsCollector(
            querySource =
                object : TrafficQuerySource {
                    override val isRunning: Flow<Boolean> = proxyFacade.isRunning

                    override fun currentProfileId(): String? = proxyFacade.currentProfile.value?.uuid?.toString()

                    override suspend fun queryConnections(): ConnectionSnapshot = proxyFacade.queryConnections()

                    override suspend fun queryActiveProfileId(): String? {
                        proxyFacade.refreshCurrentProfile()
                        return proxyFacade.currentProfile.value?.uuid?.toString()
                    }
                },
            trafficStatisticsStore = get(),
            appIdentityResolver = get(),
            pollingTimers = get(),
        )
    }
}
