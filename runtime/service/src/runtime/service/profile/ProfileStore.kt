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

@file:UseSerializers(UUIDSerializer::class)

package com.github.yumeyucca.yumebox.runtime.service.profile

import com.github.yumeyucca.yumebox.core.util.PersistedJson
import com.github.yumeyucca.yumebox.runtime.api.UUIDSerializer
import com.tencent.mmkv.MMKV
import java.util.*
import kotlinx.serialization.SerializationException
import kotlinx.serialization.UseSerializers
import kotlinx.serialization.builtins.ListSerializer

object ProfileStore {
    private const val IMPORTED_KEY = "imported"
    private const val PROFILE_ORDER_KEY = "profile_order"

    private val mmkv by lazy { MMKV.mmkvWithID("profiles", MMKV.MULTI_PROCESS_MODE) }

    // Profile metadata is read on every active-profile lookup (start, reload, notification, preview);
    // the serialized list only changes through [saveImported], so decode it once and keep the
    // immutable snapshot in step with the write. The backup restore writes through the same method.
    private var importedCache: List<Imported>? = null
    private var orderCache: List<UUID>? = null

    @Synchronized
    fun saveImported(list: List<Imported>) {
        val jsonString = PersistedJson.encodeToString(ListSerializer(Imported.serializer()), list)
        mmkv.encode(IMPORTED_KEY, jsonString)
        importedCache = list.toList()
    }

    @Synchronized
    fun loadImported(): List<Imported> {
        importedCache?.let {
            return it
        }
        val jsonString = mmkv.decodeString(IMPORTED_KEY)
        if (jsonString == null) {
            importedCache = emptyList()
            return importedCache.orEmpty()
        }
        val decoded =
            try {
                PersistedJson.decodeFromString(ListSerializer(Imported.serializer()), jsonString)
            } catch (error: SerializationException) {
                emptyList()
            } catch (error: IllegalArgumentException) {
                emptyList()
            }
        importedCache = decoded
        return decoded
    }

    @Synchronized
    fun saveProfileOrder(order: List<UUID>) {
        val jsonString = PersistedJson.encodeToString(ListSerializer(UUIDSerializer()), order)
        mmkv.encode(PROFILE_ORDER_KEY, jsonString)
        orderCache = order.toList()
    }

    /** Drops the persisted lists and their decoded cache together; used by backup restore. */
    @Synchronized
    fun clear() {
        mmkv.clearAll()
        importedCache = emptyList()
        orderCache = emptyList()
    }

    @Synchronized
    fun loadProfileOrder(): List<UUID> {
        orderCache?.let {
            return it
        }
        val jsonString = mmkv.decodeString(PROFILE_ORDER_KEY)
        if (jsonString == null) {
            orderCache = emptyList()
            return orderCache.orEmpty()
        }
        val decoded =
            try {
                PersistedJson.decodeFromString(ListSerializer(UUIDSerializer()), jsonString)
            } catch (error: SerializationException) {
                emptyList()
            } catch (error: IllegalArgumentException) {
                emptyList()
            }
        orderCache = decoded
        return decoded
    }
}
