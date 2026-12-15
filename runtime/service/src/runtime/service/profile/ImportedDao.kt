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

class ImportedDao(private val store: ProfileStore) {
    fun queryByUUID(uuid: UUID): Imported? = synchronized(store) { store.loadImported().find { it.uuid == uuid } }

    fun insert(imported: Imported): Long =
        synchronized(store) {
            val list = store.loadImported().toMutableList()
            list.add(imported)
            store.saveImported(list)
            1L
        }

    fun update(imported: Imported) =
        synchronized(store) {
            val list = store.loadImported().toMutableList()
            val index = list.indexOfFirst { it.uuid == imported.uuid }
            if (index >= 0) {
                list[index] = imported
                store.saveImported(list)
            }
        }

    fun remove(uuid: UUID) =
        synchronized(store) {
            val list = store.loadImported().toMutableList()
            list.removeAll { it.uuid == uuid }
            store.saveImported(list)
        }

    fun exists(uuid: UUID): Boolean = synchronized(store) { store.loadImported().any { it.uuid == uuid } }

    fun queryAllUUIDs(): List<UUID> = synchronized(store) { store.loadImported().map { it.uuid } }

    fun queryAll(): List<Imported> = synchronized(store) { store.loadImported() }
}
