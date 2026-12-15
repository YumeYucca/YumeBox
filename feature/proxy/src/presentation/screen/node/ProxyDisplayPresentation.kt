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

package com.github.yumeyucca.yumebox.presentation.screen.node

import android.util.LruCache
import com.github.yumeyucca.yumebox.presentation.util.extractFlaggedName

internal data class ProxyDisplayPresentation(
    val countryCode: String?,
    val displayName: String,
)

private val presentationCache = LruCache<String, ProxyDisplayPresentation>(512)

private fun resolveProxyDisplayPresentationUncached(
    name: String,
    title: String?,
): ProxyDisplayPresentation {
    val normalizedName = name.trim()
    val normalizedTitle = title?.trim().orEmpty()
    if (normalizedTitle.isEmpty() || normalizedTitle == normalizedName) {
        val result = extractFlaggedName(normalizedName)
        return ProxyDisplayPresentation(
            countryCode = result.countryCode,
            displayName = result.displayName.ifBlank { normalizedName },
        )
    }
    val primary = extractFlaggedName(normalizedTitle)
    val fallback =
        if (primary.countryCode == null || primary.displayName.isBlank()) {
            extractFlaggedName(normalizedName)
        } else {
            null
        }

    return ProxyDisplayPresentation(
        countryCode = primary.countryCode ?: fallback?.countryCode,
        displayName = primary.displayName.ifBlank { fallback?.displayName.orEmpty().ifBlank { normalizedName } },
    )
}

internal fun resolveProxyDisplayPresentation(
    name: String,
    title: String?,
): ProxyDisplayPresentation {
    val cacheKey = name + '\u0000' + title.orEmpty()
    presentationCache.get(cacheKey)?.let { return it }
    return resolveProxyDisplayPresentationUncached(name, title).also { presentationCache.put(cacheKey, it) }
}
