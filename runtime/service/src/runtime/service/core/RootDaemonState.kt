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

package com.github.yumeyucca.yumebox.runtime.service.core

import com.github.yumeyucca.yumebox.core.util.PersistedJson
import com.github.yumeyucca.yumebox.data.store.MMKVProvider
import kotlinx.serialization.SerializationException
import kotlinx.serialization.encodeToString
import timber.log.Timber

/**
 * Persisted handle to the decoupled root core daemon. Unlike the tracked VPN child core, the root daemon outlives the
 * app process, so its `{pid, secret, mode}` must survive process death for a fresh start to detect and reattach over
 * the REST socket — held in the multi-process `root_tun_state` MMKV (pre-created by StatusProvider). The app is the
 * single writer; the daemon never touches it.
 */
object RootDaemonState {
    private const val ID = "root_tun_state"
    private const val KEY_PID = "root_daemon_pid"
    private const val KEY_SECRET = "root_daemon_secret"
    private const val KEY_MODE = "root_daemon_mode"
    private const val KEY_START_TIME_TICKS = "root_daemon_start_time_ticks"
    private const val KEY_LAUNCHED_AT = "root_daemon_launched_at"
    private const val KEY_FILE_PROVIDERS = "root_daemon_file_providers"

    /** [mode] is the launch `--mode` value: "tun" or "ebpf". */
    data class Record(
        val pid: Int,
        val secret: String,
        val mode: String,
        val startTimeTicks: Long = 0L,
        /** Wall-clock launch time, so a reattached session keeps its real uptime. */
        val launchedAt: Long = 0L,
    )

    private fun store() = MMKVProvider().getMMKV(ID)

    // Only needed at reattachment, not on every daemon liveness poll. Never persist the compiled config.
    internal fun saveFileProviders(paths: Map<String, String>) {
        if (paths.isEmpty()) store().removeValueForKey(KEY_FILE_PROVIDERS)
        else store().encode(KEY_FILE_PROVIDERS, PersistedJson.encodeToString(paths))
    }

    internal fun loadFileProviders(): Map<String, String> {
        val encoded = store().decodeString(KEY_FILE_PROVIDERS) ?: return emptyMap()
        return try {
            PersistedJson.decodeFromString<Map<String, String>>(encoded)
        } catch (error: SerializationException) {
            Timber.w(error, "Cannot restore root daemon provider paths")
            emptyMap()
        }
    }

    fun save(record: Record) {
        store().apply {
            encode(KEY_PID, record.pid)
            encode(KEY_SECRET, record.secret)
            encode(KEY_MODE, record.mode)
            encode(KEY_START_TIME_TICKS, record.startTimeTicks)
            encode(KEY_LAUNCHED_AT, record.launchedAt)
        }
    }

    fun load(): Record? {
        val mmkv = store()
        val pid = mmkv.decodeInt(KEY_PID, 0).takeIf { it > 0 } ?: return null
        val mode =
            mmkv.decodeString(KEY_MODE).orEmpty().ifEmpty {
                return null
            }
        return Record(
            pid = pid,
            secret = mmkv.decodeString(KEY_SECRET).orEmpty(),
            mode = mode,
            startTimeTicks = mmkv.decodeLong(KEY_START_TIME_TICKS, 0L),
            launchedAt = mmkv.decodeLong(KEY_LAUNCHED_AT, 0L),
        )
    }

    fun clear() {
        store().apply {
            removeValueForKey(KEY_PID)
            removeValueForKey(KEY_SECRET)
            removeValueForKey(KEY_MODE)
            removeValueForKey(KEY_START_TIME_TICKS)
            removeValueForKey(KEY_LAUNCHED_AT)
            removeValueForKey(KEY_FILE_PROVIDERS)
            // Remove state written by versions that launched a separate eBPF bridge.
            removeValueForKey("root_bridge_pid")
            removeValueForKey("root_bridge_start_time_ticks")
            removeValueForKey("root_ebpf_cgroup_path")
        }
    }
}
