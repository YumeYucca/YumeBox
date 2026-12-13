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

package com.github.yumeyucca.yumebox.presentation.search

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import io.github.neoruaa.glasmio.ui.GlasmioSearchToolbar
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.Search
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * Presentation state of one screen's page search: whether the Glasmio search toolbar is docked at the page bottom.
 *
 * The query is *controlled*: it stays where the screen already keeps it (a `ViewModel` or a `rememberSaveable`);
 * this class only owns the open/closed phase and the toolbar's focus.
 */
@Stable
class PageSearchState internal constructor() {
    var isActive by mutableStateOf(false)
        private set

    internal val focusRequester = FocusRequester()

    /** Opens the search toolbar from the top bar action. */
    fun open() {
        isActive = true
    }

    /** Closes the search toolbar; the owner clears the query it controlled. */
    fun close() {
        isActive = false
    }
}

@Composable fun rememberPageSearchState(): PageSearchState = remember { PageSearchState() }

/** The top bar's search action; re-focuses the docked toolbar when search is already open. */
@Composable
fun PageSearchState.SearchAction(contentDescription: String, enabled: Boolean = true) {
    val keyboard = LocalSoftwareKeyboardController.current
    AppBarIconButton(
        enabled = enabled,
        onClick = {
            if (isActive) {
                focusRequester.requestFocus()
                keyboard?.show()
            } else {
                open()
            }
        },
    ) {
        AppIcon(imageVector = Lucide.Search, contentDescription = contentDescription)
    }
}

/**
 * Docks [GlasmioSearchToolbar] over the page content while [PageSearchState.isActive].
 *
 * The internal [TextFieldValue] carries the selection the user is editing; [query] remains the source of truth and
 * resets it whenever the owner changes the query from outside. Closing keeps the query until the exit animation
 * settles, so the list does not swap back underneath the disappearing field.
 */
@Composable
fun PageSearchState.PageSearchLayout(
    query: String,
    onQueryChange: (String) -> Unit,
    placeholder: String,
    modifier: Modifier = Modifier,
) {
    val focusManager = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current
    val scope = rememberCoroutineScope()
    val currentOnQueryChange by rememberUpdatedState(onQueryChange)
    var input by remember { mutableStateOf(TextFieldValue(query, TextRange(query.length))) }
    var pendingClear by remember { mutableStateOf<Job?>(null) }

    LaunchedEffect(query) {
        if (input.text != query) input = TextFieldValue(query, TextRange(query.length))
    }

    // Reopening during the exit cancels the clear: the query never left, so the field and list stay in sync.
    LaunchedEffect(isActive) {
        if (isActive) {
            pendingClear?.cancel()
            pendingClear = null
        }
    }

    fun dismiss() {
        close()
        focusManager.clearFocus(force = true)
        keyboard?.hide()
        pendingClear?.cancel()
        pendingClear =
            scope.launch {
                delay(SearchExitMillis)
                input = TextFieldValue()
                currentOnQueryChange("")
            }
    }

    BackHandler(enabled = isActive) { dismiss() }

    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.BottomCenter) {
        AnimatedVisibility(
            visible = isActive,
            enter = fadeIn(tween(160)) + slideInVertically(tween(160)) { it / 2 },
            exit = fadeOut(tween(120)) + slideOutVertically(tween(120)) { it / 2 },
        ) {
            AppGlassContent {
                GlasmioSearchToolbar(
                    query = input,
                    onQueryChange = {
                        input = it
                        currentOnQueryChange(it.text)
                    },
                    onSearch = {
                        focusManager.clearFocus(force = true)
                        keyboard?.hide()
                    },
                    onCancel = { dismiss() },
                    cancelLabel = YumeTxt.Component.Button.Cancel,
                    placeholder = placeholder,
                    autoFocus = true,
                    focusRequester = focusRequester,
                    modifier =
                        modifier
                            .fillMaxWidth()
                            .imePadding()
                            .navigationBarsPadding()
                            .padding(horizontal = 8.dp, vertical = 12.dp),
                )
            }
        }
    }
}

/** Height a page list appends to its bottom padding while the docked search pill is open. */
val SearchClearance: Dp = 80.dp

/** Exit fade/slide (120 ms); the query clears after it settles so the list cannot swap under the field. */
private const val SearchExitMillis = 180L

/** Reserves the docked toolbar's height at the end of a page list while search is open. */
fun LazyListScope.pageSearchClearance(visible: Boolean) {
    if (visible) item(key = "search-clearance") { Spacer(Modifier.height(SearchClearance)) }
}
