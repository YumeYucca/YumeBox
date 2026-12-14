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

import com.github.yumeyucca.yumebox.data.model.TunStack
import com.tencent.mmkv.MMKV
import timber.log.Timber

/**
 * One-time move of the settings older builds persisted under their old names in the `service` store.
 *
 * Runs before Koin and before any runtime service reads a setting. The marker is written only after every key was
 * considered, so an interrupted launch retries the whole (idempotent) copy instead of leaving half of the values
 * behind. A key that already exists under its canonical name is never overwritten: the UI may have changed it since the
 * upgrade.
 */
object ServiceStoreMigration {
    private const val MARKER = "migrations/network_settings_v1"
    private const val SERVICE_ID = "service"
    private const val NETWORK_ID = "network_settings"
    private const val SETTINGS_ID = "settings"

    fun run() {
        val service = MMKV.mmkvWithID(SERVICE_ID, MMKV.MULTI_PROCESS_MODE)
        if (service.decodeBool(MARKER, false)) return
        val network = MMKV.mmkvWithID(NETWORK_ID, MMKV.MULTI_PROCESS_MODE)
        val settings = MMKV.mmkvWithID(SETTINGS_ID, MMKV.MULTI_PROCESS_MODE)

        copyBoolean(service, network, "bypass_private_network", "bypassPrivateNetwork")
        copyBoolean(service, network, "dns_hijacking", "dnsHijack")
        copyBoolean(service, network, "system_proxy", "systemProxy")
        copyBoolean(service, network, "allow_bypass", "allowBypass")
        copyBoolean(service, network, "allow_ipv6", "enableIPv6")
        // The legacy key held the lowercase core spelling; the data store parses enum names exactly.
        if (!network.containsKey("tunStack") && service.containsKey("tun_stack_mode")) {
            service.decodeString("tun_stack_mode")?.let { raw ->
                val canonical = TunStack.entries.firstOrNull { it.name.equals(raw, ignoreCase = true) }?.name
                if (canonical != null) network.encode("tunStack", canonical)
            }
        }
        if (!network.containsKey("accessControlMode") && service.containsKey("access_control_mode")) {
            val raw = service.decodeString("access_control_mode").orEmpty()
            val canonical =
                when (raw) {
                    "AcceptAll",
                    "ALLOW_ALL" -> "ALLOW_ALL"

                    "AcceptSelected",
                    "ALLOW_SPECIFIC" -> "ALLOW_SPECIFIC"

                    "RejectSelected",
                    "DENY_SPECIFIC" -> "DENY_SPECIFIC"

                    else -> null
                }
            if (canonical != null) {
                network.encode("accessControlMode", canonical)
            } else if (raw.isNotBlank()) {
                // Older builds had a deny-all mode the current UI no longer expresses; the store
                // falls back to allow-all rather than writing a value it cannot parse.
                Timber.w("Dropping unsupported legacy access-control mode %s", raw)
            }
        }
        copyStringSet(service, network, "access_control_packages", "accessControlPackages")
        copyBoolean(service, settings, "show_traffic_notification", "showTrafficNotification")

        service.encode(MARKER, true)
    }

    private fun copyBoolean(from: MMKV, to: MMKV, legacyKey: String, key: String) {
        if (to.containsKey(key) || !from.containsKey(legacyKey)) return
        to.encode(key, from.decodeBool(legacyKey, false))
    }

    private fun copyStringSet(from: MMKV, to: MMKV, legacyKey: String, key: String) {
        if (to.containsKey(key) || !from.containsKey(legacyKey)) return
        from.decodeStringSet(legacyKey)?.let { to.encode(key, it) }
    }
}
