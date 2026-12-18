/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 */

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.screen.moe

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.MoeSidebarStyle
import com.github.yumeyucca.yumebox.core.model.MoeSidebarStyle.Blend
import com.github.yumeyucca.yumebox.data.store.AppSettingsStore
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheetIconAction
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import com.github.yumeyucca.yumebox.presentation.component.appRuntimeShaderSupported
import com.github.yumeyucca.yumebox.presentation.theme.LocalAppBlurEnabled
import com.github.yumeyucca.yumebox.screen.profiles.ImportTypeRow
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioSlider
import io.github.neoruaa.glasmio.ui.GlasmioTextField
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.RotateCcw

/**
 * The part of the home settings the sheet edits as a draft: it is only written back when the user confirms, so a
 * half-typed quote is discarded when the sheet is swiped away.
 */
@Immutable
internal data class MoeHomeCopy(
    val quote: String,
    val author: String,
)

private fun String.asEditorValue() = TextFieldValue(this, TextRange(length))

@Composable
internal fun MoeHomeSettingsSheet(
    show: Boolean,
    session: Int,
    copy: MoeHomeCopy,
    sidebarStyle: MoeSidebarStyle?,
    onSidebarChange: (MoeSidebarStyle) -> Unit,
    onSave: (MoeHomeCopy) -> Unit,
    onDismiss: () -> Unit,
) {
    var quote by remember(session) { mutableStateOf(copy.quote.asEditorValue()) }
    var author by remember(session) { mutableStateOf(copy.author.asEditorValue()) }
    PagerFormSheet(
        show = show,
        title = YumeTxt.Home.Settings.Title,
        onDismiss = onDismiss,
        onConfirm = {
            onSave(MoeHomeCopy(quote.text, author.text))
            onDismiss()
        },
        partiallyExpanded = true,
        endActions = {
            AppBottomSheetIconAction(
                icon = Lucide.RotateCcw,
                contentDescription = YumeTxt.Home.Settings.ResetDefaults,
                onClick = {
                    quote = AppSettingsStore.DEFAULT_MOE_HOME_QUOTE.asEditorValue()
                    author = AppSettingsStore.DEFAULT_MOE_HOME_QUOTE_AUTHOR.asEditorValue()
                    if (sidebarStyle != null) onSidebarChange(sidebarStyle.copy(blend = MoeSidebarStyle().blend))
                },
            )
        },
    ) {
        FormSheetSection(YumeTxt.Home.Settings.Quote) {
            GlasmioTextField(
                value = quote,
                onValueChange = { quote = it },
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
            )
        }
        FormSheetSection(YumeTxt.Home.Settings.Author) {
            GlasmioTextField(
                value = author,
                onValueChange = { author = it },
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
            )
        }
        if (sidebarStyle != null) {
            SidebarSettings(sidebarStyle, onSidebarChange)
        }
    }
}

@Composable
private fun SidebarSettings(style: MoeSidebarStyle, onChange: (MoeSidebarStyle) -> Unit) {
    val strings = YumeTxt.Home.Settings
    if (!LocalAppBlurEnabled.current || !appRuntimeShaderSupported()) {
        FormSheetSection(strings.SidebarBlur) {
            GlasmioListRow(title = strings.BlurUnavailable, showTopSeparator = false, showDisclosure = false)
        }
        return
    }
    ImportTypeRow(
        title = strings.BlendMode,
        selected = style.blend,
        items = Blend.entries,
        onSelected = { onChange(style.copy(blend = it)) },
    ) {
        when (it) {
            Blend.None -> strings.BlendNone
            Blend.InfoThin -> strings.BlendInfoThin
            Blend.InfoRegular -> strings.BlendInfoRegular
            Blend.ColoredThin -> strings.BlendColoredThin
            Blend.ColoredRegular -> strings.BlendColoredRegular
            Blend.ColoredThick -> strings.BlendColoredThick
            Blend.PuredRegular -> strings.BlendPuredRegular
            Blend.PuredThick -> strings.BlendPuredThick
            Blend.OverlayThin -> strings.BlendOverlayThin
            Blend.OverlayThick -> strings.BlendOverlayThick
        }
    }
    FormSheetSection(strings.SidebarBlur) {
        SidebarSlider(strings.BlurRadius, style.blurRadiusDp, MoeSidebarStyle.RadiusRange, "%.1f dp") {
            onChange(style.copy(blurRadiusDp = it))
        }
        SidebarSlider(strings.Noise, style.noiseCoefficient, MoeSidebarStyle.NoiseRange, "%.4f") {
            onChange(style.copy(noiseCoefficient = it))
        }
        SidebarSlider(strings.Brightness, style.brightness, MoeSidebarStyle.BrightnessRange) {
            onChange(style.copy(brightness = it))
        }
        SidebarSlider(strings.Contrast, style.contrast, MoeSidebarStyle.ContrastRange) {
            onChange(style.copy(contrast = it))
        }
        SidebarSlider(strings.Saturation, style.saturation, MoeSidebarStyle.SaturationRange) {
            onChange(style.copy(saturation = it))
        }
    }
}

@Composable
private fun SidebarSlider(
    label: String,
    value: Float,
    range: ClosedFloatingPointRange<Float>,
    format: String = "%.2f",
    onValueChange: (Float) -> Unit,
) {
    val display = format.format(value)
    Column(Modifier.padding(horizontal = 16.dp, vertical = 8.dp)) {
        Row(Modifier.fillMaxWidth()) {
            AppText(
                text = label,
                modifier = Modifier.weight(1f),
                style = GlasmioTheme.textStyles.body,
                color = GlasmioTheme.colors.content,
            )
            AppText(text = display, style = GlasmioTheme.textStyles.body, color = GlasmioTheme.colors.secondaryContent)
        }
        GlasmioSlider(
            value = value,
            valueRange = range,
            onValueChange = onValueChange,
            modifier =
                Modifier.semantics {
                    contentDescription = label
                    stateDescription = display
                },
        )
    }
}
