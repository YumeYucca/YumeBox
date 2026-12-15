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

import android.content.Context
import com.github.yumeyucca.yumebox.data.store.RemoteControllerStore
import com.github.yumeyucca.yumebox.runtime.api.CoreApi
import com.github.yumeyucca.yumebox.runtime.api.ProfileApi
import com.github.yumeyucca.yumebox.runtime.api.RuntimeCoreGateway
import com.github.yumeyucca.yumebox.runtime.api.appContextOrSelf
import com.github.yumeyucca.yumebox.runtime.client.access.CoreRouter
import com.github.yumeyucca.yumebox.runtime.service.RuntimeCoordinator
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.profile.ProfileService
import com.github.yumeyucca.yumebox.runtime.transport.CoreController
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import timber.log.Timber

/**
 * Composition-root implementation of [RuntimeCoreGateway].
 *
 * Lives in `app` because building a controller touches three layers: the local Unix-socket client (`CoreProcess`), the
 * remote controller client (`CoreController`) and profile CRUD (`ProfileService`). Keeping it here is what lets
 * `runtime:client` and every feature module compile without the service module on their classpath.
 */
class ServiceRuntimeCoreGateway(
    context: Context,
    private val coordinator: RuntimeCoordinator,
    private val profileService: ProfileService,
    private val remoteControllerStore: RemoteControllerStore,
) : RuntimeCoreGateway {
    private val appContext = context.appContextOrSelf
    private val mutex = Mutex()
    @Volatile private var coreApi: CoreApi? = null
    @Volatile private var profileApi: ProfileApi? = null
    private var remoteApi: CoreController? = null

    override suspend fun core(): CoreApi = coreApi ?: connect().first

    override suspend fun profile(): ProfileApi = profileApi ?: connect().second

    override suspend fun probeRemoteController(): Boolean =
        withContext(Dispatchers.IO) {
            val remote = mutex.withLock { ensureRemoteController() }
            remote.probe()
        }

    private suspend fun connect(): Pair<CoreApi, ProfileApi> =
        withContext(Dispatchers.IO) {
            mutex.withLock {
                val core = coreApi
                val profile = profileApi
                if (core != null && profile != null) return@withLock core to profile
                try {
                    val nextCore =
                        CoreRouter(
                            local = CoreProcess.controller(appContext),
                            remote = ensureRemoteController(),
                            route = { coordinator.routeNow() },
                        )
                    val nextProfile = profileService
                    coreApi = nextCore
                    profileApi = nextProfile
                    nextCore to nextProfile
                } catch (error: Throwable) {
                    coreApi = null
                    profileApi = null
                    if (error !is CancellationException) Timber.e(error, "Runtime backend init failed")
                    throw error
                }
            }
        }

    private fun ensureRemoteController(): CoreController =
        remoteApi
            ?: remoteControllerStore
                .let { store -> CoreController(backendProvider = { store.activeBackend() }) }
                .also { remoteApi = it }
}
