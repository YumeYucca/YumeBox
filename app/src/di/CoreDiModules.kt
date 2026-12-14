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
import com.github.yumeyucca.yumebox.analytics.ANALYTICS_ENDPOINT
import com.github.yumeyucca.yumebox.app.util.AppLanguageManager
import com.github.yumeyucca.yumebox.core.model.ConnectionSnapshot
import com.github.yumeyucca.yumebox.data.analytics.AnonymousAnalyticsReporter
import com.github.yumeyucca.yumebox.data.controller.*
import com.github.yumeyucca.yumebox.data.store.*
import com.github.yumeyucca.yumebox.data.store.room.createTrafficStatisticsDao
import com.github.yumeyucca.yumebox.data.update.AppUpdateRepository
import com.github.yumeyucca.yumebox.runtime.api.PreviewRuntimeControl
import com.github.yumeyucca.yumebox.runtime.api.RuntimeControl
import com.github.yumeyucca.yumebox.runtime.api.RuntimeCoreGateway
import com.github.yumeyucca.yumebox.runtime.api.RuntimeOwner
import com.github.yumeyucca.yumebox.runtime.api.RuntimePreferences
import com.github.yumeyucca.yumebox.runtime.client.ProfilesRepository
import com.github.yumeyucca.yumebox.runtime.client.ProxyFacade
import com.github.yumeyucca.yumebox.runtime.service.RuntimeCoordinator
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

    // Stores cache one StateFlow per instance, so every consumer must receive this exact object;
    // the
    // `shared` instances are also what Android services and runtime factories construct for
    // themselves.
    single { AppSettingsStore.shared }
    single { NetworkSettingsStore.shared }
    single { RemoteControllerStore.shared }
    single { RuntimePreferencesStore(get(), get()) }
    single<RuntimePreferences> { get<RuntimePreferencesStore>() }
    single { ProfileLinksStore.shared }
    single { FeatureStore.shared }
    single { ProxyDisplaySettingsStore.shared }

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
    single { AppSettingsController(get(), applyLanguage = AppLanguageManager::apply) }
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
    single<RuntimeCoreGateway> { ServiceRuntimeCoreGateway(androidContext()) }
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

    // One coordinator backs both runtime seams: the lifecycle commands and the preview process it
    // owns.
    single<RuntimeControl> { RuntimeCoordinator }
    single<PreviewRuntimeControl> { RuntimeCoordinator }
    single { RuntimeCoordinator.delayStore }
    single {
        ProxyFacade(
            context = androidContext(),
            preferences = get(),
            control = get(),
            previewControl = get(),
            gateway = get(),
            delayStore = get(),
            route = { RuntimeCoordinator.routeNow() },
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
        )
    }
}
