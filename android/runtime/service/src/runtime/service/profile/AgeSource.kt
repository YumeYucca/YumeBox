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

import java.io.File

/** age v1 payloads start with this marker, armored or binary. */
internal fun File.isAgeEncryptedSource(): Boolean {
    val header =
        inputStream().use { input ->
            val buffer = ByteArray(48)
            val read = input.read(buffer)
            if (read <= 0) "" else buffer.decodeToString(0, read)
        }
    return header.startsWith("age-encryption.org/v1") || header.startsWith("-----BEGIN AGE ENCRYPTED FILE-----")
}
