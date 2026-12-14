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

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.feature.override.presentation.screen

import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.platform.LocalContext
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.OverrideConfig
import com.github.yumeyucca.yumebox.feature.override.presentation.viewmodel.OverrideConfigViewModel
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.util.toast
import io.github.neoruaa.glasmio.glass.GlasmioMenuAnchorState
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.rememberReorderableLazyListState

@Stable
class OverrideListMenuState {
    internal var target by mutableStateOf<OverrideActionTarget?>(null)
    val isOpen: Boolean
        get() = target != null
}

@Composable
fun OverrideList(
    listState: LazyListState,
    innerPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
    menu: OverrideListMenuState,
    viewModel: OverrideConfigViewModel,
    onOpenCodeEditor: (OverrideConfig) -> Unit,
    header: LazyListScope.() -> Unit = {},
) {
    val uiState by viewModel.uiState.collectAsState()
    val builtInConfigs = uiState.builtInConfigs
    val userConfigs = uiState.userConfigs
    val usageCountMap = uiState.usageCountMap

    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var renameTarget by remember { mutableStateOf<OverrideConfig?>(null) }
    var deleteTarget by remember { mutableStateOf<OverrideConfig?>(null) }
    var showDelete by remember { mutableStateOf(false) }
    var exportTargetConfig by remember { mutableStateOf<OverrideConfig?>(null) }

    // Resolve by key: headings and built-ins never participate in the user's drag order.
    val reorderState =
        rememberReorderableLazyListState(listState) { from, to ->
            val current = uiState.userConfigs
            val source = current.indexOfFirst { it.id == from.key }
            val destination = current.indexOfFirst { it.id == to.key }
            if (source >= 0 && destination >= 0) viewModel.reorderUserConfigs(source, destination)
        }

    val exportConfigLauncher =
        rememberLauncherForActivityResult(contract = ActivityResultContracts.CreateDocument("text/plain")) { uri ->
            val targetConfig = exportTargetConfig
            exportTargetConfig = null
            if (uri == null || targetConfig == null) {
                return@rememberLauncherForActivityResult
            }

            scope.launch {
                runCatching {
                    withContext(Dispatchers.IO) {
                        context.contentResolver.openOutputStream(uri)?.use { output ->
                            output.write(targetConfig.content.toByteArray())
                            output.flush()
                        } ?: error(YumeTxt.Util.Error.UnknownError)
                    }
                }
                    .onSuccess { context.toast(YumeTxt.Override.Export.Success.format(targetConfig.name)) }
                    .onFailure { error ->
                        if (error is CancellationException) throw error
                        val reason = error.message ?: YumeTxt.Util.Error.UnknownError
                        context.toast(YumeTxt.Override.Export.Failed.format(reason), Toast.LENGTH_LONG)
                    }
            }
        }

    fun openActionsMenu(config: OverrideConfig, isBuiltIn: Boolean, anchor: GlasmioMenuAnchorState, bounds: Rect) {
        if (menu.isOpen) return
        menu.target =
            OverrideActionTarget(anchor, bounds, isBuiltIn) { action ->
                val current = viewModel.getConfigById(config.id) ?: return@OverrideActionTarget
                when (action) {
                    OverrideAction.Edit -> onOpenCodeEditor(current)
                    OverrideAction.Rename -> renameTarget = current
                    OverrideAction.Export -> {
                        exportTargetConfig = current
                        exportConfigLauncher.launch("${current.name}.${current.contentType.extension}")
                    }
                    OverrideAction.Delete -> {
                        deleteTarget = current
                        showDelete = true
                    }
                }
            }
    }

    ScreenLazyColumn(scrollBehavior = scrollBehavior, innerPadding = innerPadding, lazyListState = listState) {
        header()
        if (userConfigs.isNotEmpty()) {
            item(key = "__override_user__") { Title(YumeTxt.Override.Section.User) }
            items(userConfigs, key = { it.id }, contentType = { "override-user" }) { config ->
                ReorderableItem(state = reorderState, key = config.id) { isDragging ->
                    OverrideConfigCard(
                        config = config,
                        isInUse = (usageCountMap[config.id] ?: 0) > 0,
                        isDragging = isDragging,
                        onActionsClick = { anchor, bounds -> openActionsMenu(config, false, anchor, bounds) },
                        modifier = Modifier.longPressDraggableHandle(),
                    )
                }
            }
        }
        if (builtInConfigs.isNotEmpty()) {
            item(key = "__override_builtin__") { Title(YumeTxt.Override.Section.BuiltIn) }
            items(builtInConfigs, key = { it.id }, contentType = { "override-builtin" }) { config ->
                OverrideConfigCard(
                    config = config,
                    isInUse = (usageCountMap[config.id] ?: 0) > 0,
                    onActionsClick = { anchor, bounds -> openActionsMenu(config, true, anchor, bounds) },
                )
            }
        }
    }
    RenameConfigDialog(
        show = renameTarget != null,
        config = renameTarget,
        onConfirm = { name ->
            renameTarget?.let { viewModel.renameConfig(it.id, name) }
            renameTarget = null
        },
        onDismiss = { renameTarget = null },
    )
    deleteTarget?.let { config ->
        DeleteConfigDialog(
            show = showDelete,
            name = config.name,
            inUse = (usageCountMap[config.id] ?: 0) > 0,
            onConfirm = {
                if (showDelete) {
                    showDelete = false
                    viewModel.deleteConfig(config.id)
                }
            },
            onDismiss = { showDelete = false },
            onDismissFinished = { deleteTarget = null },
        )
    }
}
