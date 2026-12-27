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

package com.github.yumeyucca.yumebox.data.update

import java.io.IOException
import java.io.OutputStream
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import timber.log.Timber

class AppUpdateRepository {
    class PackageUnavailable : IOException("Update package no longer available")

    private val json = Json { ignoreUnknownKeys = true }

    suspend fun fetchLatest(baseUrl: String, channel: String): AppUpdateManifest? =
        withContext(Dispatchers.IO) {
            try {
                if (channel != "stable" && channel != "nightly") return@withContext null
                val url = "$baseUrl/api/downloads?channel=$channel&asset=latest.json&output=redirect"
                val manifest = json.decodeFromString<AppUpdateManifest>(readJson(url))
                val tag = when {
                    channel == "nightly" -> NIGHTLY_TAG
                    STABLE_VERSION.matches(manifest.versionName) -> "v${manifest.versionName}"
                    else -> return@withContext null
                }
                val apk = manifest.packages.singleOrNull { it.abi == "arm64-v8a" } ?: return@withContext null
                manifest.takeIf {
                    it.schemaVersion == 1 && it.channel == channel && it.versionName.isNotBlank() &&
                        it.releaseUrl == "$RELEASES/tag/$tag" && APK_FILE_NAME.matches(apk.fileName) &&
                        apk.downloadUrl == "$RELEASES/download/$tag/${apk.fileName}" &&
                        apk.size > 0 && SHA256.matches(apk.sha256)
                }
            } catch (error: CancellationException) {
                throw error
            } catch (error: Exception) {
                Timber.w(error, "Failed to fetch the app update manifest")
                null
            }
        }

    private fun readJson(url: String): String {
        val connection = URL(url).openConnection() as HttpURLConnection
        try {
            connection.connectTimeout = 5_000
            connection.readTimeout = 10_000
            connection.instanceFollowRedirects = true
            connection.useCaches = false
            connection.setRequestProperty("User-Agent", "YumeBox")
            connection.setRequestProperty("Accept", "application/json")
            check(connection.responseCode == 200 && connection.contentLengthLong <= MAX_MANIFEST_CHARS)
            return connection.inputStream.bufferedReader(Charsets.UTF_8).use { reader ->
                val output = StringBuilder()
                val buffer = CharArray(8192)
                while (true) {
                    val read = reader.read(buffer)
                    if (read < 0) break
                    check(output.length + read <= MAX_MANIFEST_CHARS)
                    output.append(buffer, 0, read)
                }
                output.toString()
            }
        } finally {
            connection.disconnect()
        }
    }

    /** Check the bytes before the installer makes the pending MediaStore entry visible. */
    suspend fun download(
        downloadUrl: String,
        destination: OutputStream,
        expectedSize: Long,
        expectedSha256: String,
        onProgress: (bytesRead: Long, totalBytes: Long) -> Unit,
    ) {
        withContext(Dispatchers.IO) {
            val connection = URL(downloadUrl).openConnection() as HttpURLConnection
            try {
                connection.connectTimeout = 15_000
                connection.readTimeout = 30_000
                connection.instanceFollowRedirects = true
                connection.useCaches = false
                connection.setRequestProperty("User-Agent", "YumeBox")
                val status = connection.responseCode
                if (status == HttpURLConnection.HTTP_NOT_FOUND || status == HttpURLConnection.HTTP_GONE) {
                    throw PackageUnavailable()
                }
                check(status == HttpURLConnection.HTTP_OK)
                check(connection.contentLengthLong < 0 || connection.contentLengthLong == expectedSize)
                val digest = MessageDigest.getInstance("SHA-256")
                connection.inputStream.use { input ->
                    val buffer = ByteArray(BUFFER_SIZE)
                    var bytesRead = 0L
                    while (true) {
                        val read = input.read(buffer)
                        if (read < 0) break
                        bytesRead += read
                        check(bytesRead <= expectedSize)
                        digest.update(buffer, 0, read)
                        destination.write(buffer, 0, read)
                        onProgress(bytesRead, expectedSize)
                    }
                    check(bytesRead == expectedSize && digest.digest().toHexString() == expectedSha256)
                    destination.flush()
                }
            } finally {
                connection.disconnect()
            }
        }
    }

    private companion object {
        const val RELEASES = "https://github.com/YumeYucca/YumeBox/releases"
        const val NIGHTLY_TAG = "pre-release"
        val STABLE_VERSION = Regex("[0-9]+\\.[0-9]+\\.[0-9]+")
        val APK_FILE_NAME = Regex("[A-Za-z0-9][A-Za-z0-9._-]*\\.apk")
        val SHA256 = Regex("[0-9a-f]{64}")
        const val BUFFER_SIZE = 64 * 1024
        const val MAX_MANIFEST_CHARS = 1 * 1024 * 1024
    }
}
