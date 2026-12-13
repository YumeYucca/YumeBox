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

package com.github.yumeyucca.yumebox.common.util

import java.io.File
import java.io.FileOutputStream
import java.nio.file.AtomicMoveNotSupportedException
import java.nio.file.Files
import java.nio.file.StandardCopyOption

/**
 * Writes [text] next to [this] and renames it into place, so a process death or a full disk leaves the previous content
 * intact instead of a truncated file. Blocking: callers run it on an IO dispatcher.
 */
fun File.writeTextAtomically(text: String) {
    val parent = parentFile ?: error("target file has no parent: $path")
    check(parent.exists() || parent.mkdirs()) { "Failed to create directory: ${parent.path}" }
    val tmp = File.createTempFile("$name.", ".tmp", parent)
    try {
        FileOutputStream(tmp).bufferedWriter().use { writer ->
            writer.write(text)
            writer.flush()
        }
        FileOutputStream(tmp, true).use { output -> output.fd.sync() }
        val tmpPath = tmp.toPath()
        val targetPath = toPath()
        try {
            Files.move(tmpPath, targetPath, StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE)
        } catch (_: AtomicMoveNotSupportedException) {
            Files.move(tmpPath, targetPath, StandardCopyOption.REPLACE_EXISTING)
        }
    } catch (error: Exception) {
        try {
            tmp.delete()
        } catch (_: Throwable) {}
        throw error
    }
}
