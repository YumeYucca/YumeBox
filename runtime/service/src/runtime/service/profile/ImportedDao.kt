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

import java.util.*

object ImportedDao {
    fun queryByUUID(uuid: UUID): Imported? = ProfileStore.loadImported().find { it.uuid == uuid }

    // Mutations are load-modify-save sequences. ProfileService and ProfileProcessor commit from different
    // coroutines, and only one of them holds profileLock, so the whole sequence must be atomic here.
    @Synchronized
    fun insert(imported: Imported): Long {
        val list = ProfileStore.loadImported().toMutableList()
        list.add(imported)
        ProfileStore.saveImported(list)
        return 1L
    }

    @Synchronized
    fun update(imported: Imported) {
        val list = ProfileStore.loadImported().toMutableList()
        val index = list.indexOfFirst { it.uuid == imported.uuid }
        if (index >= 0) {
            list[index] = imported
            ProfileStore.saveImported(list)
        }
    }

    @Synchronized
    fun remove(uuid: UUID) {
        val list = ProfileStore.loadImported().toMutableList()
        list.removeAll { it.uuid == uuid }
        ProfileStore.saveImported(list)
    }

    fun exists(uuid: UUID): Boolean = ProfileStore.loadImported().any { it.uuid == uuid }

    fun queryAllUUIDs(): List<UUID> = ProfileStore.loadImported().map { it.uuid }
}
