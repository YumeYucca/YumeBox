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

package com.github.yumeyucca.yumebox.runtime.service.core

import android.content.Context
import com.github.yumeyucca.yumebox.core.util.LenientJson
import io.ktor.client.HttpClient
import io.ktor.client.engine.okhttp.OkHttp
import io.ktor.client.request.get
import io.ktor.client.statement.bodyAsChannel
import io.ktor.client.statement.bodyAsText
import io.ktor.http.HttpHeaders
import io.ktor.http.isSuccess
import io.ktor.utils.io.readAvailable
import java.io.File
import java.security.MessageDigest
import java.util.concurrent.ConcurrentHashMap
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import org.tukaani.xz.XZInputStream
import timber.log.Timber

/** Downloadable `libmihomocore.so` catalog and installer. Bundled Alpha remains the fallback. */
class KernelManager {
    companion object {
        const val INDEX_URL = "https://github.com/YumeYucca/Kernel-Builder/releases/download/kernel/kernel-index.json"
        const val BUNDLED_ALPHA_ID = "bundled-alpha"
        private const val CORE_FILE_PREFIX = "libmihomocore-"
        private const val CORE_METADATA_SUFFIX = ".json"
        private const val ACTIVE_FILE = "active-kernel"
        private const val ABI = "arm64-v8a"
        private const val LEGACY_SHELL_ABI = 1
        private val SUPPORTED_SHELL_ABIS = setOf(2, 3)
        private const val MAX_KERNEL_BYTES = 128L * 1024 * 1024
        private const val COPY_BUFFER_BYTES = 64 * 1024
        private const val CAPABILITY_EBPF = "ebpf"
        private val SUPPORTED_KERNEL_RUNTIMES = setOf("mihomo", "concord", "clash-rs", "meow-rs")
        private const val LEGACY_EBPF_ID = "ebpf"
    }

    private val json = LenientJson
    private val installMutex = Mutex()
    private val client: HttpClient by
        lazy(LazyThreadSafetyMode.SYNCHRONIZED) { HttpClient(OkHttp) { expectSuccess = false } }

    /** Verdict of the whole-file ELF scan, keyed by path and invalidated by size/mtime. */
    private val verifiedCores = ConcurrentHashMap<String, CoreVerdict>()

    private data class CoreVerdict(val length: Long, val modifiedAt: Long, val shellAbi: Int, val valid: Boolean)

    @Serializable
    data class Index(
        val schemaVersion: Int,
        val defaultKernel: String,
        val abi: String,
        val shellAbi: Int,
        val kernels: List<Kernel>,
    )

    @Serializable
    data class Kernel(
        val id: String,
        val name: String,
        val version: String,
        val commit: String,
        val abi: String,
        val shellAbi: Int,
        val asset: String,
        val downloadUrl: String,
        val sha256: String,
        val sizeBytes: Long,
        val compression: String,
        val capabilities: Set<String> = emptySet(),
        val runtime: String = "mihomo",
    )

    @Serializable
    private data class InstalledKernel(
        val id: String,
        val name: String,
        val version: String,
        val commit: String,
        val shellAbi: Int = LEGACY_SHELL_ABI,
        val capabilities: Set<String> = emptySet(),
        val runtime: String = "mihomo",
    )

    suspend fun fetchIndex(url: String = INDEX_URL): Index =
        withContext(Dispatchers.IO) {
            require(url.startsWith("https://")) { "Kernel index must use HTTPS" }
            val response = client.get(url)
            val body = response.bodyAsText()
            check(response.status.isSuccess()) { "Kernel index request failed: ${response.status}" }
            val index = json.decodeFromString<Index>(body)
            validateIndex(index)
            index
        }

    suspend fun install(context: Context, kernel: Kernel): File = installMutex.withLock {
        withContext(Dispatchers.IO) {
            validateKernel(kernel)
            val directory =
                libraryDirectory(context).apply {
                    check(isDirectory || mkdirs()) { "Unable to create kernel directory: $this" }
                }
            val archive = File(directory, "$CORE_FILE_PREFIX${kernel.id}.so.xz.download")
            try {
                download(kernel, archive)
                installArchive(context, kernel, archive)
            } finally {
                archive.delete()
            }
        }
    }

    private fun installArchive(context: Context, kernel: Kernel, archive: File): File {
        validateKernel(kernel)
        check(sha256(archive) == kernel.sha256) { "Kernel archive checksum mismatch" }
        val directory = libraryDirectory(context).apply { mkdirs() }
        val expanded = File(directory, "$CORE_FILE_PREFIX${kernel.id}.so.expanded")
        val target = libraryFile(context, kernel.id)
        try {
            XZInputStream(archive.inputStream().buffered()).use { input ->
                expanded.outputStream().buffered().use { output -> input.copyTo(output) }
            }
            check(expanded.length() > 0L) { "Kernel archive is empty" }
            check(isAndroidArm64Core(expanded, kernel.shellAbi)) {
                "Downloaded file is not a compatible Android ARM64 core"
            }
            val metadata = metadataFile(context, kernel.id)
            if (metadata.exists()) check(metadata.delete()) { "Unable to replace kernel metadata" }
            replace(target, expanded)
            verifiedCores.remove(target.absolutePath)
            writeInstalledKernel(context, kernel)
        } finally {
            verifiedCores.remove(expanded.absolutePath)
            expanded.delete()
        }
        return target
    }

    fun libraryFile(context: Context, id: String): File = File(libraryDirectory(context), "$CORE_FILE_PREFIX$id.so")

    fun activeKernelId(context: Context): String =
        runCatching {
            File(libraryDirectory(context), ACTIVE_FILE).takeIf(File::isFile)?.readText()?.trim()
        }
            .getOrNull()
            ?.takeIf { it == BUNDLED_ALPHA_ID || (isKernelId(it) && isInstalled(context, it)) } ?: BUNDLED_ALPHA_ID

    suspend fun uninstall(context: Context, id: String) = installMutex.withLock {
        withContext(Dispatchers.IO) {
            require(isKernelId(id) && id != BUNDLED_ALPHA_ID) { "Not a downloaded kernel" }
            val marker = File(libraryDirectory(context), ACTIVE_FILE)
            // A read error must abort removal, even though startup can fall back to bundled Alpha.
            check(!marker.exists() || marker.readText().trim() != id) { "Cannot uninstall the active kernel" }
            check(isInstalled(context, id)) { "Kernel is not installed" }
            val library = libraryFile(context, id)
            check(library.delete()) { "Unable to remove kernel" }
            verifiedCores.remove(library.absolutePath)
            check(metadataFile(context, id).delete()) { "Unable to remove kernel metadata" }
        }
    }

    suspend fun activate(context: Context, id: String) = installMutex.withLock {
        require(id == BUNDLED_ALPHA_ID || isKernelId(id)) { "Invalid kernel id" }
        if (id != BUNDLED_ALPHA_ID) {
            check(isInstalled(context, id)) { "Kernel is not downloaded or is invalid" }
        }
        val directory = libraryDirectory(context).apply { mkdirs() }
        val marker = File(directory, ACTIVE_FILE)
        val pending = File(directory, "$ACTIVE_FILE.pending")
        pending.writeText(id)
        check(pending.renameTo(marker)) { "Unable to select active kernel" }
    }

    fun isEbpfKernelActive(context: Context): Boolean {
        val id = activeKernelId(context)
        if (id == BUNDLED_ALPHA_ID || !isInstalled(context, id)) return false
        return CAPABILITY_EBPF in readInstalledKernel(context, id)?.capabilities.orEmpty() || id == LEGACY_EBPF_ID
    }

    fun activeKernelRuntime(context: Context): String {
        val id = activeKernelId(context)
        if (id == BUNDLED_ALPHA_ID || !isInstalled(context, id)) return "mihomo"
        return readInstalledKernel(context, id)?.runtime ?: "mihomo"
    }

    fun activeKernelShellAbi(context: Context): Int {
        val id = activeKernelId(context)
        if (id == BUNDLED_ALPHA_ID || !isInstalled(context, id)) return 3
        return readInstalledKernel(context, id)?.shellAbi ?: 3
    }

    fun installedKernelIds(context: Context): List<String> =
        libraryDirectory(context)
            .listFiles()
            .orEmpty()
            .asSequence()
            .map { it.name }
            .filter { it.startsWith(CORE_FILE_PREFIX) && it.endsWith(CORE_METADATA_SUFFIX) }
            .map { it.removePrefix(CORE_FILE_PREFIX).removeSuffix(CORE_METADATA_SUFFIX) }
            .filter { isKernelId(it) && isInstalled(context, it) }
            .distinct()
            .sorted()
            .toList()

    fun installedName(context: Context, id: String): String =
        readInstalledKernel(context, id)?.name?.takeIf { it.isNotBlank() } ?: id

    fun installed(context: Context): File? =
        activeKernelId(context).takeIf { it != BUNDLED_ALPHA_ID }?.let { libraryFile(context, it).takeIf(File::isFile) }

    fun isInstalled(context: Context, id: String): Boolean =
        id == BUNDLED_ALPHA_ID ||
            (isKernelId(id) &&
                readInstalledKernel(context, id)?.let { metadata ->
                    libraryFile(context, id).let { isAndroidArm64Core(it, metadata.shellAbi) }
                } == true)

    /** Returns the source commit tied to the installed file, never the latest remote commit. */
    fun installedCommit(context: Context, id: String): String? {
        if (id == BUNDLED_ALPHA_ID || !isInstalled(context, id)) return null
        return readInstalledKernel(context, id)?.commit
    }

    private suspend fun download(kernel: Kernel, target: File) {
        target.delete()
        val response = client.get(kernel.downloadUrl)
        if (!response.status.isSuccess()) {
            response.bodyAsChannel().cancel(IllegalStateException("Kernel download failed: ${response.status}"))
            error("Kernel download failed: ${response.status}")
        }
        response.headers[HttpHeaders.ContentLength]?.toLongOrNull()?.let { length ->
            check(length == kernel.sizeBytes) { "Kernel archive size does not match the index" }
        }
        target.outputStream().buffered().use { output ->
            val channel = response.bodyAsChannel()
            try {
                val buffer = ByteArray(COPY_BUFFER_BYTES)
                var written = 0L
                while (true) {
                    val read = channel.readAvailable(buffer, 0, buffer.size)
                    if (read < 0) break
                    written += read
                    check(written <= kernel.sizeBytes) { "Kernel archive is larger than the index declares" }
                    output.write(buffer, 0, read)
                }
            } catch (error: Exception) {
                channel.cancel(error)
                throw error
            }
        }
        check(target.length() == kernel.sizeBytes) { "Kernel archive size does not match the index" }
    }

    private fun replace(target: File, replacement: File) {
        val backup = File(target.parentFile, "${target.name}.previous")
        backup.delete()
        val hadPrevious = target.exists()
        if (hadPrevious) check(target.renameTo(backup)) { "Unable to back up active kernel" }
        try {
            check(replacement.renameTo(target)) { "Unable to install downloaded kernel" }
            target.setReadable(true, true)
            backup.delete()
        } catch (error: Throwable) {
            if (hadPrevious) backup.renameTo(target)
            throw error
        }
    }

    private fun validateIndex(index: Index) {
        check(index.schemaVersion in 3..4) { "Unsupported kernel index version" }
        check(index.abi == ABI && index.shellAbi in SUPPORTED_SHELL_ABIS) { "Incompatible kernel index" }
        check(index.kernels.isNotEmpty()) { "Kernel index contains no kernels" }
        check(index.kernels.any { it.id == index.defaultKernel }) { "Invalid default kernel" }
        index.kernels.forEach(::validateKernel)
    }

    private fun validateKernel(kernel: Kernel) {
        check(isKernelId(kernel.id)) { "Invalid kernel channel" }
        check(kernel.abi == ABI && kernel.shellAbi in SUPPORTED_SHELL_ABIS) { "Incompatible kernel" }
        check(kernel.asset == "kernel-${kernel.id}.so.xz") { "Invalid kernel asset" }
        check(kernel.compression == "xz") { "Unsupported kernel compression" }
        check(kernel.sizeBytes > 0 && kernel.sizeBytes <= MAX_KERNEL_BYTES) { "Invalid kernel size" }
        check(kernel.downloadUrl.startsWith("https://")) { "Kernel download must use HTTPS" }
        check(kernel.sha256.matches(Regex("[0-9a-f]{64}"))) { "Invalid kernel checksum" }
        check(kernel.commit.matches(Regex("[0-9a-f]{40}"))) { "Invalid kernel commit" }
        check(kernel.capabilities.all(::isCapability)) { "Invalid kernel capability" }
        check(kernel.runtime in SUPPORTED_KERNEL_RUNTIMES) { "Unsupported kernel runtime" }
    }

    private fun isKernelId(id: String): Boolean = id.matches(Regex("[a-z0-9][a-z0-9-]*")) && id.length <= 48

    private fun isCapability(value: String): Boolean = value.matches(Regex("[a-z0-9][a-z0-9-]*")) && value.length <= 48

    private fun metadataFile(context: Context, id: String): File =
        File(libraryDirectory(context), "$CORE_FILE_PREFIX$id$CORE_METADATA_SUFFIX")

    private fun readInstalledKernel(context: Context, id: String): InstalledKernel? = runCatching {
        json.decodeFromString<InstalledKernel>(metadataFile(context, id).readText())
    }
        .getOrNull()
        ?.takeIf { metadata ->
            metadata.id == id &&
                metadata.shellAbi in SUPPORTED_SHELL_ABIS &&
                metadata.commit.matches(Regex("[0-9a-f]{6,40}"))
        }

    private fun writeInstalledKernel(context: Context, kernel: Kernel) =
        writeInstalledKernel(
            context,
            InstalledKernel(
                id = kernel.id,
                name = kernel.name,
                version = kernel.version,
                commit = kernel.commit,
                shellAbi = kernel.shellAbi,
                capabilities = kernel.capabilities,
                runtime = kernel.runtime,
            ),
        )

    private fun writeInstalledKernel(context: Context, metadata: InstalledKernel) {
        val target = metadataFile(context, metadata.id)
        val pending = File(target.parentFile, "${target.name}.pending")
        pending.writeText(json.encodeToString(metadata))
        if (target.exists()) check(target.delete()) { "Unable to replace kernel metadata" }
        check(pending.renameTo(target)) { "Unable to install kernel metadata" }
    }

    /**
     * [isInstalled] is called from composition and from non-suspend settings code, while this check reads the whole
     * `.so` looking for the entry point. Memoising it per file identity keeps a recomposition from rescanning every
     * installed kernel.
     */
    private fun isAndroidArm64Core(file: File, shellAbi: Int): Boolean {
        val path = file.absolutePath
        val length = file.length()
        val modifiedAt = file.lastModified()
        verifiedCores[path]
            ?.takeIf { it.length == length && it.modifiedAt == modifiedAt && it.shellAbi == shellAbi }
            ?.let {
                return it.valid
            }
        val valid = scanAndroidArm64Core(file, shellAbi)
        verifiedCores[path] = CoreVerdict(length, modifiedAt, shellAbi, valid)
        return valid
    }

    private fun scanAndroidArm64Core(file: File, shellAbi: Int): Boolean = runCatching {
        if (!file.isFile || file.length() < 64) return false
        val header = ByteArray(64)
        file.inputStream().use { check(it.read(header) == header.size) }
        check(header.copyOfRange(0, 4).contentEquals(byteArrayOf(0x7f, 0x45, 0x4c, 0x46)))
        check(header[4] == 2.toByte() && header[5] == 1.toByte())
        check(header[16] == 3.toByte() && header[17] == 0.toByte())
        check((header[18].toInt() and 0xff) == 183 && header[19] == 0.toByte())
        val needles =
            if (shellAbi >= 3) {
                listOf("kernel_run".toByteArray(), "kernel_descriptor".toByteArray())
            } else {
                listOf("MihomoMain".toByteArray())
            }
        containsAllMarkers(file, needles)
    }
        .onFailure { Timber.tag("KernelManager").w(it, "Kernel verification failed") }
        .getOrDefault(false)

    private fun containsAllMarkers(file: File, needles: List<ByteArray>): Boolean {
        val matched = IntArray(needles.size)
        val found = BooleanArray(needles.size)
        var remaining = needles.size
        file.inputStream().buffered().use { input ->
            while (remaining > 0) {
                val raw = input.read()
                if (raw < 0) break
                val byte = raw.toByte()
                for (i in needles.indices) {
                    if (found[i]) continue
                    val needle = needles[i]
                    val next = if (byte == needle[matched[i]]) matched[i] + 1 else if (byte == needle[0]) 1 else 0
                    if (next == needle.size) {
                        found[i] = true
                        remaining--
                    } else {
                        matched[i] = next
                    }
                }
            }
        }
        return remaining == 0
    }

    private fun libraryDirectory(context: Context): File = context.filesDir.resolve("lib")

    private fun sha256(file: File): String =
        MessageDigest.getInstance("SHA-256").let { digest ->
            file.inputStream().buffered().use { input ->
                val buffer = ByteArray(DEFAULT_BUFFER_SIZE)
                while (true) {
                    val count = input.read(buffer)
                    if (count < 0) break
                    digest.update(buffer, 0, count)
                }
            }
            digest.digest().joinToString("") { "%02x".format(it) }
        }
}
