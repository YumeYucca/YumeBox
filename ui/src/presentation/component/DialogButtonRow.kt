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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.runtime.Composable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.ui.GlasmioAlertButtonRole
import io.github.neoruaa.glasmio.ui.GlasmioAlertButtonSpec

/** True inside the Glasmio alert content, where the alert owns the action strip. */
internal val LocalGlasmioDialogButtons = staticCompositionLocalOf { false }

/** Glasmio alerts own their action strip; callers pass these instead of rendering [DialogButtonRow]. */
@Composable
fun glasmioDialogButtons(
    onCancel: () -> Unit,
    onConfirm: () -> Unit,
    cancelText: String,
    confirmText: String,
    confirmEnabled: Boolean = true,
): List<GlasmioAlertButtonSpec> =
    listOf(
        GlasmioAlertButtonSpec(label = cancelText, onClick = onCancel, role = GlasmioAlertButtonRole.Cancel),
        GlasmioAlertButtonSpec(label = confirmText, onClick = onConfirm, enabled = confirmEnabled),
    )

@Composable
fun DialogButtonRow(
    onCancel: () -> Unit,
    onConfirm: () -> Unit,
    modifier: Modifier = Modifier,
    cancelText: String = YumeTxt.Component.Button.Cancel,
    confirmText: String = YumeTxt.Component.Button.Confirm,
    confirmEnabled: Boolean = true,
) {
    if (LocalGlasmioDialogButtons.current) return
    Row(
        modifier = modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.spacedBy(if (LocalGlasmioDialogButtons.current) UiDp.dp8 else UiDp.dp16),
    ) {
        AppButton(text = cancelText, onClick = onCancel, modifier = Modifier.weight(1f))
        AppButton(
            text = confirmText,
            onClick = onConfirm,
            modifier = Modifier.weight(1f),
            enabled = confirmEnabled,
            emphasis = AppButtonEmphasis.DialogConfirm,
        )
    }
}
