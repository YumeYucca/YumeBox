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

import android.content.Context
import com.github.yumeyucca.yumebox.core.bridge.Compiler
import com.github.yumeyucca.yumebox.core.model.CompileRequest
import com.github.yumeyucca.yumebox.core.model.CompileResult
import com.github.yumeyucca.yumebox.core.runtime.PROXY_PROVIDER_SCOPE
import com.github.yumeyucca.yumebox.core.runtime.RULE_PROVIDER_SCOPE
import com.github.yumeyucca.yumebox.core.runtime.profileProviderScopeDir
import com.github.yumeyucca.yumebox.core.util.PersistedJson
import com.github.yumeyucca.yumebox.core.util.YamlCodec
import com.github.yumeyucca.yumebox.runtime.service.session.CompiledConfigPipeline
import com.github.yumeyucca.yumebox.runtime.service.session.RuntimeProfile
import java.io.File
import java.security.MessageDigest
import java.util.*
import timber.log.Timber

internal data class ExternalProvider(
    val name: String,
    val url: String,
    val target: File,
    val headers: List<Pair<String, String>>,
)

private val providerPathPrefixes = setOf("providers", "provider", "clash", "ruleset", "rules", "proxies")

internal val HTTP_URL_IN_TEXT = Regex("""https?://\S+""", RegexOption.IGNORE_CASE)

/** Resolve provider URLs, headers and cache locations from the same explicit chain as launch. */
internal fun providerProfile(
    context: Context,
    uuid: UUID,
    stagingDir: File,
    ageSecretKey: String?,
): String {
    val source = stagingDir.resolve("config.yaml")
    if (!ageSecretKey.isNullOrBlank() || source.isAgeEncryptedSource()) return ""
    val overrides = CompiledConfigPipeline(context).resolveOverrideSpecs(uuid.toString())
    if (overrides.isEmpty()) return readConfigText(source)
    val request =
        CompileRequest(
            profileUuid = uuid.toString(),
            profilePath = source.absolutePath,
            overrides = overrides,
            outputPath = "",
        )
    val result =
        PersistedJson.decodeFromString(
            CompileResult.serializer(),
            Compiler.nativeCompile(PersistedJson.encodeToString(CompileRequest.serializer(), request)),
        )
    check(result.success) { "Provider override compilation failed" }
    return result.finalYaml
}

/** Uploads must resolve to the same private binding as the shell, never an arbitrary profile path. */
internal fun fileProviderPaths(
    config: RuntimeProfile.Fields,
    profileDir: File,
    passthroughHome: File?,
): Map<String, String> {
    if (config.proxyProviders.isEmpty() && config.ruleProviders.isEmpty()) return emptyMap()
    val out = linkedMapOf<String, String>()
    listOf(
            config.proxyProviders to PROXY_PROVIDER_SCOPE,
            config.ruleProviders to RULE_PROVIDER_SCOPE,
        )
        .forEach { (definitions, scope) ->
            for ((name, definition) in definitions) {
                if (name.isBlank() || !definition.type.equals("file", ignoreCase = true)) continue
                val path = definition.path.trim().takeIf(String::isNotEmpty) ?: continue
                val base = profileProviderScopeDir(profileDir, scope)
                val target =
                    if (passthroughHome != null) {
                        passthroughHome.resolve(path).normalize()
                    } else {
                        val mrs = scope == RULE_PROVIDER_SCOPE && definition.format.equals("mrs", true)
                        val format = if (mrs) "mrs" else "yaml"
                        base.resolve(providerRelativePath(path, "", format, base))
                    }
                if (target.canonicalFile.toPath().startsWith(base.canonicalFile.toPath())) {
                    out["$scope:$name"] = target.absolutePath
                }
            }
        }
    return out
}

internal fun collectDownloadableProviders(
    configText: String,
    stagingDir: File,
    profileDir: File,
): List<ExternalProvider> {
    val root = parseConfigMap(configText) ?: return emptyList()
    return collectProvidersFromRoot(root, stagingDir, profileDir)
}

private fun parseConfigMap(content: String): Map<String, Any?>? = runCatching {
    val loaded = YamlCodec.loadMap(content, profile = true)
    loaded.takeIf { it.isNotEmpty() }
}
    .onFailure { Timber.w(it, "YAML parse failed for provider collection") }
    .getOrNull()

@Suppress("UNCHECKED_CAST")
private fun collectProvidersFromRoot(
    root: Map<String, Any?>,
    stagingDir: File,
    profileDir: File,
): List<ExternalProvider> = buildList {
    listOf(
            "proxy-providers" to PROXY_PROVIDER_SCOPE,
            "rule-providers" to RULE_PROVIDER_SCOPE,
        )
        .forEach { (field, scope) ->
            val definitions = asStringKeyedMap(root[field]) ?: return@forEach
            definitions.forEach { (name, rawDefinition) ->
                val definition = asStringKeyedMap(rawDefinition) ?: return@forEach
                val provider =
                    buildExternalProvider(
                        name = name,
                        definition = definition,
                        scope = scope,
                        stagingDir = stagingDir,
                        profileDir = profileDir,
                    ) ?: return@forEach
                add(provider)
            }
        }
}

private fun buildExternalProvider(
    name: String,
    definition: Map<String, Any?>,
    scope: String,
    stagingDir: File,
    profileDir: File,
): ExternalProvider? {
    val type = definition["type"]?.toString()?.trim().orEmpty()
    val url = definition["url"]?.toString().orEmpty().trim().trim('"', '\'').trim()
    if (!url.isHttpUrl() || type.equals("inline", ignoreCase = true)) return null

    val extension =
        if (
            scope == RULE_PROVIDER_SCOPE && definition["format"]?.toString()?.equals("mrs", ignoreCase = true) == true
        ) {
            "mrs"
        } else {
            "yaml"
        }

    val relative =
        providerRelativePath(
            path = definition["path"]?.toString().orEmpty(),
            url = url,
            extension = extension,
            profileProviderDir = profileProviderScopeDir(profileDir, scope),
        )
    val target = profileProviderScopeDir(stagingDir, scope).resolve(relative)
    val resolvedName = name.trim().ifEmpty { target.name }
    return ExternalProvider(
        name = resolvedName,
        url = url,
        target = target,
        headers = providerHeaders(definition),
    )
}

@Suppress("UNCHECKED_CAST")
private fun asStringKeyedMap(value: Any?): Map<String, Any?>? {
    val map = value as? Map<*, *> ?: return null
    if (map.isEmpty()) return emptyMap()
    val out = LinkedHashMap<String, Any?>(map.size)
    map.forEach { (rawKey, rawValue) ->
        val key = rawKey?.toString()?.trim().orEmpty()
        if (key.isNotEmpty()) out[key] = rawValue
    }
    return out
}

internal fun providerRelativePath(
    path: String,
    url: String,
    extension: String,
    profileProviderDir: File,
): String {
    val raw = path.trim().replace('\\', '/')
    val segments =
        if (raw.isBlank()) {
            emptyList()
        } else if (File(raw).isAbsolute) {
            absoluteProviderPathTail(raw, profileProviderDir) ?: listOf(File(raw).name)
        } else {
            raw.split('/')
        }
    val cleaned = mutableListOf<String>()
    segments.forEach { segment ->
        when (segment) {
            "",
            "." -> Unit
            ".." -> if (cleaned.isNotEmpty()) cleaned.removeAt(cleaned.lastIndex)
            else -> cleaned += segment
        }
    }
    while (cleaned.firstOrNull() in providerPathPrefixes) cleaned.removeAt(0)
    val relative = cleaned.joinToString("/")
    val withExtension =
        when {
            raw.isBlank() -> "${sha256(url)}.$extension"
            relative.isBlank() -> "provider.$extension"
            File(relative).extension.isNotBlank() -> relative
            else -> "$relative.$extension"
        }
    return withExtension
}

private fun absoluteProviderPathTail(path: String, providerDir: File): List<String>? {
    val normalizedPath = path.replace('\\', '/').trimEnd('/')
    val normalizedBase = providerDir.absolutePath.replace('\\', '/').trimEnd('/')
    if (!normalizedPath.startsWith("$normalizedBase/")) return null
    return normalizedPath.removePrefix("$normalizedBase/").split('/')
}

@Suppress("UNCHECKED_CAST")
internal fun providerHeaders(definition: Map<*, *>): List<Pair<String, String>> {
    val rawHeaders = definition["header"] as? Map<*, *> ?: return emptyList()
    return buildList {
        rawHeaders.forEach { (rawName, rawValue) ->
            val name = rawName?.toString()?.trim().orEmpty()
            if (name.isBlank()) return@forEach
            when (rawValue) {
                is Iterable<*> ->
                    rawValue.forEach { value -> value?.toString()?.takeIf(String::isNotBlank)?.let { add(name to it) } }

                else -> rawValue?.toString()?.takeIf(String::isNotBlank)?.let { add(name to it) }
            }
        }
    }
}

internal fun String.isHttpUrl(): Boolean =
    startsWith("https://", ignoreCase = true) || startsWith("http://", ignoreCase = true)

internal fun readConfigText(config: File): String = config.readText().removePrefix("\uFEFF")

internal fun sha256(value: String): String =
    MessageDigest.getInstance("SHA-256").digest(value.toByteArray()).joinToString("") { "%02x".format(it) }
