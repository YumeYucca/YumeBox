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

package com.github.yumeyucca.yumebox.runtime.service.session

import android.content.Context
import com.github.yumeyucca.yumebox.core.bridge.Compiler
import com.github.yumeyucca.yumebox.core.model.CompileRawResult
import com.github.yumeyucca.yumebox.core.model.CompileRequest
import com.github.yumeyucca.yumebox.core.model.CompileResult
import com.github.yumeyucca.yumebox.core.model.OverrideSpec
import com.github.yumeyucca.yumebox.core.util.PersistedJson
import com.github.yumeyucca.yumebox.core.util.YamlCodec
import com.github.yumeyucca.yumebox.data.model.BuiltInOverrideCatalog
import com.github.yumeyucca.yumebox.data.model.OverrideContentType
import com.github.yumeyucca.yumebox.data.store.BuiltInOverrideFileStore
import com.github.yumeyucca.yumebox.runtime.service.profile.isAgeEncryptedSource
import java.io.File
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

class CompiledConfigPipeline(private val context: Context) {
    /** Only explicitly bound, enabled files participate. Old runtime files are never discovered by filename. */
    fun resolveOverrideSpecs(profileUuid: String, scratchDir: File? = null): List<OverrideSpec> {
        val overridesDir = context.filesDir.resolve("overrides")
        val builtIns = BuiltInOverrideFileStore(context, scratchDir ?: overridesDir)
        val metadata = loadMetadataIndex(overridesDir.resolve("metadata.yaml"))
        val chain = metadata.profileChains[profileUuid]
        val disabledOverrideIds = chain?.disabledOverrideIds.orEmpty().toSet()
        return chain
            ?.overrideIds
            .orEmpty()
            .filterNot(disabledOverrideIds::contains)
            .filterNot {
                it.startsWith(LEGACY_PRESET_PREFIX) ||
                    it.startsWith(INTERNAL_RUNTIME_PREFIX) ||
                    BuiltInOverrideCatalog.isRetired(it)
            }
            .distinct()
            .map { overrideId ->
                val file =
                    resolveUserOverrideFile(overridesDir, overrideId, metadata, builtIns)
                        ?: error("Override config not found for profile=$profileUuid id=$overrideId")
                // liboverride truncates the log beside each JS file. Inspection must leave the live log intact.
                if (scratchDir != null && file.extension == OverrideContentType.JavaScript.extension) {
                    file.copyTo(scratchDir.resolve(file.name)).toOverrideSpec()
                } else {
                    file.toOverrideSpec()
                }
            }
    }

    /**
     * Produce the same document for launch and inspection. Age sources use the in-memory raw compiler for explicit
     * overrides; passthrough returns their original decrypted bytes.
     */
    suspend fun compile(spec: RuntimeSpec): CompileResult =
        withContext(Dispatchers.Default) {
            val request = buildRequest(spec)
            val requestJson = PersistedJson.encodeToString(CompileRequest.serializer(), request)
            if (spec.passthrough || !File(request.profilePath).isAgeEncryptedSource()) {
                val result =
                    PersistedJson.decodeFromString(CompileResult.serializer(), Compiler.nativeCompile(requestJson))
                check(result.success) { result.error ?: "override compile failed" }
                result
            } else {
                val result =
                    PersistedJson.decodeFromString(
                        CompileRawResult.serializer(),
                        Compiler.nativeCompileRaw(requestJson),
                    )
                check(result.success) { result.error ?: "override raw compile failed" }
                CompileResult(
                    success = true,
                    fingerprint = result.fingerprint,
                    finalYaml = YamlCodec.dumpValue(YamlCodec.loadValue(result.configRaw)),
                    warnings = result.warnings,
                )
            }
        }

    fun extractProxyGroupNames(finalYaml: String): List<String> = runCatching {
        YamlCodec.decode(CompiledGroupConfig.serializer(), finalYaml)
            .proxyGroups
            .map { it.name.trim() }
            .filter { it.isNotEmpty() }
    }
        .getOrDefault(emptyList())

    private fun buildRequest(spec: RuntimeSpec): CompileRequest {
        val profileDir = File(spec.profileDir)
        return CompileRequest(
            profileUuid = spec.profileUuid,
            profilePath = profileDir.resolve("config.yaml").absolutePath,
            overrides = spec.overrideSpecs,
            outputPath = profileDir.resolve("runtime.yaml").absolutePath,
            ageSecretKey = spec.ageSecretKey,
            passthrough = spec.passthrough,
        )
    }

    private fun loadMetadataIndex(metadataFile: File): MetadataIndexPayload {
        if (!metadataFile.exists()) return MetadataIndexPayload()
        return runCatching { YamlCodec.decode(MetadataIndexPayload.serializer(), metadataFile.readText()) }
            .getOrDefault(MetadataIndexPayload())
    }

    private fun resolveUserOverrideFile(
        overridesDir: File,
        overrideId: String,
        metadataIndex: MetadataIndexPayload,
        builtIns: BuiltInOverrideFileStore,
    ): File? {
        if (BuiltInOverrideCatalog.isBuiltIn(overrideId)) {
            builtIns.sync(overrideId)?.let {
                return it
            }
        }
        val expectedExtension =
            metadataIndex.configs[overrideId]?.contentType?.let(OverrideContentType::fromExtension)?.extension
        if (expectedExtension != null) {
            val expectedFile = overridesDir.resolve("configs/$overrideId.$expectedExtension")
            if (expectedFile.exists()) return expectedFile
        }
        return OverrideContentType.knownExtensions
            .asSequence()
            .map { extension -> overridesDir.resolve("configs/$overrideId.$extension") }
            .firstOrNull(File::exists)
    }

    private fun File.toOverrideSpec(): OverrideSpec {
        val extension = extension.lowercase().ifBlank { error("Override file missing extension") }
        return OverrideSpec(path = absolutePath, ext = extension)
    }

    @Serializable
    private data class CompiledGroupConfig(
        @SerialName("proxy-groups") val proxyGroups: List<CompiledProxyGroup> = emptyList()
    )

    @Serializable private data class CompiledProxyGroup(val name: String = "")

    @Serializable
    private data class MetadataIndexPayload(
        val configs: Map<String, ConfigMetadataPayload> = emptyMap(),
        val profileChains: Map<String, ProfileChainPayload> = emptyMap(),
    )

    @Serializable private data class ConfigMetadataPayload(val contentType: String = "yaml")

    @Serializable
    private data class ProfileChainPayload(
        val overrideIds: List<String> = emptyList(),
        val disabledOverrideIds: List<String> = emptyList(),
    )

    private companion object {
        const val INTERNAL_RUNTIME_PREFIX = "__runtime__"
        const val LEGACY_PRESET_PREFIX = "preset-"
    }
}
