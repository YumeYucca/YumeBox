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

import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.selection.LocalTextSelectionColors
import androidx.compose.foundation.text.selection.TextSelectionColors
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.TextFieldValue
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import io.github.neoruaa.glasmio.ui.GlasmioTextField

/**
 * The part of the home settings the sheet edits as a draft: it is only written back when the user confirms, so a
 * half-typed quote is discarded when the sheet is swiped away.
 */
@Immutable
internal data class MoeHomeCopy(
    val quote: String,
    val author: String,
)

@Composable
internal fun MoeHomeSettingsSheet(
    show: Boolean,
    session: Int,
    copy: MoeHomeCopy,
    onSaveCopy: (MoeHomeCopy) -> Unit,
    onDismiss: () -> Unit,
) {
    // Keep the current text during dismissal; the caller starts a fresh session before opening.
    var quote by remember(session) { mutableStateOf(TextFieldValue(copy.quote, TextRange(copy.quote.length))) }
    var author by remember(session) { mutableStateOf(TextFieldValue(copy.author, TextRange(copy.author.length))) }
    PagerFormSheet(
        show = show,
        title = YumeTxt.Home.Settings.Title,
        onDismiss = onDismiss,
        onConfirm = {
            onSaveCopy(MoeHomeCopy(quote.text, author.text))
            onDismiss()
        },
        partiallyExpanded = true,
    ) {
        val selectionColors = LocalTextSelectionColors.current
        val hiddenHandleSelectionColors =
            remember(selectionColors.backgroundColor) {
                TextSelectionColors(
                    handleColor = Color.Transparent,
                    backgroundColor = selectionColors.backgroundColor,
                )
            }
        CompositionLocalProvider(LocalTextSelectionColors provides hiddenHandleSelectionColors) {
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
        }
    }
}
