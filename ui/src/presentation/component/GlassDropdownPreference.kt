/* Copyright (c) YumeYucca 2026 - Present. SPDX-License-Identifier: AGPL-3.0-or-later */

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ArrowDownUp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import top.yukonga.miuix.kmp.basic.BasicComponent
import top.yukonga.miuix.kmp.basic.DropdownEntry
import top.yukonga.miuix.kmp.basic.DropdownItem
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.basic.Text
import top.yukonga.miuix.kmp.glass.GlassDropdownDefaults
import top.yukonga.miuix.kmp.glass.glassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchorContent
import top.yukonga.miuix.kmp.glass.rememberGlassPopupAnchor
import top.yukonga.miuix.kmp.material.isRuntimeShaderSupported
import top.yukonga.miuix.kmp.preference.WindowDropdownPreference
import top.yukonga.miuix.kmp.theme.MiuixTheme

/**
 * One option in [GlassDropdownPreference].
 *
 * The option carries the [value] it stands for, so the row selects a model instead of an index and no call site has to
 * translate its own enum through `indexOf`/`getOrNull` first.
 */
data class GlassDropdownOption<T>(
    val value: T,
    val label: String,
    val icon: ImageVector? = null,
    val enabled: Boolean = true,
)

/**
 * Uses the app's own anchored glass menu with a clean page recording; preserves the old window otherwise.
 *
 * Miuix's `GlassDropdownPreference` takes bare labels, so it cannot show an option's icon or grey out a single disabled
 * option. The glass branch therefore mounts the app's [GlassPopupHost] on the row's own anchor and lists the options as
 * [GlassMenuItem]s, which carry all three.
 *
 * @param options Options in display order. A disabled option is greyed out and ignores taps while the row itself stays
 *   usable.
 * @param selected The option whose value matches this shows as selected; a value that no option carries leaves every
 *   row unselected rather than pointing at the wrong one.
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
    val backdrop = glassSurfaceBackdrop()
    val selectedIndex = options.indexOfFirst { it.value == selected }
    // An empty dropdown has nothing to offer, so it reads as unavailable in both branches.
    val rowEnabled = enabled && options.isNotEmpty()
    if (backdrop != null && isRuntimeShaderSupported()) {
        val selectedLabel = options.getOrNull(selectedIndex)?.label.orEmpty()
        val valueColor =
            if (rowEnabled) {
                MiuixTheme.colorScheme.onSurfaceVariantActions
            } else {
                MiuixTheme.colorScheme.disabledOnSecondaryVariant
            }
        var expanded by remember { mutableStateOf(false) }
        val anchor = rememberGlassPopupAnchor()
        Box {
            BasicComponent(
                modifier =
                    modifier.glassPopupAnchor(
                        anchor = anchor,
                        cornerRadius = GlassDropdownDefaults.CornerRadius,
                        floating = false,
                    ),
                title = title,
                summary = summary,
                endActions = {
                    GlassDropdownValue(
                        label = selectedLabel,
                        valueColor = valueColor,
                        modifier = Modifier.glassPopupAnchorContent(anchor),
                    )
                },
                onClick = { expanded = !expanded },
                role = Role.DropdownList,
                enabled = rowEnabled,
            )
            GlassPopupHost(
                show = expanded,
                onDismissRequest = { expanded = false },
                anchor = anchor,
                anchorContent = { GlassDropdownValue(label = selectedLabel, valueColor = valueColor) },
                backdrop = backdrop,
                sizing = maxHeight?.let { GlassPopupMenuSizing.copy(maxHeight = it) } ?: GlassPopupMenuSizing,
            ) {
                options.forEachIndexed { index, option ->
                    GlassMenuItem(
                        text = option.label,
                        onClick = {
                            expanded = false
                            onSelected(option.value)
                        },
                        icon = option.icon,
                        enabled = option.enabled,
                        selected = index == selectedIndex,
                    )
                }
            }
        }
    } else {
        val entry =
            DropdownEntry(
                items =
                    options.mapIndexed { index, option ->
                        val optionIcon: (@Composable (Modifier) -> Unit)? =
                            option.icon?.let { icon ->
                                // The window popup hands over a 26dp icon cell with its own
                                // trailing padding, which would make the gap differ from the
                                // glass list; lay the glyph out here instead.
                                { _: Modifier ->
                                    Icon(
                                        imageVector = icon,
                                        contentDescription = null,
                                        modifier =
                                            Modifier.padding(end = GlassPopupMenuDefaults.ItemIconGap)
                                                .size(GlassPopupMenuDefaults.ItemIconSize),
                                    )
                                }
                            }
                        DropdownItem(
                            text = option.label,
                            enabled = option.enabled,
                            selected = index == selectedIndex,
                            icon = optionIcon,
                            onClick = { onSelected(option.value) },
                        )
                    },
            )
        WindowDropdownPreference(
            entry = entry,
            title = title,
            summary = summary,
            modifier = modifier,
            enabled = rowEnabled,
            maxHeight = maxHeight,
        )
    }
}

/** The selected value plus the glyph that marks the row as a list, shared by the trigger row and the menu's collapse. */
@Composable
private fun GlassDropdownValue(
    label: String,
    valueColor: Color,
    modifier: Modifier = Modifier,
) {
    Row(modifier = modifier, verticalAlignment = Alignment.CenterVertically) {
        Text(
            text = label,
            fontSize = MiuixTheme.textStyles.body2.fontSize,
            color = valueColor,
            maxLines = 1,
        )
        Icon(
            imageVector = Yume.ArrowDownUp,
            contentDescription = null,
            modifier =
                Modifier.padding(start = 8.dp).size(GlassPopupMenuDefaults.ItemIconSize),
            tint = valueColor,
        )
    }
}
