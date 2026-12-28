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
    private val paths: SubStorePaths,
    backendPort: Int,
    frontendPort: Int,
    allowLan: Boolean,
    private val onTerminated: (CaseEngine, Exception?) -> Unit,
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
            paths.ensureStructure()
            val nodeRuntimeOptions = NodeRuntimeOptions()
            nodeRuntimeOptions.setConsoleArguments(
                arrayOf(
                    "--allow-fs-read",
                    "--allow-fs-write",
                    "--SUB_STORE_FRONTEND_HOST=$host",
                    "--SUB_STORE_FRONTEND_PORT=$frontendPort",
                    "--SUB_STORE_FRONTEND_PATH=${paths.frontendDir.absolutePath}",
                    "--SUB_STORE_BACKEND_API_HOST=$host",
                    "--SUB_STORE_BACKEND_API_PORT=$backendPort",
                    "--SUB_STORE_BACKEND_CUSTOM_NAME=YumeBox",
                    "--SUB_STORE_DATA_BASE_PATH=${paths.dataDir.absolutePath}",
                    "--SUB_STORE_WORKING_DIR=${paths.workingDir.absolutePath}",
                )
            )

            val runtime = V8Host.getNodeInstance().createV8Runtime<NodeRuntime>(nodeRuntimeOptions)
            nodeRuntime = runtime

            val javetStandardConsoleInterceptor = JavetStandardConsoleInterceptor(runtime)
            javetStandardConsoleInterceptor.register(runtime.globalObject)

            runtime.allowEval(true)
            runtime.getExecutor(argv2EnvScript).executeVoid()
        } catch (error: Exception) {
            cleanup()
            throw error
        }
    }

    @Suppress("TooGenericExceptionCaught")
    fun startServer() {
        val runtime = checkNotNull(nodeRuntime) { "CaseEngine is closed" }
        if (isRunning) return
        isRunning = true
        shouldAwait = true

        val codeFile: File = paths.backendBundle

        thread =
            Thread {
                var failure: Exception? = null
                try {
                    runtime.getExecutor("process.chdir(process.env.SUB_STORE_WORKING_DIR)").executeVoid()

                    runtime.getExecutor(readBackendScript(codeFile)).setResourceName(codeFile.absolutePath).executeVoid()
                    while (shouldAwait) {
                        runtime.await(V8AwaitMode.RunNoWait)
                        if (shouldAwait) Thread.sleep(10)
                    }
                } catch (error: Exception) {
                    if (shouldAwait) failure = error
                } finally {
                    cleanup()
                    runCatching { onTerminated(this@CaseEngine, failure) }
                        .onFailure { Timber.e(it, "CaseEngine termination callback failed") }
                }
            }
                .apply {
                    name = "CaseEngine-Worker"
                    start()
                }
    }

    private fun readBackendScript(file: File): String =
        // Android's non-i18n Javet cannot parse the Unicode property in Sub-Store's Gecko check.
        // Cc is exactly U+0000–001F and U+007F–009F. Leave other regexes and the on-disk bundle alone.
        file.readText().replace(
            """/["\p{Cc}\u2028\u2029]/u""",
            """/["\x00-\x1f\x7f-\x9f\u2028\u2029]/u""",
        )

    override fun close() {
        stopServer()
    }

    @Suppress("TooGenericExceptionCaught")
    fun stopServer() {
        if (!::thread.isInitialized) {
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
        } catch (error: Exception) {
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
