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

package com.github.yumeyucca.yumebox.substore

import android.app.Service
import android.content.Intent
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import com.github.yumeyucca.yumebox.substore.engine.NativeLibraryManager
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicLong
import timber.log.Timber

class SubStoreService : Service() {
    @Volatile private var caseEngine: CaseEngine? = null
    @Volatile private var activeRequest: SubStoreServiceRequest? = null
    private val mainHandler = Handler(Looper.getMainLooper())
    private val serviceExecutor = Executors.newSingleThreadExecutor { runnable ->
        Thread(runnable, "SubStoreService-Control").apply { isDaemon = true }
    }
    private val generation = AtomicLong(0L)

    override fun onBind(intent: Intent): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val request = SubStoreServiceController.requestFrom(intent)
        val opGeneration = generation.incrementAndGet()
        serviceExecutor.execute {
            if (generation.get() != opGeneration) return@execute
            startOnWorker(request, startId, opGeneration)
        }
        // A sticky restart delivers a null intent, which would rebuild the engine on the default
        // ports and without the user's LAN setting; the request only exists in the start intent.
        return START_NOT_STICKY
    }

    override fun onDestroy() {
        super.onDestroy()
        generation.incrementAndGet()
        serviceExecutor.execute {
            cleanupService()
            serviceExecutor.shutdown()
        }
    }

    private fun startOnWorker(
        request: SubStoreServiceRequest,
        startId: Int,
        opGeneration: Long,
    ) {
        if (caseEngine != null && activeRequest == request) {
            SubStoreServiceController.markRunning()
            return
        }
        if (caseEngine != null) {
            cleanupService()
        }
        if (generation.get() != opGeneration) return

        runCatching {
            if (!SubStorePaths.isResourcesReady()) {
                error("Sub-Store resources are not installed")
            }
            if (NetworkUtil.isPortInUse(request.frontendPort) || NetworkUtil.isPortInUse(request.backendPort)) {
                error("Port ${request.frontendPort} or ${request.backendPort} is already in use")
            }

            if (!ensureJavetLibraryLoaded()) {
                error("Failed to load the Javet native library")
            }
            if (generation.get() != opGeneration) return

            val engine =
                CaseEngine(
                    backendPort = request.backendPort,
                    frontendPort = request.frontendPort,
                    allowLan = request.allowLan,
                    onTerminated = { terminated ->
                        // The service can be destroyed while the engine is winding down; its
                        // single-thread executor is already shut down by then.
                        runCatching {
                            serviceExecutor.execute { handleEngineTermination(terminated, startId) }
                        }
                    },
                )
            if (generation.get() != opGeneration) {
                runCatching { engine.stopServer() }
                return
            }
            caseEngine = engine

            if (!engine.isInitialized()) {
                error("Failed to initialize CaseEngine")
            }

            engine.startServer()
            activeRequest = request
            SubStoreServiceController.markRunning()
        }
            .onFailure { error ->
                Timber.e(error, "Sub-Store service start failed")
                cleanupService()
                mainHandler.post { stopSelf(startId) }
            }
    }

    private fun ensureJavetLibraryLoaded(): Boolean = runCatching {
        NativeLibraryManager.initialize(applicationContext)

        if (!NativeLibraryManager.isLibraryAvailable()) {
            Timber.e("Javet library is not downloaded")
            return false
        }

        val loaded = NativeLibraryManager.loadJniLibrary()
        if (!loaded) {
            Timber.e("Javet load failed: ${NativeLibraryManager.getLibraryStatus()}")
        }
        loaded
    }
        .getOrElse { error ->
            Timber.e(error, "Javet load error")
            false
        }

    private fun handleEngineTermination(engine: CaseEngine, startId: Int) {
        if (caseEngine !== engine) return
        resetState()
        mainHandler.post { stopSelfResult(startId) }
    }

    private fun cleanupService() {
        runCatching { caseEngine?.stopServer() }
            .onFailure { error -> Timber.e(error, "Failed to stop Sub-Store service") }
        resetState()
    }

    private fun resetState() {
        caseEngine = null
        activeRequest = null
        SubStoreServiceController.markStopped()
    }
}
