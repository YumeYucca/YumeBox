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

@file:Suppress("RedundantSuspendModifier")

package com.github.yumeyucca.yumebox.runtime.service.profile

import android.content.Context
import com.github.yumeyucca.yumebox.runtime.api.FetchObserver
import com.github.yumeyucca.yumebox.runtime.api.Profile
import com.github.yumeyucca.yumebox.runtime.api.ProfileApi
import com.github.yumeyucca.yumebox.runtime.api.ProfileUpdateReport
import com.github.yumeyucca.yumebox.runtime.service.RuntimeStatus
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.util.directoryLastModified
import com.github.yumeyucca.yumebox.runtime.service.util.importedDir
import com.github.yumeyucca.yumebox.runtime.service.util.sendProfileChanged
import java.io.FileNotFoundException
import java.util.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

class ProfileService(
    private val context: Context,
    private val profileStore: ProfileStore,
    private val importedDao: ImportedDao,
    private val store: ServiceStore,
    private val runtimeStatus: RuntimeStatus,
    private val processor: ProfileProcessor,
) : ProfileApi {

    override suspend fun create(
        type: Profile.Type,
        name: String,
        source: String,
        ageSecretKey: String?,
    ): UUID {
        val uuid = generateProfileUUID(importedDao)
        val normalizedName = name.trim().ifBlank { "New Profile" }
        val now = System.currentTimeMillis()

        val imported =
            Imported(
                uuid = uuid,
                name = normalizedName,
                type = type,
                source = source,
                interval = 0,
                upload = 0,
                total = 0,
                download = 0,
                expire = 0,
                createdAt = now,
                ageSecretKey = normalizeAgeSecretKey(ageSecretKey),
            )

        processor.profileLock.withLock { importedDao.insert(imported) }

        return uuid
    }

    override suspend fun clone(uuid: UUID): UUID =
        withContext(Dispatchers.IO) {
            processor.profileLock.withLock {
                cloneLocked(uuid)
            }
        }

    private fun cloneLocked(uuid: UUID): UUID {
        val newUUID = generateProfileUUID(importedDao)

        val imported = importedDao.queryByUUID(uuid) ?: throw FileNotFoundException("profile $uuid not found")

        val now = System.currentTimeMillis()
        val newImported =
            Imported(
                uuid = newUUID,
                name = imported.name,
                type = imported.type,
                source = imported.source,
                interval = imported.interval,
                upload = imported.upload,
                total = imported.total,
                download = imported.download,
                expire = imported.expire,
                createdAt = now,
                ageSecretKey = imported.ageSecretKey,
            )

        val sourceDir = context.importedDir.resolve(uuid.toString())
        val targetDir = context.importedDir.resolve(newUUID.toString())

        if (!sourceDir.exists()) throw FileNotFoundException("profile $uuid not found")

        targetDir.deleteRecursively()
        try {
            check(sourceDir.copyRecursively(targetDir)) { "Failed to clone profile $uuid" }
            importedDao.insert(newImported)
            return newUUID
        } catch (error: Exception) {
            targetDir.deleteRecursively()
            throw error
        }
    }

    override suspend fun patch(
        uuid: UUID,
        name: String,
        source: String,
        interval: Long,
        updateAgeSecretKey: Boolean,
        ageSecretKey: String?,
    ) {
        processor.profileLock.withLock {
            val imported = importedDao.queryByUUID(uuid) ?: throw FileNotFoundException("profile $uuid not found")

            val updated =
                imported.copy(
                    name = name,
                    source = source,
                    interval = interval,
                    ageSecretKey =
                        if (updateAgeSecretKey) {
                            normalizeAgeSecretKey(ageSecretKey)
                        } else {
                            imported.ageSecretKey
                        },
                )

            importedDao.update(updated)
        }
        context.sendProfileChanged(uuid, affectsRuntime = store.activeProfile == uuid)
    }

    override suspend fun update(
        uuid: UUID,
        callback: FetchObserver?,
    ): ProfileUpdateReport = processor.update(context, uuid, callback)

    override suspend fun delete(uuid: UUID) {
        processor.delete(context, uuid)
    }

    override suspend fun queryByUUID(uuid: UUID): Profile? = withContext(Dispatchers.IO) { resolveProfile(uuid) }

    override suspend fun queryAll(): List<Profile> =
        withContext(Dispatchers.IO) {
            val imported = importedDao.queryAll()
            val order = profileStore.loadProfileOrder()
            val orderIndex = order.withIndex().associate { it.value to it.index }
            imported.map(::toProfile).sortedBy { orderIndex[it.uuid] ?: Int.MAX_VALUE }
        }

    override suspend fun queryActive(): Profile? =
        withContext(Dispatchers.IO) {
            val active = store.activeProfile ?: return@withContext null
            val imported = importedDao.queryByUUID(active)
            if (imported == null) {
                store.activeProfile = null
                runtimeStatus.currentProfile = null
                return@withContext null
            }
            toProfile(imported)
        }

    override suspend fun setActive(profile: Profile) {
        store.activeProfile = profile.uuid
        runtimeStatus.currentProfile = profile.name
        context.sendProfileChanged(profile.uuid, affectsRuntime = true)
    }

    override suspend fun clearActive(profile: Profile) {
        store.activeProfile = null
        runtimeStatus.currentProfile = null
        context.sendProfileChanged(profile.uuid, affectsRuntime = true)
    }

    override suspend fun reorder(uuids: List<UUID>) {
        val existing = importedDao.queryAllUUIDs()
        val existingSet = existing.toSet()

        val normalized = buildList {
            uuids.forEach { uuid -> if (uuid in existingSet && uuid !in this) add(uuid) }
            existing.forEach { uuid -> if (uuid !in this) add(uuid) }
        }

        profileStore.saveProfileOrder(normalized)
    }

    private fun resolveProfile(uuid: UUID): Profile? = importedDao.queryByUUID(uuid)?.let(::toProfile)

    private fun toProfile(imported: Imported): Profile {
        val active = store.activeProfile
        val name = ProfileNameUtils.resolveDisplayName(imported.name, imported.source)

        return Profile(
            uuid = imported.uuid,
            name = name,
            type = imported.type,
            source = imported.source,
            active = active != null && imported.uuid == active,
            interval = imported.interval,
            upload = imported.upload,
            download = imported.download,
            total = imported.total,
            expire = imported.expire,
            updatedAt = resolveUpdatedAt(imported.uuid),
            hasAgeSecretKey = imported.ageSecretKey != null,
        )
    }

    private fun resolveUpdatedAt(uuid: UUID): Long =
        context.importedDir.resolve(uuid.toString()).directoryLastModified ?: -1

    private fun normalizeAgeSecretKey(value: String?): String? = value?.trim()?.takeIf { it.isNotEmpty() }
}
