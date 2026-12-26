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

package com.github.yumeyucca.yumebox.data.store

import com.github.yumeyucca.yumebox.data.model.OverrideContentType
import java.io.File

fun findOverrideFile(configsDir: File, id: String, preferred: OverrideContentType?): File? {
    if (preferred != null) {
        val file = configsDir.resolve("$id.${preferred.extension}")
        if (file.exists()) return file
    }
    for (extension in OverrideContentType.knownExtensions) {
        if (extension == preferred?.extension) continue
        val file = configsDir.resolve("$id.$extension")
        if (file.exists()) return file
    }
    return null
}
