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

@file:Suppress("UnusedSymbol", "FunctionName")

package com.github.yumeyucca.yumebox.screen.settings.component

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.TextFieldValue
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppColorPalette
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsBehavior
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsItem
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.Palette
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.colorFromArgb
import com.github.yumeyucca.yumebox.presentation.theme.colorToArgbLong
import io.github.neoruaa.glasmio.ui.GlasmioTextField

@Composable
internal fun ThemeColorPickerItem(
    themeSeedColorArgb: Long,
    onThemeSeedColorChange: (Long) -> Unit,
) {
    var showThemeColorPicker by remember { mutableStateOf(false) }

    AppSettingsItem(
        title = YumeTxt.AppSettings.Interface.ColorThemeTitle,
        behavior = AppSettingsBehavior.Action(onClick = { showThemeColorPicker = true }),
        endActions = {
            val previewColor =
                remember(themeSeedColorArgb) {
                    runCatching { colorFromArgb(themeSeedColorArgb) }.getOrDefault(Color.White)
                }
            AppIcon(
                Yume.Palette,
                tint = previewColor,
                contentDescription = null,
                modifier = Modifier.padding(end = UiDp.dp8),
            )
        },
    )

    ThemeColorPickerSheet(
        show = showThemeColorPicker,
        initialSeedColorArgb = themeSeedColorArgb,
        onDismissRequest = { showThemeColorPicker = false },
        onConfirm = { argb ->
            onThemeSeedColorChange(argb)
            showThemeColorPicker = false
        },
    )
}

@Composable
internal fun ThemeColorPickerSheet(
    show: Boolean,
    initialSeedColorArgb: Long,
    onDismissRequest: () -> Unit,
    onConfirm: (Long) -> Unit,
) {
    var pickerColor by
        remember(show, initialSeedColorArgb) {
            mutableStateOf(runCatching { colorFromArgb(initialSeedColorArgb) }.getOrDefault(Color.White))
        }
    var hexField by
        remember(show, initialSeedColorArgb) {
            val hex = formatThemeSeedHex(initialSeedColorArgb)
            mutableStateOf(TextFieldValue(hex, TextRange(hex.length)))
        }

    PagerFormSheet(
        show = show,
        title = YumeTxt.AppSettings.Interface.ColorThemePickerTitle,
        onDismiss = onDismissRequest,
        onConfirm = { onConfirm(colorToArgbLong(pickerColor)) },
        partiallyExpanded = false,
    ) {
        AppColorPalette(
            color = pickerColor,
            onColorChanged = { color ->
                pickerColor = color
                val hex = formatThemeSeedHex(colorToArgbLong(color))
                hexField = TextFieldValue(hex, TextRange(hex.length))
            },
            modifier = Modifier.fillMaxWidth(),
        )
        FormSheetSection(YumeTxt.AppSettings.Interface.ColorThemeCodeLabel) {
            GlasmioTextField(
                value = hexField,
                onValueChange = { updated ->
                    val upper = updated.copy(text = updated.text.uppercase())
                    hexField = upper
                    parseThemeHexColorOrNull(upper.text)?.let { pickerColor = it }
                },
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
            )
        }
    }
}

private fun formatThemeSeedHex(argb: Long): String {
    val rgb = (argb and 0x00FFFFFFL).toString(16).uppercase().padStart(6, '0')
    return "#$rgb"
}

private fun parseThemeHexColorOrNull(input: String): Color? {
    val body = input.removePrefix("#").removePrefix("0x").uppercase()
    if (body.length != 6) return null
    val rgb = body.toLongOrNull(16) ?: return null
    return colorFromArgb(0xFF000000L or rgb)
}
