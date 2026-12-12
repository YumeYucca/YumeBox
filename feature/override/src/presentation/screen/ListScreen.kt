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
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.compose.LifecycleResumeEffect
import com.github.yumeyucca.yumebox.common.util.toast
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.OverrideConfig
import com.github.yumeyucca.yumebox.feature.override.presentation.viewmodel.OverrideConfigViewModel
import com.github.yumeyucca.yumebox.presentation.component.*
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.rememberReorderableLazyListState

@Stable
class OverrideListMenuState {
    internal var target by mutableStateOf<OverrideActionTarget?>(null)
}

@Composable
fun BoxScope.OverrideListMenu(state: OverrideListMenuState) {
    OverrideConfigActionsMenu(show = state.target != null, onDismiss = { state.target = null }, target = state.target)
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
    val builtInConfigs by viewModel.builtInConfigs.collectAsState()
    val userConfigs by viewModel.userConfigs.collectAsState()
    val usageCountMap by viewModel.usageCountMap.collectAsState()
    val pendingRevealConfigId by viewModel.pendingRevealConfigId.collectAsState()

    val context = LocalContext.current
    var renameTarget by remember { mutableStateOf<OverrideConfig?>(null) }
    var exportTargetConfig by remember { mutableStateOf<OverrideConfig?>(null) }

    val builtInItems = remember(builtInConfigs, usageCountMap) { builtInConfigs.toListItems(usageCountMap) }
    val userItems = remember(userConfigs, usageCountMap) { userConfigs.toListItems(usageCountMap) }
    // Resolve by key: headings and built-ins never participate in the user's drag order.
    val reorderState =
        rememberReorderableLazyListState(listState) { from, to ->
            val current = viewModel.userConfigs.value
            val source = current.indexOfFirst { it.id == from.key }
            val destination = current.indexOfFirst { it.id == to.key }
            if (source >= 0 && destination >= 0) viewModel.reorderUserConfigs(source, destination)
        }

    val exportConfigLauncher =
        rememberLauncherForActivityResult(contract = ActivityResultContracts.CreateDocument("text/plain")) { uri ->
            val targetConfig = exportTargetConfig
            if (uri == null || targetConfig == null) {
                exportTargetConfig = null
                return@rememberLauncherForActivityResult
            }

            runCatching {
                context.contentResolver.openOutputStream(uri)?.use { output ->
                    output.write(targetConfig.content.toByteArray())
                    output.flush()
                } ?: error(YumeTxt.Util.Error.UnknownError)
            }
                .onSuccess { context.toast(YumeTxt.Override.Export.Success.format(targetConfig.name)) }
                .onFailure { error ->
                    val reason = error.message ?: YumeTxt.Util.Error.UnknownError
                    context.toast(YumeTxt.Override.Export.Failed.format(reason), Toast.LENGTH_LONG)
                }

            exportTargetConfig = null
        }

    val exportConfig: (OverrideConfig) -> Unit = { config ->
        exportTargetConfig = config
        exportConfigLauncher.launch("${config.name}.${config.contentType.extension}")
    }

    fun openActionsMenu(item: OverrideConfigListItem, isBuiltIn: Boolean, anchor: AppPopupAnchor) {
        val config = item.config
        menu.target =
            OverrideActionTarget(
                anchor = anchor,
                isBuiltIn = isBuiltIn,
                isInUse = item.isInUse,
                onEdit = { onOpenCodeEditor(config) },
                onRename = { renameTarget = config },
                onExport = { exportConfig(config) },
                onDelete = if (isBuiltIn) null else ({ viewModel.deleteConfig(config.id) }),
            )
    }

    // Configs can be edited elsewhere (routing presets, the code editor), so the counts and the
    // rule-usage map are re-read whenever this list comes back to the foreground.
    LifecycleResumeEffect(viewModel) {
        viewModel.refresh()
        onPauseOrDispose {}
    }

    // The user section starts with one heading. Wait for the saved item before consuming the reveal.
    LaunchedEffect(pendingRevealConfigId, userItems) {
        val id = pendingRevealConfigId ?: return@LaunchedEffect
        val index = userItems.indexOfFirst { it.config.id == id }
        if (index < 0) return@LaunchedEffect
        listState.animateScrollToItem(if (index == 0) 0 else index + 1)
        viewModel.consumePendingRevealConfig(id)
    }

    ScreenLazyColumn(scrollBehavior = scrollBehavior, innerPadding = innerPadding, lazyListState = listState) {
        header()
        if (userItems.isNotEmpty()) {
            item(key = "__override_user__") { Title(YumeTxt.Override.Section.User) }
            items(userItems, key = { it.config.id }, contentType = { "override-user" }) { item ->
                val anchor = rememberAppPopupAnchor()
                ReorderableItem(state = reorderState, key = item.config.id) { isDragging ->
                    OverrideCardSlot(
                        item = item,
                        isBuiltIn = false,
                        isDragging = isDragging,
                        actionsMenuAnchor = anchor,
                        onActionsClick = { openActionsMenu(item, false, anchor) },
                        modifier = Modifier.longPressDraggableHandle(),
                    )
                }
            }
        }
        if (builtInItems.isNotEmpty()) {
            item(key = "__override_builtin__") { Title(YumeTxt.Override.Section.BuiltIn) }
            items(builtInItems, key = { it.config.id }, contentType = { "override-builtin" }) { item ->
                val anchor = rememberAppPopupAnchor()
                OverrideCardSlot(
                    item = item,
                    isBuiltIn = true,
                    isDragging = false,
                    actionsMenuAnchor = anchor,
                    onActionsClick = { openActionsMenu(item, true, anchor) },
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
}

@Composable
private fun OverrideCardSlot(
    item: OverrideConfigListItem,
    isBuiltIn: Boolean,
    isDragging: Boolean,
    actionsMenuAnchor: AppPopupAnchor,
    onActionsClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    OverrideConfigCard(
        config = item.config,
        isDragging = isDragging,
        isInUse = item.isInUse,
        isBuiltIn = isBuiltIn,
        actionsMenuAnchor = actionsMenuAnchor,
        onActionsClick = onActionsClick,
        modifier = modifier,
    )
}

private data class OverrideConfigListItem(
    val config: OverrideConfig,
    val isInUse: Boolean,
)

private fun List<OverrideConfig>.toListItems(usageCountMap: Map<String, Int>): List<OverrideConfigListItem> =
    map { config ->
        OverrideConfigListItem(
            config = config,
            isInUse = (usageCountMap[config.id] ?: 0) > 0,
        )
    }
