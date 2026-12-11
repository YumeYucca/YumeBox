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

import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.layout.boundsInWindow
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import kotlinx.coroutines.delay
import top.yukonga.miuix.kmp.basic.BasicComponent
import top.yukonga.miuix.kmp.basic.DropdownArrowEndAction
import top.yukonga.miuix.kmp.basic.Text
import top.yukonga.miuix.kmp.glass.GlassDropdownPopup
import top.yukonga.miuix.kmp.glass.GlassDropdownPreference as MiuixGlassDropdownPreference
import top.yukonga.miuix.kmp.glass.GlassPopupItem
import top.yukonga.miuix.kmp.glass.GlassPopupSizing
import top.yukonga.miuix.kmp.glass.glassPopupAnchorRow
import top.yukonga.miuix.kmp.glass.glassPopupAnchorValue
import top.yukonga.miuix.kmp.glass.rememberGlassPopupAnchor
import top.yukonga.miuix.kmp.theme.MiuixTheme
import top.yukonga.miuix.kmp.utils.MiuixPopupUtils.Companion.PopupLayout

/**
 * One option in [GlassDropdownPreference].
 *
 * The option carries the [value] it stands for, so the row selects a model instead of an index and no call site has to
 * translate its own enum through `indexOf`/`getOrNull` first.
 */
data class GlassDropdownOption<T>(
    val value: T,
    val label: String,
    val enabled: Boolean = true,
)

/**
 * A standard [BasicComponent] row with Miuix's own dropdown popup — the dropdown opening, which arcs out of the row's
 * value instead of growing from its corner.
 *
 * Composition follows the library's `GlassDropdownPreference`: the row reports its value through
 * [glassPopupAnchorValue] so the panel stands that value down while it is open, the popup is the public
 * [GlassDropdownPopup] hosted by [PopupLayout] in the root scaffold, and the rows are the library's [GlassPopupItem].
 *
 * The library's preference takes bare labels, so this row keeps the app's typed options: each option carries its
 * [GlassDropdownOption.value] and [GlassDropdownOption.enabled], which the library signature has no room for.
 *
 * @param options Options in display order. A disabled option is greyed out and ignores taps while the row itself stays
 *   usable.
 * @param selected The option whose value matches this shows as selected; a value that no option carries leaves every
 *   row unselected rather than pointing at the wrong one.
 * @param maxHeight Tallest the panel may grow before its list scrolls.
 */
@Composable
fun <T> GlassDropdownPreference(
    options: List<GlassDropdownOption<T>>,
    selected: T?,
    title: String,
    onSelected: (T) -> Unit,
    modifier: Modifier = Modifier,
    summary: String? = null,
    enabled: Boolean = true,
    maxHeight: Dp? = null,
) {
    val selectedIndex = options.indexOfFirst { it.value == selected }
    val rowEnabled = enabled && options.isNotEmpty()
    val sizing = maxHeight?.let { GlassPopupSizing(maxHeight = it) } ?: GlassPopupSizing()

    if (options.all { it.enabled }) {
        MiuixGlassDropdownPreference(
            title = title,
            items = options.map { it.label },
            selectedIndex = selectedIndex,
            onSelectedIndexChange = { index -> options.getOrNull(index)?.let { onSelected(it.value) } },
            backdrop = glassSurfaceBackdrop(),
            modifier = modifier,
            enabled = rowEnabled,
            summary = summary,
            sizing = sizing,
        )
        return
    }

    val selectedLabel = options.getOrNull(selectedIndex)?.label.orEmpty()
    val actionColor =
        if (rowEnabled) {
            MiuixTheme.colorScheme.onSurfaceVariantActions
        } else {
            MiuixTheme.colorScheme.disabledOnSecondaryVariant
        }
    val anchor = rememberGlassPopupAnchor()
    var rowBounds by remember { mutableStateOf(Rect.Zero) }
    var expanded by remember { mutableStateOf(false) }
    val mounted = remember { mutableStateOf(false) }
    val hapticFeedback = LocalHapticFeedback.current

    LaunchedEffect(rowEnabled) { if (!rowEnabled) expanded = false }
    LaunchedEffect(expanded, rowEnabled, mounted.value) {
        if ((!expanded || !rowEnabled) && mounted.value) {
            delay(360L)
            mounted.value = false
        }
    }

    BasicComponent(
        modifier = modifier.glassPopupAnchorRow(anchor).onGloballyPositioned { rowBounds = it.boundsInWindow() },
        title = title,
        summary = summary,
        endActions = {
            Row(
                modifier = Modifier.glassPopupAnchorValue(anchor),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                if (selectedLabel.isNotEmpty()) {
                    Text(
                        text = selectedLabel,
                        modifier = Modifier.padding(end = 8.dp).weight(1f, fill = false),
                        fontSize = MiuixTheme.textStyles.body2.fontSize,
                        color = actionColor,
                        textAlign = TextAlign.End,
                        maxLines = 1,
                    )
                }
                DropdownArrowEndAction(actionColor = actionColor)
            }
        },
        onClick = {
            expanded = !expanded
            if (expanded) {
                mounted.value = true
                hapticFeedback.performHapticFeedback(HapticFeedbackType.ContextClick)
            }
        },
        role = Role.DropdownList,
        holdDownState = expanded,
        enabled = rowEnabled,
    )

    if (!mounted.value) return

    PopupLayout(
        visible = mounted,
        enterTransition = EnterTransition.None,
        exitTransition = ExitTransition.None,
        enableWindowDim = false,
        enableBackHandler = false,
    ) {
        Box(Modifier.fillMaxSize()) {
            GlassDropdownPopup(
                show = expanded && rowEnabled,
                onDismissRequest = { expanded = false },
                anchorBounds = rowBounds,
                backdrop = glassSurfaceBackdrop(),
                anchor = anchor,
                sizing = sizing,
            ) {
                options.forEachIndexed { index, option ->
                    GlassPopupItem(
                        text = option.label,
                        onClick = {
                            hapticFeedback.performHapticFeedback(HapticFeedbackType.Confirm)
                            expanded = false
                            onSelected(option.value)
                        },
                        enabled = option.enabled,
                        selected = index == selectedIndex,
                    )
                }
            }
        }
    }
}
