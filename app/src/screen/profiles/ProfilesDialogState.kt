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

package com.github.yumeyucca.yumebox.screen.profiles

import androidx.compose.runtime.*
import com.github.yumeyucca.yumebox.runtime.api.Profile

@Stable
internal class ProfilesDialogState {
    var showAdd by mutableStateOf(false)

    /**
     * Which section the add sheet opens on. The sheet still offers its own switch while the form is editable, but the
     * add action belongs to the page tab it was invoked from: an override starts on the overrides page and a
     * subscription on the subscriptions page. The value outlives [showAdd] so the sheet keeps rendering the same
     * form while it exits.
     */
    var addSection by mutableStateOf(ConfigTab.Subscription)
        private set

    fun openAdd(importUrl: String? = null, section: ConfigTab = ConfigTab.Subscription) {
        addForm.reset()
        // An imported subscription URL only ever belongs to the subscription form.
        addSection = if (importUrl.isNullOrBlank()) section else ConfigTab.Subscription
        if (!importUrl.isNullOrBlank()) {
            addForm.url.value = textValueAtEnd(importUrl)
        }
        showAdd = true
    }

    /**
     * Whether the delete dialog is still on screen. It is kept apart from [deleteTarget] because the dialog must keep
     * rendering the profile while it animates out: this flag flips first, the payload is cleared once the exit
     * animation has finished.
     */
    var showDelete by mutableStateOf(false)

    var deleteTarget by mutableStateOf<Profile?>(null)

    /**
     * The profile the edit sheet is showing, and whether that sheet is still on screen. The payload outlives [showEdit]
     * so the sheet keeps rendering its fields while it animates out; [editSession] changes on every open so reopening a
     * profile starts a fresh draft instead of resurrecting the previous edits.
     */
    var editTarget by mutableStateOf<Profile?>(null)

    var showEdit by mutableStateOf(false)

    var editSession by mutableStateOf(0)

    fun openEdit(profile: Profile) {
        editTarget = profile
        editSession++
        showEdit = true
    }

    /**
     * The add form, owned here rather than inside the sheet: it outlives the sheet's exit animation, and keeping it in
     * one place means reopening the sheet cannot resurrect a half-typed draft. Whether an import is running lives in
     * [ProfilesViewModel.downloadProgress], not here.
     */
    val addForm = ProfileAddFormState()
}

@Composable internal fun rememberProfilesDialogState(): ProfilesDialogState = remember { ProfilesDialogState() }
