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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.DpSize
import androidx.compose.ui.unit.dp
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
import io.github.neoruaa.glasmio.ui.GlasmioSheetValue
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState

/**
 * [partiallyExpanded] opens at the medium detent so the sheet can be dragged up to large, the standard presentation
 * from the component demo's sheet page; pass false only for a short panel that should size to its content. A
 * content-sized form waits to be measured before it presents and keeps animating its height afterwards, so forms keep
 * the default. [endActions] add trailing header actions before the confirm check. [tabs] sit under the top bar, as the
 * home editor's segmented control does, so they stay pinned while the body scrolls. [confirmEnabled] keeps the confirm
 * check visible but disabled instead of removing it, so an unmet form condition never makes the header action
 * disappear. [busyContent] replaces the visible body without changing the measured size of the form underneath;
 * [busyCompact] shrinks the sheet to its progress panel and restores the selected detent when editing resumes.
 */
@Composable
internal fun PagerFormSheet(
    show: Boolean,
    title: String,
    onDismiss: () -> Unit,
    onConfirm: (() -> Unit)?,
    onDismissFinished: (() -> Unit)? = null,
    confirmEnabled: Boolean = true,
    busy: Boolean = false,
    partiallyExpanded: Boolean = true,
    sheetState: GlasmioSheetState? = null,
    busyContent: (@Composable () -> Unit)? = null,
    busyCompact: Boolean = false,
    endActions: (@Composable () -> Unit)? = null,
    tabs: (@Composable () -> Unit)? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    // Keep the state alive until Hidden; recreating it on dismissal can strand the dialog scrim.
    val currentBusy by rememberUpdatedState(busy)
    val currentShow by rememberUpdatedState(show)
    val state =
        sheetState?.takeIf { it.skipPartiallyExpanded == !partiallyExpanded }
            ?: rememberGlasmioSheetState(skipPartiallyExpanded = !partiallyExpanded) { value ->
                value != GlasmioSheetValue.Hidden || !currentBusy || !currentShow
            }
    AppBottomSheet(
        show = show,
        title = title,
        sheetState = state,
        onDismissRequest = onDismiss,
        onDismissFinished = onDismissFinished,
        dismissible = !busy,
        // AppBottomSheet falls back to its own spinner when no custom busy content is supplied; hiding the
        // body without one would leave a dismissible=false sheet with no visible progress and no header actions.
        busy = busy,
        busyContent = busyContent,
        busyCompact = busyCompact,
        startAction = { AppBottomSheetCloseAction(onClick = onDismiss, enabled = !busy) },
        endAction = {
            endActions?.invoke()
            if (onConfirm != null) {
                AppBottomSheetConfirmAction(onClick = onConfirm, enabled = confirmEnabled && !busy)
            }
        },
        tabs = tabs,
        insideMargin = DpSize.Zero,
    ) {
        Column(
            modifier = Modifier.fillMaxWidth().padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
            content = content,
        )
    }
}

@Composable
internal fun FormSheetSection(title: String, content: @Composable ColumnScope.() -> Unit) {
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        AppText(
            text = title,
            style = GlasmioTheme.textStyles.subheadline.copy(fontWeight = FontWeight.Normal),
            color = GlasmioTheme.colors.secondaryContent,
            modifier = Modifier.padding(top = 12.dp, start = 16.dp, end = 16.dp).semantics { heading() },
        )
        GlasmioGroupedList(content = content)
    }
}

@Composable
internal fun FormSheetEntry(title: String, icon: ImageVector, onClick: () -> Unit) {
    GlasmioListRow(
        title = title,
        leading = { AppIcon(icon, null, modifier = Modifier.size(22.dp), tint = GlasmioTheme.colors.accent) },
        onClick = onClick,
        showDisclosure = false,
    )
}
