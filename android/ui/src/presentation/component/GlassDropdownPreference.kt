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
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.boundsInWindow
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalAppBlurEnabled
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.glass.LocalBlurBackdrop
import kotlinx.coroutines.delay
import top.yukonga.miuix.kmp.basic.DropdownArrowEndAction
import top.yukonga.miuix.kmp.glass.GlassDropdownPopup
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
 * An [AppSettingsItem] with a dropdown popup that arcs out of the row's value instead of growing from its corner.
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
    val appBlurEnabled = LocalAppBlurEnabled.current
    val selectedIndex = options.indexOfFirst { it.value == selected }
    val rowEnabled = enabled && options.isNotEmpty()
    val sizing = maxHeight?.let { GlassPopupSizing(maxHeight = it) } ?: GlassPopupSizing()

    val selectedLabel = options.getOrNull(selectedIndex)?.label.orEmpty()
    val actionColor =
        if (rowEnabled) {
            MiuixTheme.colorScheme.onSurfaceVariantActions
        } else {
            MiuixTheme.colorScheme.disabledOnSecondaryVariant
        }
    val anchor = rememberGlassPopupAnchor()
    val coordsHolder = remember { arrayOfNulls<LayoutCoordinates>(1) }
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

    AppSettingsItem(
        title = title,
        behavior =
            AppSettingsBehavior.Action(
                onClick = {
                    expanded = !expanded
                    if (expanded) {
                        rowBounds = coordsHolder[0]?.takeIf { it.isAttached }?.boundsInWindow() ?: Rect.Zero
                        mounted.value = true
                        hapticFeedback.performHapticFeedback(HapticFeedbackType.ContextClick)
                    }
                },
                role = Role.DropdownList,
            ),
        modifier = modifier.glassPopupAnchorRow(anchor).onGloballyPositioned { coordsHolder[0] = it },
        summary = summary,
        endActions = {
            Row(
                modifier = Modifier.glassPopupAnchorValue(anchor),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                if (selectedLabel.isNotEmpty()) {
                    AppText(
                        text = selectedLabel,
                        modifier = Modifier.padding(end = UiDp.dp8).weight(1f, fill = false),
                        style = AppTheme.type.body2,
                        color = actionColor,
                        textAlign = TextAlign.End,
                        maxLines = 1,
                    )
                }
                DropdownArrowEndAction(actionColor = actionColor)
            }
        },
        holdDownState = mounted.value,
        enabled = rowEnabled,
    )

    if (!mounted.value) return

    PopupLayout(
        visible = mounted,
        enterTransition = EnterTransition.None,
        exitTransition = ExitTransition.None,
        enableWindowDim = false,
        enableBackHandler = false,
        renderInRootScaffold = true,
    ) {
        Box(Modifier.fillMaxSize()) {
            GlassDropdownPopup(
                show = expanded && rowEnabled,
                onDismissRequest = { expanded = false },
                anchorBounds = rowBounds,
                backdrop = rememberMiuixBackdrop(LocalBlurBackdrop.current.takeIf { appBlurEnabled }),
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
