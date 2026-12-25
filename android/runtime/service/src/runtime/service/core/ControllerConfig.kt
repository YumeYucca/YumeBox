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

package com.github.yumeyucca.yumebox.runtime.service.core

/** Read only the compiled top-level scalar. Android SnakeYAML rejects emoji elsewhere in the profile. */
internal fun controllerAddressFromConfig(yaml: String): String? {
    return yaml.lineSequence()
        .firstOrNull { it.startsWith("external-controller:") }
        ?.substringAfter(':')
        ?.substringBefore('#')
        ?.trim()
        ?.trim('"', '\'')
        .takeUnless {
            it.equals("null", ignoreCase = true) ||
                it == "~" ||
                it.equals("true", ignoreCase = true) ||
                it.equals("false", ignoreCase = true) ||
                it?.toDoubleOrNull() != null
        }
        ?.takeIf(String::isNotBlank)
}

/** Profile-defined controllers keep the configured secret, including an empty one. */
internal fun controllerSecretFromConfig(yaml: String): String {
    val raw = yaml.lineSequence().firstOrNull { it.startsWith("secret:") }?.substringAfter(':')?.trim() ?: return ""
    return raw.trim('"', '\'').trim()
}
