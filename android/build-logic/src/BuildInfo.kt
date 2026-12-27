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
import java.nio.file.Path
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.Properties
import kotlinx.serialization.json.*

fun loadProperties(file: File): Properties =
    Properties().apply { if (file.isFile) file.reader(Charsets.UTF_8).use(::load) }

fun requestPlan(properties: Properties): BuildPlan =
    planBuild(
        BuildRequest(
            productName = properties.getProperty("project.name"),
            baseVersionName = properties.getProperty("project.version.name"),
            versionCodeEpoch = properties.getProperty("project.version.code").toInt(),
            buildNumber = properties.getProperty("build.number"),
            buildHash = properties.getProperty("build.hash"),
            buildSuffix = properties.getProperty("build.suffix"),
            buildBranch = properties.getProperty("build.branch"),
            geoBundle = properties.getProperty("geo.bundle", "false").toBooleanStrict(),
            outputPrefix = properties.getProperty("apk.output.prefix"),
            outputChannel = properties.getProperty("apk.output.channel"),
            outputTail = properties.getProperty("apk.output.tail"),
        )
    )

fun resolveCoreIdentity(root: File, request: Properties): Map<String, String> {
    val config = loadProperties(root.resolve("kernel.properties"))
    val tree = root.resolve(config.getProperty("external.mihomo.dir", "kernel/sources/mihomo"))
    val liveCommit =
        if (tree.isDirectory)
            runCatching {
                val process =
                    ProcessBuilder("git", "-C", tree.path, "rev-parse", "--short=8", "HEAD")
                        .redirectError(ProcessBuilder.Redirect.DISCARD)
                        .start()
                process.inputStream
                    .bufferedReader()
                    .use { it.readText().trim() }
                    .takeIf { process.waitFor() == 0 && it.isNotEmpty() }
            }
                .getOrNull()
        else null
    val kernelChannel = request.getProperty("kernel.channel").orEmpty().trim()
    val stampCandidates =
        if (kernelChannel.isNotEmpty()) {
            listOf(root.resolve("build/native/kernels/$kernelChannel/core-version.properties"))
        } else {
            // The bundled core is what jniLibs holds; prefer its own stamp over a possibly
            // stale generated stamp left by an earlier build of a different channel.
            listOf(
                root.resolve("jniLibs/arm64-v8a/core-version.properties"),
                root.resolve("build/generated/core-version.properties"),
            )
        }
    val stamp =
        stampCandidates
            .map(::loadProperties)
            .firstOrNull { it.getProperty("core.commit", "unknown") != "unknown" } ?: Properties()
    val explicitCommit = request.getProperty("core.commit")?.takeIf(String::isNotBlank)
    val fromStamp = explicitCommit == null && stamp.getProperty("core.commit") != null
    val commit = explicitCommit ?: stamp.getProperty("core.commit") ?: liveCommit ?: "unknown"
    val configuredBranch =
        config.getProperty("external.mihomo.branch", "Alpha") + config.getProperty("external.mihomo.suffix", "")
    val branch =
        request.getProperty("core.branch")?.takeIf(String::isNotBlank)
            ?: if (fromStamp) stamp.getProperty("core.branch", configuredBranch) else configuredBranch
    val time =
        if (config.getProperty("external.mihomo.includeTimestamp", "false").toBoolean())
            SimpleDateFormat("yyyyMMddHHmm", Locale.US).format(Date())
        else "local"
    return mapOf(
        "CORE_BRANCH" to branch,
        "CORE_COMMIT" to commit,
        "CORE_VERSION" to
            if (fromStamp) stamp.getProperty("core.displayVersion", "$branch-$commit") else "$branch-$commit",
        "CORE_GIT_VERSION" to
            if (fromStamp) stamp.getProperty("core.gitVersion", "${branch.replace('_', '-')}_${commit}_$time")
            else "${branch.replace('_', '-')}_${commit}_$time",
    )
}

fun generateBuildInfo(
    requestFile: Path,
    catalogFile: Path,
    resourceSymbols: Path,
    namespace: String?,
    sourceDir: Path,
) {
    if (namespace == null) {
        val output = sourceDir.toFile().apply { mkdirs() }
        output.walkTopDown().filter(File::isFile).forEach { check(it.delete()) }
        Json.parseToJsonElement(resourceSymbols.toFile().readText()).jsonObject.forEach { (path, contents) ->
            require(path.endsWith(".java") && !path.startsWith('/') && path.split('/').none { it == ".." })
            output.resolve(path).apply {
                parentFile.mkdirs()
                writeText(contents.jsonPrimitive.content)
            }
        }
        return
    }
    require(requestFile.toFile().isFile) {
        "Build request missing; run .\\gradlew.bat packageRelease or ./gradlew packageRelease"
    }
    val request = loadProperties(requestFile.toFile())
    val plan = requestPlan(request)
    val javet =
        Regex("(?m)^javetNodeAndroid\\s*=\\s*\"([^\"]+)\"").find(catalogFile.toFile().readText())?.groupValues?.get(1)
            ?: error("Missing Javet version in catalog")
    val output = sourceDir.toFile().apply { mkdirs() }.resolve("BuildInfo.kt")
    val updateChannel =
        when (request.getProperty("update.channel").orEmpty()) {
            "pre" -> "nightly"
            "stable" -> "stable"
            else -> ""
        }
    output.writeText(
        buildString {
            appendLine("package $namespace")
            appendLine("object BuildInfo {")
            appendLine("    const val DEBUG: Boolean = ${request.getProperty("build.type") == "debug"}")
            appendLine("    const val VERSION_CODE: Int = ${plan.versionCode}")
            appendLine("    const val VERSION_NAME: String = ${kotlinString(plan.versionName)}")
            appendLine(
                "    const val BASE_VERSION: String = ${kotlinString(request.getProperty("project.version.name"))}"
            )
            appendLine("    const val JAVET_VERSION: String = ${kotlinString(javet)}")
            appendLine("    const val UPDATE_CHANNEL: String = ${kotlinString(updateChannel)}")
            appendLine(
                "    const val UPDATE_BASE_URL: String = ${kotlinString(request.getProperty("update.baseUrl", ""))}"
            )
            listOf("CORE_BRANCH", "CORE_COMMIT", "CORE_VERSION", "CORE_GIT_VERSION").forEach { key ->
                appendLine("    const val $key: String = ${kotlinString(request.getProperty(key, "unknown"))}")
            }
            appendLine("}")
        }
    )
}

private fun kotlinString(value: String): String = buildString {
    append(34.toChar())
    value.forEach { character ->
        when (character.code) {
            34,
            36,
            92 -> append(92.toChar()).append(character)
            10 -> append(92.toChar()).append('n')
            13 -> append(92.toChar()).append('r')
            else -> append(character)
        }
    }
    append(34.toChar())
}
