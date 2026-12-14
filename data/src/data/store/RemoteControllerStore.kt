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

@file:Suppress("RemoveExplicitTypeArguments")

package com.github.yumeyucca.yumebox.data.store

import com.github.yumeyucca.yumebox.core.model.RemoteBackend
import com.github.yumeyucca.yumebox.runtime.api.PausedLocalRuntime
import com.tencent.mmkv.MMKV
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import timber.log.Timber

/**
 * Persists external-controller mode state: whether the app should act as a pure remote controller, the list of saved
 * backends, and which backend is active.
 *
 * Stored in its own MMKV file (`remote_controller`) using [MMKV.MULTI_PROCESS_MODE] so both the UI and service
 * processes observe the same configuration.
 *
 * [controllerEnabled] is the user preference. The app only takes over as a remote controller when [isActive] is true
 * (preference on, backend selected, and the backend is currently attached).
 */
class RemoteControllerStore(externalMmkv: MMKV) : MMKVPreference(externalMmkv = externalMmkv) {
    private val backendCodec = RemoteBackendStorageCodec()

    /**
     * Master switch — when on (and an active backend exists) the app *wants* remote-controller mode. Takeover still
     * requires a reachable backend; see [isActive].
     */
    val controllerEnabled by boolFlow(false)

    /**
     * True only while the session is actually attached to a reachable remote backend. Service processes read this via
     * [isActive] so they do not skip local start when the preference is on but the controller is down.
     */
    val controllerAttached by boolFlow(false)

    val pausedLocalOwner by strFlow("")
    val pausedLocalMode by strFlow("")

    /** All saved backends. Secrets are encrypted at this persistence boundary. */
    val backends by
        jsonListFlow(
            default = emptyList<RemoteBackend>(),
            decode = { str -> backendCodec.decode(this, str) },
            encode = { value -> backendCodec.encode(this, value) },
        )

    init {
        val persisted = mmkv.decodeString("backends").orEmpty()
        if (Regex("\"secret\"\\s*:\\s*\"").containsMatchIn(persisted)) {
            // Rewrite once to encrypt legacy plaintext. A Keystore failure must not make the app
            // unstartable; the next write retries the migration.
            runCatching { backends.set(backends.value) }
                .onFailure { error -> Timber.w(error, "Remote controller secret migration failed") }
        }
    }

    /** Id of the currently active backend, or blank if none selected. */
    val activeBackendId by strFlow("")

    /** Convenience: resolve the active [RemoteBackend], or null if unset / missing. */
    fun activeBackend(): RemoteBackend? {
        val id = activeBackendId.value
        if (id.isBlank()) return null
        return backends.value.firstOrNull { it.id == id }
    }

    /** Preference is on and a backend is selected — does not mean we have taken over. */
    fun isWanted(): Boolean = controllerEnabled.value && activeBackend() != null

    /** Currently attached to a reachable remote controller. */
    fun isActive(): Boolean = isWanted() && controllerAttached.value

    fun rememberPausedLocal(
        ownerName: String,
        modeName: String,
    ) {
        // A process killed between the two writes can leave one half behind; replace that partial
        // record instead of letting it block every later resume.
        if (pausedLocalOwner.value.isNotBlank() && pausedLocalMode.value.isNotBlank()) return
        pausedLocalOwner.set(ownerName)
        pausedLocalMode.set(modeName)
    }

    fun takePausedLocal(): PausedLocalRuntime? {
        val ownerName = pausedLocalOwner.value
        val modeName = pausedLocalMode.value
        if (ownerName.isBlank() && modeName.isBlank()) return null
        pausedLocalOwner.set("")
        pausedLocalMode.set("")
        // A partial record cannot name a resumable owner; consume it so it cannot poison later
        // takeover attempts.
        if (ownerName.isBlank() || modeName.isBlank()) return null
        return PausedLocalRuntime(ownerName = ownerName, modeName = modeName)
    }

    companion object {
        const val MMKV_ID = "remote_controller"

        /**
         * The process-wide instance: the UI writes the same store the services read, so the cached `StateFlow`s cannot
         * drift. See [NetworkSettingsStore.shared].
         */
        val shared: RemoteControllerStore by lazy { RemoteControllerStore(MMKVProvider().getMMKV(MMKV_ID)) }

        fun isActive(): Boolean = shared.isActive()

        /**
         * [isActive] as a flow, so a caller that only reacts to state changes still notices the remote controller
         * attaching or detaching. Every input of [isActive] is observed; the value re-reads the store so the answer
         * cannot drift from the synchronous check.
         */
        fun observeActive(): Flow<Boolean> =
            combine(
                    shared.controllerEnabled.state,
                    shared.controllerAttached.state,
                    shared.activeBackendId.state,
                    shared.backends.state,
                ) { _, _, _, _ ->
                    shared.isActive()
                }
                .distinctUntilChanged()
    }
}
