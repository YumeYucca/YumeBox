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

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.TextFieldValue
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheet
import com.github.yumeyucca.yumebox.presentation.component.AppBottomSheetConfirmAction
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.ui.GlasmioTextField
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState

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
    AppBottomSheet(
        show = show,
        title = YumeTxt.Home.Settings.Title,
        onDismissRequest = onDismiss,
        // Two detents, no content sizing: the sheet keeps one height through the keyboard instead of
        // re-measuring its body on every IME frame.
        sheetState = rememberGlasmioSheetState(skipPartiallyExpanded = false),
        endAction = {
            AppBottomSheetConfirmAction(
                onClick = {
                    onSaveCopy(MoeHomeCopy(quote.text, author.text))
                    onDismiss()
                },
            )
        },
    ) {
        Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(UiDp.dp12)) {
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
