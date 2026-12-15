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

package com.github.yumeyucca.yumebox.feature.editor.engine

import android.content.res.AssetManager
import java.io.DataInputStream
import java.io.InputStream
import java.lang.ref.SoftReference
import java.util.WeakHashMap
import java.util.zip.ZipInputStream
import org.tukaani.xz.XZInputStream

/** 只在首次使用时解压整包。各调用方取得独立的流，不重复扫描或解析其他语法。 */
public class TextAssetArchive(private val name: String) {
    private val cache = WeakHashMap<AssetManager, SoftReference<Map<String, ByteArray>>>()

    @Synchronized
    public fun open(assets: AssetManager, path: String): InputStream {
        val entries =
            cache[assets]?.get()
                ?: assets.open(name).use(::readPackedTextAssets).also { cache[assets] = SoftReference(it) }
        return checkNotNull(entries[path]) { "Missing $path in $name" }.inputStream()
    }
}

internal fun readPackedTextAssets(input: InputStream): Map<String, ByteArray> =
    ZipInputStream(XZInputStream(input).buffered()).use { zip ->
        val data = DataInputStream(zip)
        buildMap {
            while (true) {
                val entry = zip.nextEntry ?: break
                if (entry.isDirectory) continue
                require(entry.size in 0..Int.MAX_VALUE.toLong()) { entry.name }
                put(entry.name, ByteArray(entry.size.toInt()).also(data::readFully))
            }
        }
    }
