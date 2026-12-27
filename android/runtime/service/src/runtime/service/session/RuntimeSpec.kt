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

import com.github.yumeyucca.yumebox.core.bridge.Compiler
import com.github.yumeyucca.yumebox.core.model.OverrideSpec
import com.github.yumeyucca.yumebox.core.util.YamlCodec
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonPrimitive

data class RuntimeSpec(
    val profileUuid: String,
    val profileName: String,
    val profileDir: String,
    val ageSecretKey: String?,
    val overrideSpecs: List<OverrideSpec>,
    val passthrough: Boolean,
)

/** Read the fields needed by Android once. Never serialize this projection back over the profile. */
class RuntimeProfile(val yaml: String) {
    val fields = YamlCodec.decodeProfile(Fields.serializer(), yaml)

    // Keep the Go YAML runtime out of the kernel process: Android arm64 Go runtimes share a TLS slot.
    internal fun launchBytes(profileDir: String, passthrough: Boolean = false, preview: Boolean = false): ByteArray {
        val hasProviders = fields.proxyProviders.isNotEmpty() || fields.ruleProviders.isNotEmpty()
        return if (preview || (!passthrough && hasProviders)) {
            Compiler.nativePrepareHost(yaml, profileDir, preview)
        } else {
            yaml.toByteArray(Charsets.UTF_8)
        }
    }

    @Serializable
    class Fields(
        val tun: Switch? = null,
        val dns: Switch? = null,
        val listeners: List<Listener> = emptyList(),
        @SerialName("proxy-groups") val groups: List<Group> = emptyList(),
        @SerialName("proxy-providers") val proxyProviders: Map<String, Provider> = emptyMap(),
        @SerialName("rule-providers") val ruleProviders: Map<String, Provider> = emptyMap(),
        @SerialName("external-controller") val controller: String = "",
        @SerialName("external-controller-unix") val unix: String = "",
        @SerialName("external-controller-ipc") val ipc: String = "",
        val secret: String = "",
        @SerialName("mixed-port") val mixedPort: Int = 0,
        val port: Int = 0,
        @SerialName("allow-lan") val allowLan: Boolean? = null,
        @SerialName("bind-address") val bindAddress: String? = null,
    ) {
        val httpProxyPort: Int?
            get() {
                // When LAN access is disabled Mihomo always binds its built-in inbounds to IPv4 loopback.
                if (allowLan == true && bindAddress.orEmpty() !in loopbackProxyBindings) return null
                return mixedPort.takeIf { it in 1..65535 } ?: port.takeIf { it in 1..65535 }
            }

        companion object {
            private val loopbackProxyBindings = setOf("", "*", "0.0.0.0", "127.0.0.1", "localhost")
        }
    }

    @Serializable class Switch(val enable: Boolean = false)

    @Serializable class Listener(val type: String = "")

    @Serializable class Group(val name: JsonPrimitive? = null)

    @Serializable
    class Provider(
        val type: String = "",
        val path: String = "",
        val format: String = "",
    )
}

/** The compiled document and the exact bytes validated for launch. */
class LoadedRuntime(
    val spec: RuntimeSpec,
    val config: RuntimeProfile,
    val configBytes: ByteArray,
)

/** Only the document goes to the editor. The launch spec also contains the age identity. */
class ProfileRuntimeConfig(
    val profileUuid: String,
    val yaml: String,
    val isPreview: Boolean = false,
)
