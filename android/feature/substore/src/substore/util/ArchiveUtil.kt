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

package com.github.yumeyucca.yumebox.substore.util

import java.io.File
import java.io.FileInputStream
import java.io.FileOutputStream
import java.io.InputStream
import java.util.zip.ZipInputStream
import org.apache.commons.compress.archivers.tar.TarArchiveInputStream
import org.apache.commons.compress.compressors.gzip.GzipCompressorInputStream

object ArchiveUtil {
    private const val COPY_BUFFER_SIZE = 32 * 1024

    fun unzipZip(zipFile: File, destination: File): Boolean =
        extractArchive(zipFile, destination) { input, canonicalDest ->
            ZipInputStream(input).use { zip ->
                generateSequence { zip.nextEntry }
                    .forEach { entry ->
                        handleEntry(canonicalDest, entry.name, entry.isDirectory) { writeEntry(zip, it) }
                    }
            }
        }

    fun untar(tarFile: File, destination: File): Boolean =
        extractArchive(tarFile, destination) { input, canonicalDest ->
            TarArchiveInputStream(input).use { tar ->
                generateSequence { tar.nextEntry }
                    .forEach { entry ->
                        handleEntry(canonicalDest, entry.name, entry.isDirectory) { writeEntry(tar, it) }
                    }
            }
        }

    fun untarGz(tarGzFile: File, destination: File): Boolean =
        extractArchive(tarGzFile, destination) { input, canonicalDest ->
            GzipCompressorInputStream(input).use { gzip ->
                TarArchiveInputStream(gzip).use { tar ->
                    generateSequence { tar.nextEntry }
                        .forEach { entry ->
                            handleEntry(canonicalDest, entry.name, entry.isDirectory) { writeEntry(tar, it) }
                        }
                }
            }
        }

    private inline fun extractArchive(
        archiveFile: File,
        destination: File,
        readEntries: (InputStream, File) -> Unit,
    ): Boolean {
        if (!archiveFile.isFile) return false

        return runCatching {
                prepareDestination(destination)
                val canonicalDest = destination.canonicalFile
                FileInputStream(archiveFile).buffered(COPY_BUFFER_SIZE).use { input ->
                    readEntries(input, canonicalDest)
                }
                true
            }
            .getOrDefault(false)
    }

    private inline fun handleEntry(
        canonicalDestination: File,
        entryName: String,
        isDirectory: Boolean,
        write: (File) -> Unit,
    ) {
        val target = resolveEntryTarget(canonicalDestination, entryName)
        if (isDirectory) {
            ensureDirectory(target)
        } else {
            write(target)
        }
    }

    private fun prepareDestination(destination: File) {
        if (!destination.exists()) {
            if (!destination.mkdirs()) {
                throw IllegalStateException("Cannot create directory: ${destination.absolutePath}")
            }
        }
        if (!destination.isDirectory) {
            throw IllegalStateException("Destination is not a directory: ${destination.absolutePath}")
        }
    }

    private fun resolveEntryTarget(canonicalDestination: File, entryName: String): File {
        val canonicalTarget = File(canonicalDestination, entryName).canonicalFile
        if (!canonicalTarget.toPath().startsWith(canonicalDestination.toPath())) {
            throw SecurityException("Path traversal detected: $entryName")
        }
        return canonicalTarget
    }

    private fun ensureDirectory(directory: File) {
        if (directory.exists()) {
            if (!directory.isDirectory) {
                throw IllegalStateException("Path exists but is not a directory: ${directory.absolutePath}")
            }
        } else if (!directory.mkdirs()) {
            throw IllegalStateException("Cannot create directory: ${directory.absolutePath}")
        }
    }

    private fun writeEntry(input: InputStream, targetFile: File) {
        targetFile.parentFile?.let { ensureDirectory(it) }
        FileOutputStream(targetFile).buffered(COPY_BUFFER_SIZE).use { output ->
            input.copyTo(output, bufferSize = COPY_BUFFER_SIZE)
        }
    }
}
