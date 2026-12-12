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
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.text.input.ImeAction
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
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
    /** Caller-owned so dismissal never re-presents a stale measured height. */
    sheetState: GlasmioSheetState,
    copy: MoeHomeCopy,
    onSaveCopy: (MoeHomeCopy) -> Unit,
    onDismiss: () -> Unit,
) {
    // Keep the current text during dismissal; start a fresh draft only when the sheet opens.
    var draft by remember { mutableStateOf(copy) }
    LaunchedEffect(show) { if (show) draft = copy }
    PagerFormSheet(
        show = show,
        title = YumeTxt.Home.Settings.Title,
        sheetState = sheetState,
        onDismiss = onDismiss,
        onConfirm = {
            onSaveCopy(draft)
            onDismiss()
        },
    ) {
        FormSheetSection(YumeTxt.Home.Settings.Quote) {
            GlasmioTextField(
                value = draft.quote,
                onValueChange = { draft = draft.copy(quote = it) },
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
            )
        }
        FormSheetSection(YumeTxt.Home.Settings.Author) {
            GlasmioTextField(
                value = draft.author,
                onValueChange = { draft = draft.copy(author = it) },
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
            )
        }
    }
}
