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
 * Copyright (c) YumeYucca 2025 - Present
 */

package com.github.yumeyucca.yumebox.substore.engine

import android.annotation.SuppressLint
import android.content.Context
import com.github.yumeyucca.yumebox.feature.substore.BuildInfo
import java.io.File
import java.security.MessageDigest
import java.util.concurrent.atomic.AtomicBoolean
import org.tukaani.xz.XZInputStream
import timber.log.Timber

@SuppressLint("StaticFieldLeak")
object NativeLibraryManager {
    const val JAVET_LIBRARY_FILE_NAME = "libjavet.so"
    const val JAVET_ARCHIVE_FILE_NAME = "libjavet.so.xz"

    /**
     * Javet version the Java layer in this APK was compiled against. A native of another version must never reach
     * `System.load`: the mismatch aborts the process instead of throwing.
     */
    val JAVET_VERSION: String = BuildInfo.JAVET_VERSION

    /**
     * Release asset of the Javet native, pinned to the version this APK was compiled against. Never resolve through
     * `releases/latest`: older builds must keep their own native.
     */
    val JAVET_ARCHIVE_URLS: List<String> =
        listOf("https://github.com/YumeYucca/libjavet/releases/download/javet-$JAVET_VERSION/$JAVET_ARCHIVE_FILE_NAME")

    /**
     * Known-good digests per Javet version, append-only. Only the entry of [JAVET_VERSION] is ever accepted; older
     * entries exist so a stale native can be reported by version instead of as an anonymous mismatch.
     */
    private val LIBRARY_SHA256_BY_VERSION =
        mapOf(
            "5.0.9" to "126d1569d60c2f20605188001f236d91ba4c9cf7d35a8f02b57d69e47fe4b39d",
            "6.0.2" to "3cfccfd554223a7755471637ee0acb96b00292e36ae6bdfe14fe9c60118b7e3a",
        )

    private val ARCHIVE_SHA256_BY_VERSION =
        mapOf(
            "5.0.9" to "31d7606fe3dd9135930a6a9519d90394abd219e535796cee3d5c8747812c6d35",
            "6.0.2" to "35e9ed78e395d98de002f711cfa382c929cadb699c179a763f1001bc3da06776",
        )

    init {
        // A version without digests cannot be verified at all: every install and load would fail
        // with a confusing "hash mismatch", so say why once.
        if (JAVET_VERSION !in LIBRARY_SHA256_BY_VERSION || JAVET_VERSION !in ARCHIVE_SHA256_BY_VERSION) {
            Timber.e(
                "No known digest for Javet $JAVET_VERSION: add the SHA-256 of its libjavet.so and " +
                    "libjavet.so.xz to NativeLibraryManager"
            )
        }
    }

    private const val LIBRARY_DIR_NAME = "lib"

    private var context: Context? = null

    private data class CachedLibraryIdentity(
        val path: String,
        val length: Long,
        val lastModified: Long,
        val version: String?,
    )

    @Volatile private var cachedIdentity: CachedLibraryIdentity? = null
    private val jniLoaded = AtomicBoolean(false)

    fun initialize(context: Context) {
        if (this.context != null) return
        this.context = context.applicationContext
        libraryDir?.mkdirs()
    }

    fun getLibraryFile(): File? {
        if (context == null) return null
        return File(requireNotNull(libraryDir), JAVET_LIBRARY_FILE_NAME)
    }

    fun getDownloadTempFile(): File? =
        getLibraryFile()?.let { library -> File(library.parentFile, "$JAVET_ARCHIVE_FILE_NAME.download") }

    fun installDownloadedArchive(downloadedArchive: File): Boolean {
        val targetFile = getLibraryFile() ?: return false
        if (!isArchiveFileValid(downloadedArchive)) {
            Timber.e("Native library archive hash mismatch (expected Javet $JAVET_VERSION)")
            return false
        }

        val expandedFile = File(targetFile.parentFile, "${targetFile.name}.expanded")
        val installed = runCatching {
            if (expandedFile.exists() && !expandedFile.delete()) {
                error("Unable to clear expanded native library: ${expandedFile.absolutePath}")
            }
            XZInputStream(downloadedArchive.inputStream().buffered()).use { input ->
                expandedFile.outputStream().buffered().use { output -> input.copyTo(output) }
            }
            check(isLibraryFileValid(expandedFile)) {
                "Expanded native library hash mismatch (expected Javet $JAVET_VERSION)"
            }
            replaceLibrary(targetFile, expandedFile)
        }
            .getOrElse { error ->
                Timber.e(error, "Native library installation failed")
                false
            }
        downloadedArchive.delete()
        if (!installed) expandedFile.delete()
        return installed
    }

    private fun replaceLibrary(targetFile: File, replacementFile: File): Boolean = runCatching {
        targetFile.parentFile?.mkdirs()
        val backupFile = File(targetFile.parentFile, "${targetFile.name}.previous")
        if (backupFile.exists() && !backupFile.delete()) {
            error("Unable to clear native library backup: ${backupFile.absolutePath}")
        }
        val hasPreviousLibrary = targetFile.exists()
        if (hasPreviousLibrary && !targetFile.renameTo(backupFile)) {
            error("Unable to back up native library: ${targetFile.absolutePath}")
        }
        if (!replacementFile.renameTo(targetFile)) {
            if (hasPreviousLibrary) backupFile.renameTo(targetFile)
            error("Unable to install native library: ${targetFile.absolutePath}")
        }
        backupFile.delete()
        targetFile.setReadable(true, false)
        // Android 14+ refuses System.load() for writable native code; targetSdk 37 enforces it.
        targetFile.setReadOnly()
        cachedIdentity = null
        true
    }
        .getOrElse { error ->
            Timber.e(error, "Native library replacement failed: ${targetFile.name}")
            false
        }

    /**
     * Whether the native on disk is exactly the build this APK can load. Another Javet version is reported as
     * unavailable on purpose, so the UI offers a download instead.
     */
    fun isLibraryAvailable(): Boolean = identifyInstalledVersion() == JAVET_VERSION

    @SuppressLint("UnsafeDynamicallyLoadedCode")
    fun loadJniLibrary(): Boolean {
        if (jniLoaded.get()) return true
        // A mismatched native is not an exception, it is a process abort.
        if (!isLibraryAvailable()) {
            Timber.e("Refusing to load Javet $JAVET_VERSION: ${getLibraryStatus()}")
            return false
        }

        val libraryFile = getLibraryFile() ?: return false
        val path = libraryFile.absolutePath
        // Also covers libraries installed by builds that did not mark the file read-only.
        libraryFile.setReadable(true, false)
        libraryFile.setReadOnly()

        return synchronized(jniLoaded) {
            if (jniLoaded.get()) return@synchronized true
            runCatching {
                System.load(path)
                jniLoaded.set(true)
                true
            }
                .getOrElse { error ->
                    Timber.e(error, "JNI load failed: Javet $JAVET_VERSION")
                    false
                }
        }
    }

    fun getLibraryStatus(): String {
        val libraryFile = getLibraryFile() ?: return "Library manager not initialized"
        return when {
            !libraryFile.exists() -> "Library file not found: ${libraryFile.absolutePath}"
            !libraryFile.canRead() -> "Library file is not readable: ${libraryFile.absolutePath}"
            else ->
                when (val installedVersion = identifyInstalledVersion()) {
                    null -> "Unknown native library build: ${libraryFile.absolutePath}"
                    JAVET_VERSION -> "Library ready: Javet $installedVersion at ${libraryFile.absolutePath}"
                    else ->
                        "Library version mismatch: installed $installedVersion, " +
                            "required $JAVET_VERSION (${libraryFile.absolutePath})"
                }
        }
    }

    private val libraryDir: File?
        get() = context?.filesDir?.resolve(LIBRARY_DIR_NAME)

    /** Resolves the Javet version of the file on disk from its digest; null when no build matches. */
    private fun identifyInstalledVersion(): String? {
        val file = getLibraryFile() ?: return null
        if (!file.isFile || !file.canRead()) {
            cachedIdentity = null
            return null
        }
        val path = file.absolutePath
        val length = file.length()
        val lastModified = file.lastModified()
        cachedIdentity
            ?.takeIf { it.path == path && it.length == length && it.lastModified == lastModified }
            ?.let {
                return it.version
            }
        val digest = sha256(file) ?: return null
        val version = LIBRARY_SHA256_BY_VERSION.entries.firstOrNull { it.value == digest }?.key
        cachedIdentity = CachedLibraryIdentity(path, length, lastModified, version)
        return version
    }

    private fun isLibraryFileValid(file: File): Boolean =
        file.isFile && file.canRead() && sha256(file) == LIBRARY_SHA256_BY_VERSION[JAVET_VERSION]

    private fun isArchiveFileValid(file: File): Boolean =
        file.isFile && file.canRead() && sha256(file) == ARCHIVE_SHA256_BY_VERSION[JAVET_VERSION]

    private fun sha256(file: File): String? = runCatching {
        val digest = MessageDigest.getInstance("SHA-256")
        file.inputStream().buffered().use { input ->
            val buffer = ByteArray(DEFAULT_BUFFER_SIZE)
            while (true) {
                val read = input.read(buffer)
                if (read == -1) break
                digest.update(buffer, 0, read)
            }
        }
        digest.digest().joinToString("") { byte -> "%02x".format(byte.toInt() and 0xff) }
    }
        .getOrNull()
}
