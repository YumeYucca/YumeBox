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
                val releases = "$baseUrl/releases"
                val path =
                    when (channel) {
                        "stable" -> "latest/download"
                        "nightly" -> "download/$NIGHTLY_TAG"
                        else -> return@withContext null
                    }
                val manifest = json.decodeFromString<AppUpdateManifest>(readJson("$releases/$path/latest.json"))
                val tag = if (channel == "nightly") NIGHTLY_TAG else "v${manifest.versionName}"
                val apk = manifest.packages.singleOrNull { it.abi == "arm64-v8a" } ?: return@withContext null
                val file = "YumeBox-android-v${manifest.versionName}.apk"
                manifest.takeIf {
                    it.schemaVersion == 1 && it.channel == channel && it.releaseUrl == "$releases/tag/$tag" &&
                        apk.fileName == file && apk.downloadUrl == "$releases/download/$tag/$file" &&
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
        const val NIGHTLY_TAG = "pre-release"
        val SHA256 = Regex("[0-9a-f]{64}")
        const val BUFFER_SIZE = 64 * 1024
        const val MAX_MANIFEST_CHARS = 1 * 1024 * 1024
    }
}
