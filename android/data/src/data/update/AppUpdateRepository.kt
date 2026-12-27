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

import java.io.OutputStream
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import timber.log.Timber

@Serializable
private data class Release(
    @SerialName("tag_name") val tag: String,
    val draft: Boolean,
    val prerelease: Boolean,
)

class AppUpdateRepository {
    private val json = Json { ignoreUnknownKeys = true }

    suspend fun fetchLatest(baseUrl: String, channel: String): AppUpdateManifest? =
        withContext(Dispatchers.IO) {
            try {
                val releases = "$baseUrl/releases"
                val nightly =
                    when (channel) {
                        "stable" -> null
                        "nightly" -> latestNightly(baseUrl) ?: return@withContext null
                        else -> return@withContext null
                    }
                val path = if (nightly == null) "latest/download" else "download/$nightly"
                val manifest = json.decodeFromString<AppUpdateManifest>(readJson("$releases/$path/latest.json"))
                val tag = nightly ?: "v${manifest.versionName}"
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

    // Skip desktop-only, dashboard and RC releases. Limit requests on shared networks.
    private fun latestNightly(baseUrl: String): String? {
        val repo = baseUrl.removePrefix("https://github.com/")
        for (page in 1..MAX_PAGES) {
            val url = "https://api.github.com/repos/$repo/releases?per_page=$PAGE_SIZE&page=$page"
            val entries = json.decodeFromString<List<Release>>(readJson(url, MAX_LIST_CHARS))
            entries.asSequence()
                .filter { it.prerelease && !it.draft && NIGHTLY.matches(it.tag) }
                .maxByOrNull { it.tag.split('-')[1].toInt() }
                ?.let { return it.tag }
            if (entries.size < PAGE_SIZE) break
        }
        return null
    }

    private fun readJson(url: String, limit: Int = MAX_MANIFEST_CHARS): String {
        val connection = URL(url).openConnection() as HttpURLConnection
        try {
            connection.connectTimeout = 5_000
            connection.readTimeout = 10_000
            connection.instanceFollowRedirects = true
            connection.useCaches = false
            connection.setRequestProperty("User-Agent", "YumeBox")
            connection.setRequestProperty("Accept", "application/json")
            check(connection.responseCode == 200 && connection.contentLengthLong <= limit)
            return connection.inputStream.bufferedReader(Charsets.UTF_8).use { reader ->
                val output = StringBuilder()
                val buffer = CharArray(8192)
                while (true) {
                    val read = reader.read(buffer)
                    if (read < 0) break
                    check(output.length + read <= limit)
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
                check(connection.responseCode == 200)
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
        val NIGHTLY = Regex("nightly-[0-9]+-[0-9a-f]{8}-(android|all)")
        val SHA256 = Regex("[0-9a-f]{64}")
        const val PAGE_SIZE = 10
        const val MAX_PAGES = 5
        const val MAX_LIST_CHARS = 8 * 1024 * 1024
        const val BUFFER_SIZE = 64 * 1024
        const val MAX_MANIFEST_CHARS = 1 * 1024 * 1024
    }
}
