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

import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.invisibleToUser
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.glass.LocalBlurBackdrop
import io.github.neoruaa.glasmio.ui.GlasmioBottomSheet
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
import io.github.neoruaa.glasmio.ui.GlasmioSheetValue
import io.github.neoruaa.glasmio.ui.GlasmioTopBar
import io.github.neoruaa.glasmio.ui.LocalGlasmioSheetContentPadding
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.X
import top.yukonga.miuix.kmp.basic.InfiniteProgressIndicator
import top.yukonga.miuix.kmp.theme.MiuixTheme

private val FormSizeSpec = spring<IntSize>(dampingRatio = 1f, stiffness = 320f, visibilityThreshold = IntSize(1, 1))

/**
 * The dialog samples the pager. Glasmio records the sheet body separately for its pinned toolbar.
 *
 * [partiallyExpanded] opens at the medium detent so the sheet can be dragged up to large; otherwise it sizes to its
 * content. [endActions] add trailing header actions before the confirm check. [tabs] sit under the top bar, as the home
 * editor's segmented control does, so they stay pinned while the body scrolls. [confirmEnabled] keeps the confirm check
 * visible but disabled instead of removing it, so an unmet form condition never makes the header action disappear.
 * [keepContentWhileBusy] leaves [content] mounted under a spinner overlay instead of swapping it out, so a busy
 * round-trip never resizes the sheet.
 */
@Composable
internal fun PagerFormSheet(
    show: Boolean,
    title: String,
    onDismiss: () -> Unit,
    onConfirm: (() -> Unit)?,
    confirmEnabled: Boolean = true,
    busy: Boolean = false,
    partiallyExpanded: Boolean = false,
    sheetState: GlasmioSheetState? = rememberGlasmioSheetState(skipPartiallyExpanded = !partiallyExpanded),
    keepContentWhileBusy: Boolean = false,
    endActions: (@Composable () -> Unit)? = null,
    tabs: (@Composable () -> Unit)? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    AppGlassContent(backdrop = LocalBlurBackdrop.current) {
        val state =
            remember(sheetState, partiallyExpanded, show) {
                // Busy drops the content-sized detent so a fetch shows on the large presentation; a caller's large
                // detent state serves both, and one that switched detents mid-presentation gets a fresh state.
                sheetState?.takeIf { it.skipPartiallyExpanded }
                    ?: GlasmioSheetState(
                        skipPartiallyExpanded = !partiallyExpanded,
                        confirmValueChange = { it != GlasmioSheetValue.Hidden || !busy || !show },
                    )
            }
        GlasmioBottomSheet(
            visible = show,
            title = title,
            sheetState = state,
            skipPartiallyExpanded = !partiallyExpanded,
            fitContent = !partiallyExpanded,
            onDismissRequest = onDismiss,
            dismissOnClickOutside = !busy,
            dismissOnBackPress = !busy,
            topBar = {
                Column {
                    GlasmioTopBar(
                        title = title,
                        navigation = {
                            if (!busy) {
                                GlasmioIconButton(onClick = onDismiss) {
                                    AppIcon(Lucide.X, YumeTxt.Component.Button.Cancel, tint = GlasmioTheme.colors.content)
                                }
                            }
                        },
                        actions = {
                            if (!busy) {
                                endActions?.invoke()
                                if (onConfirm != null) {
                                    GlasmioIconButton(onClick = onConfirm, enabled = confirmEnabled) {
                                        AppIcon(
                                            Lucide.Check,
                                            YumeTxt.Component.Button.Confirm,
                                            tint = GlasmioTheme.colors.content,
                                        )
                                    }
                                }
                            }
                        },
                    )
                    tabs?.invoke()
                }
            },
        ) {
            val size = if (partiallyExpanded) Modifier else Modifier.animateContentSize(FormSizeSpec)
            Box(
                Modifier.fillMaxWidth()
                    .then(size)
                    .padding(LocalGlasmioSheetContentPadding.current)
                    .clipToBounds()
            ) {
                Column(
                    modifier =
                        Modifier.fillMaxWidth()
                            .verticalScroll(rememberScrollState())
                            .padding(12.dp)
                            .semantics { if (keepContentWhileBusy && busy) invisibleToUser() },
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                    content = content,
                )
                if (keepContentWhileBusy && busy) {
                    // The retained content stays visible but inert: the spinner consumes its own taps and drags, so a
                    // form behind it can neither be edited nor scrolled under the user's finger mid-operation.
                    Box(
                        Modifier.matchParentSize()
                            .background(GlasmioTheme.colors.groupedBackground)
                            .semantics { invisibleToUser() }
                            .pointerInput(Unit) {
                                awaitPointerEventScope {
                                    while (true) awaitPointerEvent()
                                }
                            },
                        contentAlignment = Alignment.Center,
                    ) {
                        InfiniteProgressIndicator(color = MiuixTheme.colorScheme.onBackground)
                    }
                }
            }
        }
    }
}

@Composable
internal fun FormSheetSection(title: String, content: @Composable ColumnScope.() -> Unit) {
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        AppText(
            text = title,
            style = GlasmioTheme.textStyles.subheadline.copy(fontWeight = FontWeight.Normal),
            color = GlasmioTheme.colors.secondaryContent,
            modifier = Modifier.padding(top = 12.dp, start = 16.dp, end = 16.dp).semantics { heading() },
        )
        GlasmioGroupedList(content = content)
    }
}

@Composable
internal fun FormSheetEntry(title: String, icon: ImageVector, onClick: () -> Unit) {
    GlasmioListRow(
        title = title,
        leading = { AppIcon(icon, null, modifier = Modifier.size(22.dp), tint = GlasmioTheme.colors.accent) },
        onClick = onClick,
        showDisclosure = false,
    )
}
