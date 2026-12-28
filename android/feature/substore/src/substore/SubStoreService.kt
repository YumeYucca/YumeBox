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
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.substore.engine.NativeLibraryManager
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicLong
import org.koin.core.component.KoinComponent
import org.koin.core.component.get
import timber.log.Timber

class SubStoreService : Service(), KoinComponent {
    private val paths by lazy { SubStorePaths(this) }
    private val controller by lazy { get<SubStoreServiceController>() }
    private val nativeLibraryManager by lazy { get<NativeLibraryManager>() }
    @Volatile private var caseEngine: CaseEngine? = null
    @Volatile private var activeRequest: SubStoreServiceRequest? = null
    private val mainHandler = Handler(Looper.getMainLooper())
    private val serviceExecutor = Executors.newSingleThreadExecutor { runnable ->
        Thread(runnable, "SubStoreService-Control").apply { isDaemon = true }
    }
    private val generation = AtomicLong(0L)

    override fun onBind(intent: Intent): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val request = controller.requestFrom(intent)
        val opGeneration = generation.incrementAndGet()
        serviceExecutor.execute {
            if (generation.get() != opGeneration) return@execute
            startOnWorker(request, startId, opGeneration)
        }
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
            controller.markRunning()
            return
        }
        if (caseEngine != null) {
            cleanupService()
        }
        if (generation.get() != opGeneration) return

        runCatching {
            if (!paths.isResourcesReady()) {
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
                    paths = paths,
                    backendPort = request.backendPort,
                    frontendPort = request.frontendPort,
                    allowLan = request.allowLan,
                    onTerminated = { terminated, failure ->
                        runCatching {
                            serviceExecutor.execute { handleEngineTermination(terminated, startId, failure) }
                        }
                    },
                )
            if (generation.get() != opGeneration) {
                runCatching { engine.stopServer() }
                return
            }
            caseEngine = engine

            engine.startServer()
            activeRequest = request
            controller.markRunning()
        }
            .onFailure { error ->
                if (generation.get() == opGeneration) reportFailure(error)
                cleanupService()
                mainHandler.post { stopSelf(startId) }
            }
    }

    private fun ensureJavetLibraryLoaded(): Boolean = runCatching {
        if (!nativeLibraryManager.isLibraryAvailable()) {
            Timber.e("Javet library is not downloaded")
            return false
        }

        val loaded = nativeLibraryManager.loadJniLibrary()
        if (!loaded) {
            Timber.e("Javet load failed: ${nativeLibraryManager.getLibraryStatus()}")
        }
        loaded
    }
        .getOrElse { error ->
            Timber.e(error, "Javet load error")
            false
        }

    private fun reportFailure(error: Throwable) {
        Timber.e(error, "Sub-Store service failed")
        val reason = error.message?.lineSequence()?.firstOrNull()?.take(120) ?: YumeTxt.Util.Error.UnknownError
        toast(YumeTxt.Home.Message.StartFailed.format("Sub-Store · $reason"))
    }

    private fun handleEngineTermination(engine: CaseEngine, startId: Int, failure: Exception?) {
        if (caseEngine !== engine) return
        if (failure != null) reportFailure(failure)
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
        controller.markStopped()
    }
}
