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
import com.tencent.mmkv.MMKV
import java.security.MessageDigest
import kotlinx.serialization.SerializationException
import kotlinx.serialization.encodeToString
import timber.log.Timber

/**
 * Persisted handle to the decoupled root core daemon. Unlike the tracked VPN child core, the root daemon outlives the
 * app process, so its `{pid, secret, mode}` must survive process death for a fresh start to detect and reattach over
 * the REST socket — held in the multi-process `root_tun_state` MMKV (pre-created by StatusProvider). The app is the
 * single writer; the daemon never touches it.
 */
class RootDaemonState(private val mmkv: MMKV) {
    private val KEY_PID = "root_daemon_pid"
    private val KEY_SECRET = "root_daemon_secret"
    private val KEY_MODE = "root_daemon_mode"
    private val KEY_CONTROLLER_HTTP = "root_daemon_controller_http"
    private val KEY_CONTROLLER_SOCK = "root_daemon_controller_sock"
    private val KEY_USE_HTTP = "root_daemon_use_http"
    private val KEY_START_TIME_TICKS = "root_daemon_start_time_ticks"
    private val KEY_LAUNCHED_AT = "root_daemon_launched_at"
    private val KEY_FILE_PROVIDERS = "root_daemon_file_providers"
    private val KEY_PASSTHROUGH = "root_daemon_passthrough"
    private val KEY_PROFILE_UUID = "root_daemon_profile_uuid"
    private val KEY_CONFIG_DIGEST = "root_daemon_config_digest"

    /** [mode] is the launch `--mode` value: "tun" or "ebpf". */
    data class Record(
        val pid: Int,
        val secret: String,
        val mode: String,
        val startTimeTicks: Long = 0L,
        /** Wall-clock launch time, so a reattached session keeps its real uptime. */
        val launchedAt: Long = 0L,
        val controllerHttp: String = "",
        val useHttp: Boolean = controllerHttp.isNotEmpty(),
        val controllerSock: String = "",
        val passthrough: Boolean = false,
        val profileUuid: String? = null,
        val configDigest: String? = null,
    )

    internal fun saveFileProviders(paths: Map<String, String>) {
        if (paths.isEmpty()) mmkv.removeValueForKey(KEY_FILE_PROVIDERS)
        else mmkv.encode(KEY_FILE_PROVIDERS, PersistedJson.encodeToString(paths))
    }

    internal fun loadFileProviders(): Map<String, String> {
        val encoded = mmkv.decodeString(KEY_FILE_PROVIDERS) ?: return emptyMap()
        return try {
            PersistedJson.decodeFromString<Map<String, String>>(encoded)
        } catch (error: SerializationException) {
            Timber.w(error, "Cannot restore root daemon provider paths")
            emptyMap()
        }
    }

    fun save(record: Record) {
        mmkv.apply {
            encode(KEY_PID, record.pid)
            encode(KEY_SECRET, record.secret)
            encode(KEY_MODE, record.mode)
            encode(KEY_CONTROLLER_HTTP, record.controllerHttp)
            encode(KEY_CONTROLLER_SOCK, record.controllerSock)
            encode(KEY_USE_HTTP, record.useHttp)
            encode(KEY_START_TIME_TICKS, record.startTimeTicks)
            encode(KEY_LAUNCHED_AT, record.launchedAt)
            encode(KEY_PASSTHROUGH, record.passthrough)
            encode(KEY_PROFILE_UUID, record.profileUuid)
            encode(KEY_CONFIG_DIGEST, record.configDigest)
        }
    }

    fun load(): Record? {
        val mmkv = mmkv
        val pid = mmkv.decodeInt(KEY_PID, 0).takeIf { it > 0 } ?: return null
        val mode =
            mmkv.decodeString(KEY_MODE).orEmpty().ifEmpty {
                return null
            }
        val controllerHttp = mmkv.decodeString(KEY_CONTROLLER_HTTP).orEmpty()
        return Record(
            pid = pid,
            secret = mmkv.decodeString(KEY_SECRET).orEmpty(),
            mode = mode,
            startTimeTicks = mmkv.decodeLong(KEY_START_TIME_TICKS, 0L),
            launchedAt = mmkv.decodeLong(KEY_LAUNCHED_AT, 0L),
            controllerHttp = controllerHttp,
            useHttp = mmkv.decodeBool(KEY_USE_HTTP, controllerHttp.isNotEmpty()),
            controllerSock = mmkv.decodeString(KEY_CONTROLLER_SOCK).orEmpty(),
            passthrough = mmkv.decodeBool(KEY_PASSTHROUGH, false),
            profileUuid = mmkv.decodeString(KEY_PROFILE_UUID),
            configDigest = mmkv.decodeString(KEY_CONFIG_DIGEST),
        )
    }

    fun clear() {
        mmkv.apply {
            removeValueForKey(KEY_PID)
            removeValueForKey(KEY_SECRET)
            removeValueForKey(KEY_MODE)
            removeValueForKey(KEY_CONTROLLER_HTTP)
            removeValueForKey(KEY_CONTROLLER_SOCK)
            removeValueForKey(KEY_USE_HTTP)
            removeValueForKey(KEY_START_TIME_TICKS)
            removeValueForKey(KEY_LAUNCHED_AT)
            removeValueForKey(KEY_FILE_PROVIDERS)
            removeValueForKey(KEY_PASSTHROUGH)
            removeValueForKey(KEY_PROFILE_UUID)
            removeValueForKey(KEY_CONFIG_DIGEST)
            removeValueForKey("root_bridge_pid")
            removeValueForKey("root_bridge_start_time_ticks")
            removeValueForKey("root_ebpf_cgroup_path")
        }
    }

    companion object {
        internal fun configDigest(bytes: ByteArray): String =
            MessageDigest.getInstance("SHA-256").digest(bytes).toHexString()
    }
}
