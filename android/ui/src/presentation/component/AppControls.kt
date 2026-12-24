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

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.state.ToggleableState
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import top.yukonga.miuix.kmp.basic.Checkbox
import top.yukonga.miuix.kmp.basic.CheckboxDefaults
import top.yukonga.miuix.kmp.basic.ColorPalette
import top.yukonga.miuix.kmp.basic.InfiniteProgressIndicator
import top.yukonga.miuix.kmp.basic.RadioButton
import top.yukonga.miuix.kmp.basic.RadioButtonDefaults
import top.yukonga.miuix.kmp.basic.Slider
import top.yukonga.miuix.kmp.basic.SliderDefaults
import top.yukonga.miuix.kmp.basic.Switch
import top.yukonga.miuix.kmp.theme.MiuixTheme

@Composable
fun AppSwitch(
    checked: Boolean,
    onCheckedChange: ((Boolean) -> Unit),
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
) {
    Switch(
        checked = checked,
        onCheckedChange = onCheckedChange,
        modifier = modifier,
        enabled = enabled,
    )
}

/** A controlled checkbox. A null callback makes it a read-only selection indicator. */
@Composable
fun AppCheckbox(
    checked: Boolean,
    onCheckedChange: ((Boolean) -> Unit)? = null,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
) {
    val scheme = AppTheme.scheme
    val palette = MiuixTheme.colorScheme
    Checkbox(
        state = ToggleableState(checked),
        onClick =
            if (enabled && onCheckedChange != null) {
                { onCheckedChange(!checked) }
            } else {
                null
            },
        modifier = modifier,
        enabled = enabled,
        colors =
            CheckboxDefaults.checkboxColors(
                checkedForegroundColor = scheme.onAccent,
                uncheckedForegroundColor = palette.secondary,
                disabledCheckedForegroundColor = palette.disabledOnPrimary,
                disabledUncheckedForegroundColor = palette.disabledOnPrimary,
                checkedBackgroundColor = scheme.accent,
                uncheckedBackgroundColor = palette.secondary,
                disabledCheckedBackgroundColor = palette.disabledPrimary,
                disabledUncheckedBackgroundColor = palette.disabledSecondary,
            ),
    )
}

/** A controlled single-choice indicator. A null callback leaves selection to the surrounding row. */
@Composable
fun AppRadioButton(
    selected: Boolean,
    onClick: (() -> Unit)? = null,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
) {
    RadioButton(
        selected = selected,
        onClick = if (enabled) onClick else null,
        modifier = modifier,
        enabled = enabled,
        colors =
            RadioButtonDefaults.radioButtonColors(
                selectedColor = AppTheme.scheme.accent,
                disabledSelectedColor = MiuixTheme.colorScheme.disabledPrimary,
            ),
    )
}

/**
 * Slider with the haptic choice narrowed to "off or snap per step": the two call sites only ever want the step tick, so
 * the library enum never reaches a screen.
 */
@Composable
fun AppSlider(
    value: Float,
    onValueChange: (Float) -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    valueRange: ClosedFloatingPointRange<Float> = 0f..1f,
    steps: Int = 0,
    onValueChangeFinished: (() -> Unit)? = null,
    magnetThreshold: Float = 0.02f,
    hapticFeedback: Boolean = false,
) {
    Slider(
        value = value,
        onValueChange = onValueChange,
        modifier = modifier,
        enabled = enabled,
        valueRange = valueRange,
        steps = steps,
        onValueChangeFinished = onValueChangeFinished,
        magnetThreshold = magnetThreshold,
        hapticEffect =
            if (hapticFeedback) SliderDefaults.SliderHapticEffect.Step else SliderDefaults.SliderHapticEffect.Edge,
    )
}

@Composable
fun AppColorPalette(
    color: Color,
    onColorChanged: (Color) -> Unit,
    modifier: Modifier = Modifier,
) {
    ColorPalette(color = color, onColorChanged = onColorChanged, modifier = modifier)
}

/**
 * The app's only progress indicator, always drawn at Miuix's default diameter. It deliberately exposes neither a size
 * nor a modifier parameter: call-site sizing is banned repo-wide, so wrap it in a Box to centre it instead. It is
 * Miuix's [InfiniteProgressIndicator]; the Glasmio ring is disabled repo-wide, so call this instead of importing
 * `GlasmioProgressIndicator` or `InfiniteProgressIndicator` directly.
 */
@Composable
fun AppProgress(color: Color = AppTheme.scheme.content) {
    InfiniteProgressIndicator(color = color)
}
