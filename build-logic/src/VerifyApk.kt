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

package dev.yume.packer

import java.io.DataInputStream
import java.io.File
import java.security.MessageDigest
import java.util.zip.ZipFile
import org.tukaani.xz.XZInputStream

fun verifyPackedPayload(apk: File) {
    ZipFile(apk).use { zip ->
        check(zip.getEntry("classes.dex") != null && zip.getEntry("classes2.dex") == null) {
            "Invalid loader DEX layout"
        }
        listOf("libloader", "libmihomo", "libpreview").forEach {
            check(zip.getEntry("lib/arm64-v8a/$it.so") != null) { "Missing bootstrap library $it" }
        }
        val metadata = requireNotNull(zip.getEntry(PayloadFormat.METADATA)) { "Missing loader metadata" }
        DataInputStream(zip.getInputStream(metadata)).use { input ->
            check(input.readInt() == PayloadFormat.MAGIC && input.readInt() == PayloadFormat.VERSION) {
                "Unsupported payload format"
            }
            check(input.readUTF().length == 64)
            check(input.readUTF() == "com.github.yumeyucca.yumebox.App")
            check(input.readUTF() == "androidx.core.app.CoreComponentFactory")
            fun verifyEntry(native: Boolean) {
                if (native) check(input.readUTF() == "arm64-v8a") { "Unexpected native ABI" }
                val path = input.readUTF()
                val name = input.readUTF()
                check(!name.contains('/') && !name.contains('\\') && path.startsWith("${PayloadFormat.ROOT}/"))
                val size = input.readLong()
                val expected = input.readNBytes(32)
                val entry = requireNotNull(zip.getEntry(path)) { "Missing payload $path" }
                val digest = MessageDigest.getInstance("SHA-256")
                var count = 0L
                XZInputStream(zip.getInputStream(entry)).use { stream ->
                    val buffer = ByteArray(64 * 1024)
                    while (true) {
                        val read = stream.read(buffer)
                        if (read < 0) break
                        count += read
                        check(count <= size) { "Expanded payload exceeds declared length: $path" }
                        digest.update(buffer, 0, read)
                    }
                }
                check(count == size && digest.digest().contentEquals(expected)) { "Corrupt payload $path" }
            }
            val dexCount = input.readInt()
            check(dexCount in 1..zip.size())
            repeat(dexCount) { verifyEntry(false) }
            val nativeCount = input.readInt()
            check(nativeCount in 1..zip.size())
            repeat(nativeCount) { verifyEntry(true) }
            check(input.read() == -1) { "Trailing loader metadata" }
        }
    }
}
