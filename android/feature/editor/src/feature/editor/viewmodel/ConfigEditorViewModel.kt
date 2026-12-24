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

@file:Suppress("UnusedSymbol", "FunctionName")

package com.github.yumeyucca.yumebox.feature.editor.viewmodel

import com.github.yumeyucca.yumebox.presentation.base.ContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

class ConfigEditorViewModel : ContractStateViewModel<EditorSession, Unit>(EditorSession()) {

    fun loadConfig(configId: String, configType: ConfigType, initialContent: String) {
        _uiState.value =
            EditorSession(
                configId = configId,
                configType = configType,
                savedContent = initialContent,
                draftContent = initialContent,
                isDirty = false,
                error = null,
            )
    }

    fun updateDraft(content: String) {
        _uiState.value =
            _uiState.value.let { session ->
                session.copy(draftContent = content, isDirty = content != session.savedContent)
            }
    }

    fun markPersisted(content: String) {
        _uiState.value =
            _uiState.value.copy(
                savedContent = content,
                draftContent = content,
                isDirty = false,
                error = null,
            )
    }

    fun setError(message: String?) {
        _uiState.value = _uiState.value.copy(error = message)
    }

    fun discardDraft() {
        _uiState.value =
            _uiState.value.let { session ->
                session.copy(draftContent = session.savedContent, isDirty = false, error = null)
            }
    }

    fun formatContent(content: String): String = content.trimIndent()
}

data class EditorSession(
    val configId: String? = null,
    val configType: ConfigType? = null,
    val savedContent: String = "",
    val draftContent: String = "",
    val isDirty: Boolean = false,
    override val error: String? = null,
    override val isLoading: Boolean = false,
    override val message: String? = null,
) : LoadableState<EditorSession> {
    override fun withLoading(loading: Boolean): EditorSession = copy(isLoading = loading)

    override fun withError(error: String?): EditorSession = copy(error = error)

    override fun withMessage(message: String?): EditorSession = copy(message = message)
}

enum class ConfigType {
    Override,
    Profile,
}
