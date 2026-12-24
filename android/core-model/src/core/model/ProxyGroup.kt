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

@file:Suppress("JavaDefaultMethodsNotOverriddenByDelegation", "UnusedSymbol", "RedundantIf")

package com.github.yumeyucca.yumebox.core.model

import kotlinx.serialization.Serializable

@Serializable
data class ProxyGroup(
    val name: String = "",
    val type: String,
    val proxies: List<Proxy>,
    val now: String,
    val icon: String? = null,
    val hidden: Boolean = false,
)

val ProxyGroup.isSelectable: Boolean
    get() = type.isManuallySelectable

val ProxyGroup.isProxyGroup: Boolean
    get() = type in Proxy.Type.groupTypes || now.isNotBlank() || proxies.isNotEmpty()
