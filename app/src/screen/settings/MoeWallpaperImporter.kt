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

package com.github.yumeyucca.yumebox.screen.settings

import android.content.Context
import androidx.core.net.toUri
import com.github.yumeyucca.yumebox.core.util.moeWallpaperFile
import java.io.File
import java.io.InputStream
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.withContext

/**
 * Copies the Moe wallpaper from an external `sourceUri` (typically a `content://` URI from the
 * photo picker) into the app-private files dir, so rendering survives deletion/permission loss of
 * the original source.
 *
 * The copy is written to a temp file then renamed over the stable slot, so a half-written copy
 * never replaces a good one (storage-failure edge case).
 *
 * @return a `file://` URI pointing at the local copy on success, or `null` if the source could not
 *   be read (caller should fall back to the original source URI in that case).
 */
object MoeWallpaperImporter {
    private val revision = MutableStateFlow(0L)
    internal val localRevision = revision.asStateFlow()

    // The URI stays the same across imports, startup recovery and backup restores.
    internal fun replaceLocal(context: Context, input: InputStream): String {
        val target = context.moeWallpaperFile()
        val temporary = File.createTempFile("wallpaper-", ".tmp", target.parentFile)
        try {
            val bytes = temporary.outputStream().use { input.copyTo(it) }
            check(bytes > 0 && temporary.renameTo(target)) { "Failed to replace home wallpaper" }
            revision.update { it + 1 }
            return "file://${target.absolutePath}"
        } finally {
            temporary.delete()
        }
    }

    suspend fun importToLocal(context: Context, sourceUri: String): String? =
        withContext(Dispatchers.IO) {
            runCatching {
                context.contentResolver.openInputStream(sourceUri.toUri())?.use {
                    replaceLocal(context, it)
                }
            }
                .onFailure { error ->
                    // Cancellation is not an import failure: reporting null here would make the
                    // caller keep the old wallpaper as if the copy had simply failed.
                    if (error is CancellationException) throw error
                }
                .getOrNull()
        }
}
