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

package dev.yume.build

import java.io.File
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.time.Duration

class MavenFiles(root: File) {
    private val local = root.resolve(".kotlin/yumebox/maven")
    private val client =
        HttpClient.newBuilder()
            .followRedirects(HttpClient.Redirect.NORMAL)
            .connectTimeout(Duration.ofSeconds(20))
            .build()
    private val shared =
        when {
            System.getProperty("os.name").startsWith("Windows") ->
                File(System.getenv("LOCALAPPDATA"), "JetBrains/Kotlin/.m2.cache")
            System.getProperty("os.name").startsWith("Mac") ->
                File(System.getProperty("user.home"), "Library/Caches/JetBrains/Kotlin/.m2.cache")
            else ->
                File(
                    System.getenv("XDG_CACHE_HOME") ?: File(System.getProperty("user.home"), ".cache").path,
                    "JetBrains/Kotlin/.m2.cache",
                )
        }
    private val githubPackages = "https://maven.pkg.github.com/YumeYucca/lucide-compose"
    private val githubCredentials: String? = run {
        val properties = java.util.Properties()
        root.resolve("local.properties").takeIf { it.isFile }?.inputStream()?.use(properties::load)
        val user = properties.getProperty("gpr.user") ?: System.getenv("GITHUB_ACTOR")
        val key = properties.getProperty("gpr.key") ?: System.getenv("GITHUB_TOKEN")
        if (user.isNullOrEmpty() || key.isNullOrEmpty()) null
        else java.util.Base64.getEncoder().encodeToString("$user:$key".toByteArray())
    }
    private val repositories = buildList {
        if (System.getenv("GITHUB_ACTIONS") == "true") {
            add("https://maven-central.storage-download.googleapis.com/maven2")
        }
        add("https://dl.google.com/dl/android/maven2")
        add("https://repo1.maven.org/maven2")
        add("https://jitpack.io")
        add("https://raw.githubusercontent.com/MetaCubeX/maven-backup/main/releases")
    }

    fun artifact(group: String, name: String, version: String, extension: String): File =
        get("${group.replace('.', '/')}/$name/$version/$name-$version.$extension")

    fun get(path: String): File {
        require(!path.startsWith('/') && path.split('/').none { it == ".." })
        shared
            .resolve(path)
            .takeIf { it.isFile }
            ?.let {
                return it
            }
        val destination = local.resolve(path)
        if (destination.isFile) return destination
        val candidates =
            if (path.startsWith("io/github/YumeYucca/")) {
                if (githubCredentials == null) emptyList() else listOf(githubPackages)
            } else {
                repositories
            }
        for (repository in candidates) {
            val response =
                runCatching {
                    client.send(
                        HttpRequest.newBuilder(URI.create("$repository/$path"))
                            .timeout(Duration.ofSeconds(45))
                            .apply {
                                if (repository == githubPackages) {
                                    header("Authorization", "Basic $githubCredentials")
                                }
                            }
                            .GET()
                            .build(),
                        HttpResponse.BodyHandlers.ofByteArray(),
                    )
                }
                    .getOrNull() ?: continue
            if (response.statusCode() != 200) continue
            destination.parentFile.mkdirs()
            val temporary = File.createTempFile("download-", ".tmp", destination.parentFile)
            temporary.writeBytes(response.body())
            java.nio.file.Files.move(
                temporary.toPath(),
                destination.toPath(),
                java.nio.file.StandardCopyOption.REPLACE_EXISTING,
            )
            return destination
        }
        error("Required Maven file unavailable: $path")
    }
}
