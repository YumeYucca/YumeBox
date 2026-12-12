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

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.disabled
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.toggleableState
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.LayoutDirection
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.basic.BasicComponent
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Next
import top.yukonga.miuix.kmp.symbol.SymbolWeights
import top.yukonga.miuix.kmp.symbol.rememberSymbolPainter
import top.yukonga.miuix.kmp.theme.LocalContentColor
import top.yukonga.miuix.kmp.theme.MiuixTheme

/** What activating a settings row does, independent of how it is styled or grouped. */
sealed interface AppSettingsBehavior {
    data object Plain : AppSettingsBehavior

    /** An action without a navigation arrow (for example, a dropdown anchor). */
    class Action(val onClick: () -> Unit, val role: Role? = null) : AppSettingsBehavior

    class Navigate(val onClick: () -> Unit) : AppSettingsBehavior

    class Toggle(
        val checked: Boolean,
        val onCheckedChange: (Boolean) -> Unit,
        val control: AppSettingsToggleControl = AppSettingsToggleControl.Switch,
    ) : AppSettingsBehavior
}

enum class AppSettingsToggleControl {
    Switch,
    Checkbox,
}

/**
 * Shared renderer for settings and secondary list rows. [startAction] takes precedence over [icon]. [endActions] appear
 * before the behavior's own control or arrow, and [bottomAction] spans the row below its main content. A row inside
 * [SettingsSegmentedColumn] adopts the group's surface, spacing, and title treatment.
 */
@Composable
fun AppSettingsItem(
    title: String,
    modifier: Modifier = Modifier,
    behavior: AppSettingsBehavior = AppSettingsBehavior.Plain,
    summary: String? = null,
    icon: ImageVector? = null,
    startAction: (@Composable () -> Unit)? = null,
    endActions: (@Composable RowScope.() -> Unit)? = null,
    bottomAction: (@Composable () -> Unit)? = null,
    insideMargin: PaddingValues? = null,
    enabled: Boolean = true,
    holdDownState: Boolean = false,
) {
    val segmentShape = LocalSettingsSegmentShape.current
    val segmented = segmentShape != null
    val colors = MiuixTheme.colorScheme
    val disabledColor = colors.disabledOnSecondaryVariant
    val actionColor = if (enabled) colors.onSurfaceVariantActions else disabledColor
    val chromeColor = if (segmented && enabled) smallTitleColor() else actionColor
    val toggle = behavior as? AppSettingsBehavior.Toggle
    val rowRole =
        when (behavior) {
            is AppSettingsBehavior.Action -> behavior.role
            is AppSettingsBehavior.Toggle ->
                when (behavior.control) {
                    AppSettingsToggleControl.Switch -> Role.Switch
                    AppSettingsToggleControl.Checkbox -> Role.Checkbox
                }
            else -> null
        }
    val onClick: (() -> Unit)? =
        when (behavior) {
            AppSettingsBehavior.Plain -> null
            is AppSettingsBehavior.Action -> behavior.onClick
            is AppSettingsBehavior.Navigate -> behavior.onClick
            is AppSettingsBehavior.Toggle -> {
                { behavior.onCheckedChange(!behavior.checked) }
            }
        }
    val surface =
        if (segmentShape != null) Modifier.clip(segmentShape).background(colors.surfaceContainer) else Modifier
    val rowSemantics =
        if (toggle != null || (!enabled && onClick != null)) {
            Modifier.semantics(mergeDescendants = true) {
                if (rowRole != null) role = rowRole
                if (toggle != null) toggleableState = ToggleableState(toggle.checked)
                if (!enabled) disabled()
            }
        } else {
            Modifier
        }
    val leading =
        if (startAction == null && icon != null) {
            @Composable {
                AppIcon(
                    imageVector = icon,
                    contentDescription = null,
                    modifier = (if (segmented) Modifier.padding(end = UiDp.dp8) else Modifier).size(UiDp.dp24),
                    tint = chromeColor,
                )
            }
        } else {
            startAction
        }
    val trailing: (@Composable RowScope.() -> Unit)? =
        when (behavior) {
            AppSettingsBehavior.Plain,
            is AppSettingsBehavior.Action -> endActions
            is AppSettingsBehavior.Navigate,
            is AppSettingsBehavior.Toggle -> {
                {
                    if (endActions != null) {
                        Row(
                            modifier =
                                Modifier.padding(end = UiDp.dp8)
                                    .align(Alignment.CenterVertically)
                                    .weight(1f, fill = false),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            if (segmented) {
                                CompositionLocalProvider(LocalContentColor provides actionColor) { endActions() }
                            } else {
                                endActions()
                            }
                        }
                    }
                    if (behavior is AppSettingsBehavior.Navigate) {
                        SettingsNavigationArrow(
                            modifier = Modifier.align(Alignment.CenterVertically),
                            segmented = segmented,
                            tint = chromeColor,
                        )
                    } else if (toggle != null) {
                        SettingsToggleControl(toggle, enabled, Modifier.align(Alignment.CenterVertically))
                    }
                }
            }
        }

    BasicComponent(
        modifier = modifier.then(surface).then(rowSemantics),
        insideMargin =
            insideMargin
                ?: PaddingValues(
                    horizontal = UiDp.dp16,
                    vertical = if (segmented) UiDp.dp8 else UiDp.dp16,
                ),
        startAction = leading,
        endActions = trailing,
        bottomAction = bottomAction,
        onClick = onClick,
        role = rowRole,
        holdDownState = holdDownState,
        enabled = enabled,
    ) {
        AppText(
            text = title,
            style = if (segmented) AppTheme.type.body1 else AppTheme.type.headline1,
            color =
                when {
                    !enabled -> disabledColor
                    segmented -> AppTheme.scheme.content
                    else -> AppTheme.scheme.onBackground
                },
            fontWeight = if (segmented) FontWeight.SemiBold else FontWeight.Medium,
            maxLines = if (segmented) 1 else Int.MAX_VALUE,
            overflow = if (segmented) TextOverflow.Ellipsis else TextOverflow.Clip,
        )
        if (summary != null) {
            AppText(
                text = summary,
                style = AppTheme.type.body2,
                color = if (enabled) AppTheme.scheme.secondaryContent else disabledColor,
            )
        }
    }
}

@Composable
private fun SettingsToggleControl(toggle: AppSettingsBehavior.Toggle, enabled: Boolean, modifier: Modifier) {
    // Keep direct touch/drag on the control, but expose one checked target to accessibility and keyboard.
    Box(modifier.focusProperties { canFocus = false }.clearAndSetSemantics {}) {
        when (toggle.control) {
            AppSettingsToggleControl.Switch ->
                AppSwitch(
                    checked = toggle.checked,
                    onCheckedChange = toggle.onCheckedChange,
                    enabled = enabled,
                )
            AppSettingsToggleControl.Checkbox ->
                AppCheckbox(
                    checked = toggle.checked,
                    onCheckedChange = toggle.onCheckedChange,
                    enabled = enabled,
                )
        }
    }
}

@Composable
private fun SettingsNavigationArrow(modifier: Modifier, segmented: Boolean, tint: Color) {
    if (segmented) {
        AppIcon(
            imageVector = Icons.AutoMirrored.Filled.KeyboardArrowRight,
            contentDescription = null,
            modifier = modifier.size(UiDp.dp24),
            tint = tint,
        )
    } else {
        val rtl = LocalLayoutDirection.current == LayoutDirection.Rtl
        AppIcon(
            painter = rememberSymbolPainter(MiuixIcons.Symbol.Next, weight = SymbolWeights.Light),
            contentDescription = null,
            modifier =
                modifier
                    .size(width = UiDp.dp10, height = UiDp.dp16)
                    .wrapContentSize(unbounded = true)
                    .size(width = UiDp.dp12, height = UiDp.dp32)
                    .graphicsLayer { if (rtl) scaleX = -1f },
            tint = tint,
        )
    }
}
