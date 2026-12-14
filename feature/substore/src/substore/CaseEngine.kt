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

import com.caoccao.javet.enums.V8AwaitMode
import com.caoccao.javet.interception.logging.JavetStandardConsoleInterceptor
import com.caoccao.javet.interop.NodeRuntime
import com.caoccao.javet.interop.V8Host
import com.caoccao.javet.interop.options.NodeRuntimeOptions
import java.io.Closeable
import java.io.File
import timber.log.Timber

class CaseEngine(
    backendPort: Int,
    frontendPort: Int,
    allowLan: Boolean,
    private val onTerminated: (CaseEngine) -> Unit = {},
) : Closeable {
    val host = if (allowLan) "0.0.0.0" else "127.0.0.1"

    private var nodeRuntime: NodeRuntime? = null
    private lateinit var thread: Thread

    @Volatile private var shouldAwait = true

    @Volatile private var isRunning = false

    private val argv2EnvScript =
        """
        process.argv.slice(2).forEach(arg => {
          if (arg.startsWith('--SUB_STORE')) {
            const [key, value] = arg.slice(2).split('=');
            if (key && value !== undefined) {
              process.env[key] = value;
            }
          }
        });
        """
            .trimIndent()

    init {
        @Suppress("TooGenericExceptionCaught")
        try {
            SubStorePaths.ensureStructure()
            val nodeRuntimeOptions = NodeRuntimeOptions()
            nodeRuntimeOptions.setConsoleArguments(
                arrayOf(
                    "--allow-fs-read",
                    "--allow-fs-write",
                    "--SUB_STORE_FRONTEND_HOST=$host",
                    "--SUB_STORE_FRONTEND_PORT=$frontendPort",
                    "--SUB_STORE_FRONTEND_PATH=${SubStorePaths.frontendDir.absolutePath}",
                    "--SUB_STORE_BACKEND_API_HOST=$host",
                    "--SUB_STORE_BACKEND_API_PORT=$backendPort",
                    "--SUB_STORE_BACKEND_CUSTOM_NAME=YumeBox",
                    "--SUB_STORE_DATA_BASE_PATH=${SubStorePaths.dataDir.absolutePath}",
                    "--SUB_STORE_WORKING_DIR=${SubStorePaths.workingDir.absolutePath}",
                )
            )

            val runtime = V8Host.getNodeInstance().createV8Runtime<NodeRuntime>(nodeRuntimeOptions)
            nodeRuntime = runtime

            val javetStandardConsoleInterceptor = JavetStandardConsoleInterceptor(runtime)
            javetStandardConsoleInterceptor.register(runtime.globalObject)

            runtime.allowEval(true)
            runtime.getExecutor(argv2EnvScript).executeVoid()
        } catch (error: Exception) { // fault barrier: Javet engine init throws unspecified exceptions
            Timber.e(error, "CaseEngine init failed")
        }
    }

    @Suppress("TooGenericExceptionCaught")
    fun startServer() {
        val runtime =
            nodeRuntime
                ?: run {
                    Timber.w("Skip starting CaseEngine: runtime is not initialized")
                    return
                }
        if (isRunning) return
        isRunning = true
        shouldAwait = true

        val codeFile: File = SubStorePaths.backendBundle

        thread =
            Thread {
                try {
                    runtime.getExecutor("process.chdir(process.env.SUB_STORE_WORKING_DIR)").executeVoid()

                    runtime.getExecutor(codeFile).executeVoid()
                    while (shouldAwait) {
                        // Blocks for as long as the bundle keeps a recurrent handle (the HTTP
                        // server). If the bundle drains its loop instead (server failed to bind,
                        // nothing registered), await() returns at once: sleep between non-blocking
                        // polls so shutdown remains immediate while avoiding 1000Hz busy-waiting.
                        runtime.await(V8AwaitMode.RunNoWait)
                        if (shouldAwait) Thread.sleep(10)
                    }
                } catch (_: InterruptedException) {} catch (error: Exception) { // fault barrier: embedded JS engine
                    Timber.e(error, "CaseEngine run failed")
                } finally {
                    cleanup()
                    runCatching { onTerminated(this@CaseEngine) }
                        .onFailure { Timber.e(it, "CaseEngine termination callback failed") }
                }
            }
                .apply {
                    name = "CaseEngine-Worker"
                    start()
                }
    }

    fun isInitialized(): Boolean = nodeRuntime != null

    override fun close() {
        stopServer()
    }

    @Suppress("TooGenericExceptionCaught")
    fun stopServer() {
        if (!::thread.isInitialized) {
            // The service can discard an engine that was constructed but never started (generation abort or a
            // failed initialization check). Its V8 runtime still owns native resources.
            cleanup()
            return
        }
        if (!isRunning) return

        try {
            shouldAwait = false
            nodeRuntime?.terminateExecution()
            if (thread.isAlive) {
                thread.interrupt()
                thread.join(5000)
            }
        } catch (error: Exception) { // fault barrier: best-effort Javet engine shutdown
            Timber.e(error, "CaseEngine stop failed")
        }
    }

    private fun cleanup() {
        isRunning = false
        runCatching {
            nodeRuntime?.let {
                if (!it.isClosed) {
                    it.isStopping = true
                    it.close()
                }
            }
            nodeRuntime = null
        }
            .onFailure { error -> Timber.e(error, "CaseEngine cleanup failed") }
    }
}
