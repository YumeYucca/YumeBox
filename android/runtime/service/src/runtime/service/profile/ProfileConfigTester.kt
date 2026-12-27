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

package com.github.yumeyucca.yumebox.runtime.service.profile

import android.annotation.SuppressLint
import android.content.Context
import com.github.yumeyucca.yumebox.core.runtime.runtimeHomeDir
import com.github.yumeyucca.yumebox.runtime.service.core.CoreArtifacts
import java.io.File
import java.util.concurrent.CountDownLatch
import java.util.concurrent.FutureTask
import java.util.concurrent.TimeUnit
import timber.log.Timber

/**
 * Validates a profile's main `config.yaml` with the packaged mihomo shell (`libmihomo.so --test`), without applying
 * overrides or runtime patches. Used on first import so a broken main config is rejected before commit.
 *
 * The runtime form sends the compiled configuration over stdin before changing the running core.
 */
class ProfileConfigTester(private val artifacts: CoreArtifacts) {
    private val TAG = "ProfileConfigTester"
    private val TIMEOUT_MS = 20_000L
    private val MAX_ERROR_CHARS = 400
    private val MAX_OUTPUT_CHARS = 64 * 1024
    private val OUTPUT_BUFFER_CHARS = 4096
    private val CORE_FATAL_PREFIX = "mihomo:"
    private val CORE_FATAL_RUNTIME_PREFIX = Regex("^kernel:\\s*[a-z0-9-]+:")
    private val TEST_FAILED_MARKER = "test failed:"

    fun validateMainConfigOrThrow(context: Context, configFile: File) {
        validateMainConfig(context, configFile).getOrThrow()
    }

    fun validateMainConfig(
        context: Context,
        configFile: File,
    ): Result<Unit> {
        if (!configFile.isFile || configFile.length() <= 0L) {
            return reject(IllegalArgumentException("config.yaml is missing or empty"))
        }
        if (configFile.isAgeEncryptedSource()) {
            Timber.tag(TAG).i("Skip mihomo test for age-encrypted profile config")
            return Result.success(Unit)
        }
        return validate(context, configFile.absolutePath)
    }

    fun validateRuntimeConfigOrThrow(
        context: Context,
        configBytes: ByteArray,
        sensitive: Boolean,
        root: Boolean = false,
    ) {
        if (artifacts.activeKernelRuntime(context) != "mihomo") return
        check(configBytes.isNotEmpty()) { "compiled configuration is empty" }
        validate(context, "-", configBytes, sensitive, root).getOrThrow()
    }

    private fun validate(
        context: Context,
        configPath: String,
        configBytes: ByteArray? = null,
        sensitive: Boolean = false,
        root: Boolean = false,
    ): Result<Unit> {
        val binary =
            (if (root) artifacts.shell(context) else resolveCoreBinary(context))
                ?: return reject(IllegalStateException("mihomo core binary unavailable for config test"))
        val homeDir = context.runtimeHomeDir.apply { mkdirs() }
        return try {
            val args =
                listOf(
                    binary.absolutePath,
                    CoreArtifacts.LIBRARY_OPTION,
                    artifacts.library(context).absolutePath,
                    "--test",
                    "--home",
                    homeDir.absolutePath,
                    "--config",
                    configPath,
                )
            val command =
                if (root) {
                    listOf("su", "-c", "exec " + args.joinToString(" ") { "'" + it.replace("'", "'\\''") + "'" })
                } else args
            val process =
                ProcessBuilder(command)
                    .directory(homeDir)
                    .redirectErrorStream(true)
                    .also { builder ->
                        val nativeLibDir = context.applicationInfo.nativeLibraryDir
                        val env = builder.environment()
                        val existing = env["LD_LIBRARY_PATH"].orEmpty()
                        env["LD_LIBRARY_PATH"] = if (existing.isBlank()) nativeLibDir else "$nativeLibDir:$existing"
                    }
                    .start()
            val input = configBytes?.let { bytes ->
                FutureTask<Unit> { process.outputStream.use { it.write(bytes) } }.also { writer ->
                    Thread(writer, "mihomo-config-test-input").apply {
                        isDaemon = true
                        start()
                    }
                }
            }
            val output = StringBuilder()
            val drained = CountDownLatch(1)
            Thread(
                    {
                        runCatching {
                            process.inputStream.bufferedReader().use { input ->
                                val buffer = CharArray(OUTPUT_BUFFER_CHARS)
                                while (true) {
                                    val count = input.read(buffer)
                                    if (count < 0) break
                                    if (!sensitive && output.length < MAX_OUTPUT_CHARS) {
                                        output.append(buffer, 0, count.coerceAtMost(MAX_OUTPUT_CHARS - output.length))
                                    }
                                }
                            }
                            drained.countDown()
                        }
                            .onFailure { drained.countDown() }
                    },
                    "mihomo-config-test",
                )
                .apply {
                    isDaemon = true
                    start()
                }
            val finished = process.waitFor(TIMEOUT_MS, TimeUnit.MILLISECONDS)
            if (!finished) {
                process.destroyForcibly()
                drained.await(1, TimeUnit.SECONDS)
                return reject(IllegalStateException("mihomo config test timed out after ${TIMEOUT_MS}ms"))
            }
            drained.await(1, TimeUnit.SECONDS)
            if (process.exitValue() == 0) {
                input?.get(1, TimeUnit.SECONDS)
                Result.success(Unit)
            } else {
                val reason = if (sensitive) "compiled configuration test failed" else readableError(output.toString())
                reject(IllegalArgumentException(reason))
            }
        } catch (error: Exception) {
            if (sensitive) return reject(IllegalStateException("compiled configuration test failed to run"))
            Timber.tag(TAG).e(error, "mihomo config test failed to run")
            reject(
                IllegalStateException(
                    error.message?.takeIf { it.isNotBlank() } ?: "mihomo config test failed to run",
                    error,
                )
            )
        }
    }

    private fun reject(error: Throwable): Result<Unit> = Result.failure(error)

    private fun resolveCoreBinary(context: Context): File? {
        val bundled = artifacts.shell(context)
        if (bundled.isFile && bundled.canExecute()) {
            return bundled
        }
        return runCatching { extractBin(context) }.getOrNull()
    }

    @SuppressLint("SetWorldReadable")
    private fun extractBin(context: Context): File {
        val src = artifacts.shell(context)
        val dst = File(context.filesDir, "bin/mihomo")
        dst.parentFile?.mkdirs()
        if (!dst.exists() || dst.length() != src.length()) {
            src.copyTo(dst, overwrite = true)
        }
        dst.setReadable(true, false)
        dst.setExecutable(true, false)
        return dst
    }

    /**
     * The condensed, user-facing reason. The native entry point reports a failed parse as `mihomo: configuration file
     * <path> test failed: <cause>` (v3 shells use `kernel: <runtime>: ...`); only `<cause>` is actionable, the rest is an
     * app-private path.
     */
    private fun readableError(output: String): String {
        val lines = output.lineSequence().map { it.trim() }.filter { it.isNotEmpty() }.toList()
        val fatal =
            lines
                .lastOrNull { it.startsWith(CORE_FATAL_PREFIX) || CORE_FATAL_RUNTIME_PREFIX.containsMatchIn(it) }
                ?.let { line ->
                    when {
                        line.startsWith(CORE_FATAL_PREFIX) -> line.removePrefix(CORE_FATAL_PREFIX)
                        else -> CORE_FATAL_RUNTIME_PREFIX.replaceFirst(line, "")
                    }
                }
                ?.trim()
        val cause = fatal?.let { line ->
            val marker = line.indexOf(TEST_FAILED_MARKER, ignoreCase = true)
            if (marker < 0) line else line.substring(marker + TEST_FAILED_MARKER.length).trim()
        }
        val message =
            cause?.takeIf(String::isNotBlank)
                ?: lines.lastOrNull { it.contains("error", ignoreCase = true) }
                ?: lines.lastOrNull()
                ?: "configuration test failed"
        return message.take(MAX_ERROR_CHARS)
    }
}
