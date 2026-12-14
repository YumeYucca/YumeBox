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

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.SizeTransform
import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.semantics.hideFromAccessibility
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.DpSize
import androidx.compose.ui.unit.IntSize
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.core.LocalGlassColors
import io.github.neoruaa.glasmio.core.LocalGlassDimensions
import io.github.neoruaa.glasmio.ui.GlasmioBottomSheet
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
import io.github.neoruaa.glasmio.ui.GlasmioTopBar
import io.github.neoruaa.glasmio.ui.LocalGlasmioSheetContentPadding
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.X

private val DefaultSheetMargin = DpSize(UiDp.dp24, UiDp.dp16)

@Composable
fun AppBottomSheetCloseAction(
    onClick: () -> Unit,
    enabled: Boolean = true,
    contentDescription: String = YumeTxt.Component.Button.Cancel,
) {
    AppBottomSheetIconAction(
        icon = Lucide.X,
        contentDescription = contentDescription,
        onClick = onClick,
        enabled = enabled,
    )
}

@Composable
fun AppBottomSheetConfirmAction(
    onClick: () -> Unit,
    enabled: Boolean = true,
    contentDescription: String = YumeTxt.Component.Button.Confirm,
) {
    AppBottomSheetIconAction(
        icon = Lucide.Check,
        contentDescription = contentDescription,
        onClick = onClick,
        enabled = enabled,
    )
}

private val SheetSizeSpec = spring<IntSize>(dampingRatio = 1f, stiffness = 320f, visibilityThreshold = IntSize(1, 1))

/**
 * Glasmio samples the page behind its dialog. Keep the pinned header outside the clipped scroll viewport.
 *
 * [busyCompact] collapses the body and sizes the sheet to the busy panel. Use it when an operation leaves nothing
 * useful to look at; the default keeps the body measured so the sheet does not resize.
 */
@Composable
fun AppBottomSheet(
    show: Boolean,
    title: String,
    onDismissRequest: () -> Unit,
    modifier: Modifier = Modifier,
    startAction: (@Composable () -> Unit)? = { AppBottomSheetCloseAction(onClick = onDismissRequest) },
    endAction: (@Composable () -> Unit)? = null,
    tabs: (@Composable () -> Unit)? = null,
    onDismissFinished: (() -> Unit)? = null,
    insideMargin: DpSize = DefaultSheetMargin,
    sheetState: GlasmioSheetState = rememberGlasmioSheetState(),
    fitContent: Boolean = sheetState.skipPartiallyExpanded,
    scrollable: Boolean = true,
    dismissible: Boolean = true,
    busy: Boolean = false,
    busyCompact: Boolean = false,
    busyText: String? = null,
    busyContent: (@Composable () -> Unit)? = null,
    content: @Composable () -> Unit,
) {
    GlasmioPresentation(show, onDismissFinished) { trackContent ->
        GlasmioBottomSheet(
            visible = show,
            onDismissRequest = onDismissRequest,
            modifier = modifier,
            fitContent = fitContent || busyCompact,
            title = title,
            sheetState = sheetState,
            skipPartiallyExpanded = sheetState.skipPartiallyExpanded,
            dismissOnClickOutside = dismissible,
            dismissOnBackPress = dismissible,
            topBar = {
                Column {
                    GlasmioTopBar(title = title, navigation = startAction, actions = { endAction?.invoke() })
                    tabs?.invoke()
                }
            },
        ) {
            trackContent()
            val viewport =
                when {
                    busyCompact -> Modifier.fillMaxWidth()
                    !fitContent -> Modifier.fillMaxSize()
                    else -> Modifier.fillMaxWidth().animateContentSize(SheetSizeSpec)
                }
            Box(viewport.padding(LocalGlasmioSheetContentPadding.current).clipToBounds()) {
                if (busyCompact) {
                    // One size animation owns both directions. Keep the outgoing body until its fade finishes.
                    AnimatedContent(
                        targetState = busy,
                        transitionSpec = {
                            val enter =
                                if (targetState) {
                                    slideInHorizontally(tween(300, easing = FastOutSlowInEasing)) { it } +
                                        fadeIn(tween(240))
                                } else {
                                    slideInHorizontally(tween(260, easing = FastOutSlowInEasing)) { -it / 3 } +
                                        fadeIn(tween(200))
                                }
                            val exit =
                                if (targetState) {
                                    slideOutHorizontally(tween(260, easing = FastOutSlowInEasing)) { -it / 3 } +
                                        fadeOut(tween(200))
                                } else {
                                    slideOutHorizontally(tween(300, easing = FastOutSlowInEasing)) { it } +
                                        fadeOut(tween(240))
                                }
                            (enter togetherWith exit) using
                                SizeTransform(clip = false) { _, _ ->
                                    tween(300, easing = FastOutSlowInEasing)
                                }
                        },
                        label = "sheet_compact_progress",
                    ) { loading ->
                        if (loading) {
                            Box(
                                Modifier.fillMaxWidth().padding(vertical = UiDp.dp12),
                                contentAlignment = Alignment.Center,
                            ) {
                                if (busyContent != null) busyContent() else SheetProgress(busyText)
                            }
                        } else {
                            val body = if (scrollable) Modifier.verticalScroll(rememberScrollState()) else Modifier
                            val form = if (fitContent) Modifier else Modifier.fillMaxHeight()
                            Column(
                                form
                                    .fillMaxWidth()
                                    .then(body)
                                    .padding(horizontal = insideMargin.width)
                                    .padding(bottom = insideMargin.height)
                            ) {
                                content()
                            }
                        }
                    }
                    if (busy)
                        Box(
                            Modifier.matchParentSize().pointerInput(Unit) {
                                awaitPointerEventScope { while (true) awaitPointerEvent() }
                            }
                        )
                } else {
                    val busyAlpha =
                        animateFloatAsState(
                            targetValue = if (busy) 1f else 0f,
                            animationSpec = tween(140),
                            label = "sheet_busy_alpha",
                        )
                    val showBusyOverlay by remember { derivedStateOf { busy || busyAlpha.value > 0f } }
                    val body = if (scrollable) Modifier.verticalScroll(rememberScrollState()) else Modifier
                    Column(
                        Modifier.fillMaxWidth()
                            .then(body)
                            .padding(horizontal = insideMargin.width)
                            .padding(bottom = insideMargin.height)
                            // Keep the measured body readable under the spinner instead of fading it to an empty
                            // sheet, so an operation never looks like a list that emptied and came back.
                            .graphicsLayer { alpha = 1f - busyAlpha.value * 0.65f }
                            .semantics { if (busy) hideFromAccessibility() }
                    ) {
                        content()
                    }
                    if (showBusyOverlay) {
                        // Preserve the measured form while blocking taps and drags during an operation.
                        Box(
                            Modifier.matchParentSize()
                                .graphicsLayer { alpha = busyAlpha.value }
                                .pointerInput(Unit) {
                                    awaitPointerEventScope {
                                        while (true) awaitPointerEvent()
                                    }
                                },
                            contentAlignment = Alignment.Center,
                        ) {
                            if (busyContent != null) busyContent() else SheetProgress(busyText)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun SheetProgress(text: String?) {
    Column(
        modifier = Modifier.padding(horizontal = UiDp.dp16),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(UiDp.dp16),
    ) {
        AppProgress()
        if (text != null) {
            AppText(
                text = text,
                color = LocalGlassColors.current.content,
                textAlign = androidx.compose.ui.text.style.TextAlign.Center,
                maxLines = 2,
                overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
            )
        }
    }
}

/** A sheet side action that inherits the sheet header's glass material. */
@Composable
fun AppBottomSheetIconAction(
    icon: ImageVector,
    contentDescription: String,
    onClick: () -> Unit,
    enabled: Boolean = true,
    tint: Color = Color.Unspecified,
    popupAnchor: AppPopupAnchor? = null,
) {
    val buttonModifier =
        if (popupAnchor == null) Modifier
        else {
            val size = LocalGlassDimensions.current.iconButtonSize
            Modifier.appPopupAnchor(popupAnchor, cornerRadius = size / 2)
        }
    GlasmioIconButton(onClick = onClick, modifier = buttonModifier, enabled = enabled) {
        AppIcon(
            imageVector = icon,
            contentDescription = contentDescription,
            modifier = if (popupAnchor == null) Modifier else Modifier.appPopupAnchorContent(popupAnchor),
            tint = if (tint != Color.Unspecified) tint else LocalGlassColors.current.content,
        )
    }
}
