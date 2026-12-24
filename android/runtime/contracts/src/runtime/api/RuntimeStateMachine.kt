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

package com.github.yumeyucca.yumebox.runtime.api

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update

/**
 * The only writer of [RuntimeState].
 *
 * The coordinator still decides which transition to request; this class owns the invariants that used to be duplicated
 * at every publish site: a real-slot transition keeps the latest preview slot and bumps [RuntimeState.generation], and
 * a preview transition is a no-op when the slot did not change.
 */
class RuntimeStateMachine(initial: RuntimeState = RuntimeState()) {
    private val mutable = MutableStateFlow(initial)
    val state: StateFlow<RuntimeState> = mutable.asStateFlow()

    /** Publish a full real-slot state; the preview slot always comes from the latest emission. */
    fun publish(next: RuntimeState) {
        mutable.update { current -> next.copy(preview = current.preview, generation = current.generation + 1) }
    }

    fun publishPreview(preview: CoreSlot?) {
        mutable.update { current ->
            if (current.preview == preview) current
            else current.copy(preview = preview, generation = current.generation + 1)
        }
    }
}
