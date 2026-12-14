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

package com.github.yumeyucca.yumebox.runtime.service.config

import com.tencent.mmkv.MMKV
import java.util.*
import timber.log.Timber

/**
 * The service-owned slice of persisted state: the active profile id.
 *
 * Every setting lives in `network_settings` and is read through `data.store.NetworkSettingsStore`. Keys that older
 * builds stored under their pre-rename names in the `service` store are copied once at startup by
 * [ServiceStoreMigration].
 */
class ServiceStore {
    private val service = MMKV.mmkvWithID("service", MMKV.MULTI_PROCESS_MODE)

    var activeProfile: UUID?
        get() {
            val raw = service.decodeString("active_profile").orEmpty()
            if (raw.isBlank()) return null
            return runCatching { UUID.fromString(raw) }
                .onFailure { error ->
                    Timber.w(error, "Ignoring corrupt active profile id")
                    service.encode("active_profile", "")
                }
                .getOrNull()
        }
        set(value) {
            service.encode("active_profile", value?.toString() ?: "")
        }
}
