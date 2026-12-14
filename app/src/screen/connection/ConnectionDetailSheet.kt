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

package com.github.yumeyucca.yumebox.screen.connection

import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberUpdatedState
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ConnectionInfo
import com.github.yumeyucca.yumebox.feature.meta.presentation.component.ConnectionDetailContent
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.ConnectionDetailViewModel
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import org.koin.androidx.compose.koinViewModel

/**
 * One connection's details as a partially-expanded sheet over the connection list: the sheet opens at the medium detent
 * and can be dragged up to large, and polls the connection while it is visible. The tapped row is handed in as the
 * first snapshot so the sheet never opens empty.
 */
@Composable
internal fun ConnectionDetailSheet(
    show: Boolean,
    connection: ConnectionInfo?,
    canInterrupt: Boolean,
    onDismiss: () -> Unit,
    onDismissFinished: () -> Unit,
) {
    val viewModel = koinViewModel<ConnectionDetailViewModel>()
    val state by viewModel.uiState.collectAsState()
    val currentCanInterrupt by rememberUpdatedState(canInterrupt)
    val currentOnDismiss by rememberUpdatedState(onDismiss)

    LaunchedEffect(show, connection?.id) {
        if (show && connection != null) {
            viewModel.start(connection.id, currentCanInterrupt, connection)
        }
    }
    LaunchedEffect(Unit) { viewModel.effect.collect { currentOnDismiss() } }
    DisposableEffect(viewModel) { onDispose { viewModel.stop() } }

    PagerFormSheet(
        show = show,
        title = YumeTxt.Connection.Detail.Title,
        onDismiss = onDismiss,
        onConfirm = null,
        onDismissFinished = {
            viewModel.stop()
            onDismissFinished()
        },
        partiallyExpanded = true,
    ) {
        val staged = connection ?: return@PagerFormSheet
        val info = state.info?.takeIf { it.id == staged.id } ?: staged
        val canStillInterrupt =
            if (state.info?.id == staged.id) state.canInterrupt else currentCanInterrupt
        ConnectionDetailContent(
            connectionInfo = info,
            canInterrupt = canStillInterrupt,
            isInterrupting = state.isInterrupting,
            onInterrupt = viewModel::interrupt,
        )
    }
}
