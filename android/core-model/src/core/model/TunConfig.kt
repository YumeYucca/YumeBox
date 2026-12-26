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

package com.github.yumeyucca.yumebox.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Host arguments for explicitly app-managed Root Tun. DNS belongs to the profile. */
@Serializable
data class TunConfig(
    val enable: Boolean = true,
    @SerialName("device") val ifName: String = DefaultIfName,
    val mtu: Int = DefaultMtu,
    val stack: String = "gvisor",
    @SerialName("inet4-address") val inet4Address: List<String> = listOf("172.19.0.1/30"),
    @SerialName("inet6-address") val inet6Address: List<String> = emptyList(),
    @SerialName("auto-route") val autoRoute: Boolean = true,
    @SerialName("strict-route") val strictRoute: Boolean = false,
    @SerialName("auto-redirect") val autoRedirect: Boolean = true,
    @SerialName("auto-detect-interface") val autoDetectInterface: Boolean = true,
    @SerialName("include-uid") val includeUid: List<Int> = emptyList(),
    @SerialName("exclude-uid") val excludeUid: List<Int> = emptyList(),
    @SerialName("exclude-uid-range") val excludeUidRange: List<String> = listOf("0:9999"),
    @SerialName("include-android-user") val includeAndroidUser: List<Int> = emptyList(),
    @SerialName("route-exclude-address") val routeExcludeAddress: List<String> = emptyList(),
) {
    companion object {
        /**
         * Defaults shared with the settings store, so a fresh install and a locally built config start from exactly the
         * same values instead of two literals that have to be kept in step.
         */
        const val DefaultIfName: String = "Yume"
        const val DefaultMtu: Int = 1500
    }
}
