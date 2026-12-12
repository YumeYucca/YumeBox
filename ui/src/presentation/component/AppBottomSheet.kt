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

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.ScrollState
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.paneTitle
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.DpSize
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.appGlassSurfaceBackdrop
import io.github.neoruaa.glasmio.core.LocalGlassColors
import io.github.neoruaa.glasmio.core.LocalGlassDimensions
import io.github.neoruaa.glasmio.glass.LocalGlassBackdrop
import io.github.neoruaa.glasmio.glass.progressiveBlurBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.layerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberCanvasBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.scrollEdgeContentFade
import io.github.neoruaa.glasmio.scaffold.GlasmioHeaderCollapseDefaults
import io.github.neoruaa.glasmio.ui.GlasmioBottomSheet
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.GlasmioSheetState
import io.github.neoruaa.glasmio.ui.GlasmioSheetSurface
import io.github.neoruaa.glasmio.ui.GlasmioSheetTopToolbar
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

sealed interface AppBottomSheetScroll {
    /** The sheet scrolls a column and tracks the offset for the frosted header. */
    data object Managed : AppBottomSheetScroll

    /** The body owns scrolling and reports its pixel offset for the frosted header. */
    data class Custom(val offsetPx: () -> Float) : AppBottomSheetScroll
}

enum class AppBottomSheetInteraction {
    Modal,
    /** Keeps the caller's own overlay dimming and scroll gestures. */
    Embedded,
}

private val NoSheetContentPadding = PaddingValues(UiDp.dp0)

/**
 * A glass sheet that can cover the floating bottom bar. Embedded sheets leave dimming and scrolling to the caller.
 *
 * With [AppBottomSheetScroll.Managed], the sheet applies the header padding and body margins inside its scrolling
 * column; [content] receives zero padding. Use [AppBottomSheetScroll.Custom] for a body with its own scroll container,
 * such as a `LazyColumn`, and apply the padding passed to [content] so the first item clears the overlaid header.
 * Managed sheets default to a close button; use `null` for [startAction] to hide it. Passing [sheetState] makes the
 * caller the owner of the detent: its [GlasmioSheetState.show] restores that state's detent instead of re-running the
 * content-sized measurement the sheet may have had when it last closed. Without one the sheet owns its state, so its
 * own content sizing stays in charge.
 */
@Composable
fun AppBottomSheet(
    show: Boolean,
    title: String,
    onDismissRequest: () -> Unit,
    modifier: Modifier = Modifier,
    scroll: AppBottomSheetScroll = AppBottomSheetScroll.Managed,
    backdrop: AppLayerBackdrop? = appGlassSurfaceBackdrop(),
    startAction: (@Composable () -> Unit)? =
        if (scroll == AppBottomSheetScroll.Managed) {
            { AppBottomSheetCloseAction(onClick = onDismissRequest) }
        } else null,
    endAction: (@Composable () -> Unit)? = null,
    onDismissFinished: (() -> Unit)? = null,
    insideMargin: DpSize = if (scroll == AppBottomSheetScroll.Managed) DefaultSheetMargin else DpSize.Unspecified,
    interaction: AppBottomSheetInteraction = AppBottomSheetInteraction.Modal,
    sheetState: GlasmioSheetState = rememberGlasmioSheetState(),
    content: @Composable (PaddingValues) -> Unit,
) {
    val scrollState = if (scroll == AppBottomSheetScroll.Managed) rememberScrollState() else null
    val scrollOffset =
        if (scrollState != null) {
            { scrollState.value.toFloat() }
        } else (scroll as? AppBottomSheetScroll.Custom)?.offsetPx

    GlasmioPresentation(show, onDismissFinished) { trackContent ->
            val distance = with(LocalDensity.current) { GlasmioHeaderCollapseDefaults.EnterBreakpoint.toPx() }
            val blurProgress by remember(scrollOffset, distance) {
                derivedStateOf { ((scrollOffset?.invoke() ?: 0f) / distance).coerceIn(0f, 1f) }
            }
            val toolbar: @Composable () -> Unit = {
                GlasmioSheetTopToolbar(title = title, navigation = startAction, actions = { endAction?.invoke() })
            }
            val body: @Composable (PaddingValues) -> Unit = { padding ->
                trackContent()
                SheetBody(scrollState, padding, insideMargin, content)
            }
            when (interaction) {
                AppBottomSheetInteraction.Modal ->
                    GlasmioBottomSheet(
                        visible = show,
                        onDismissRequest = onDismissRequest,
                        modifier = modifier,
                        fitContent = true,
                        title = title,
                        topBar = toolbar,
                        topBarBlurProgress = blurProgress,
                        // Without a caller state the sheet's own content sizing stays in charge: its close restores
                        // the height it measured before hiding.
                        sheetState = sheetState,
                        skipPartiallyExpanded = sheetState.skipPartiallyExpanded,
                    ) {
                        body(LocalGlasmioSheetContentPadding.current)
                    }
                AppBottomSheetInteraction.Embedded ->
                    EmbeddedGlasmioSheet(show, title, onDismissRequest, modifier, blurProgress, toolbar, body)
            }
        }
}

@Composable
private fun SheetBody(
    scrollState: ScrollState?,
    padding: PaddingValues,
    insideMargin: DpSize,
    content: @Composable (PaddingValues) -> Unit,
) {
    if (scrollState == null) {
        if (insideMargin == DpSize.Zero || insideMargin == DpSize.Unspecified) {
            content(padding)
        } else {
            content(
                PaddingValues(
                    start = insideMargin.width,
                    top = padding.calculateTopPadding(),
                    end = insideMargin.width,
                    bottom = padding.calculateBottomPadding() + insideMargin.height,
                )
            )
        }
    } else {
        Column(
            modifier =
                Modifier.fillMaxWidth()
                    .verticalScroll(scrollState)
                    .padding(padding)
                    .padding(horizontal = insideMargin.width)
                    .padding(bottom = insideMargin.height)
        ) {
            content(NoSheetContentPadding)
        }
    }
}

/** The modal presenter owns a dimmed window and nested scroll. Keep embedded chrome in the caller's overlay instead. */
@Composable
private fun EmbeddedGlasmioSheet(
    show: Boolean,
    title: String,
    onDismissRequest: () -> Unit,
    modifier: Modifier,
    blurProgress: Float,
    toolbar: @Composable () -> Unit,
    content: @Composable (PaddingValues) -> Unit,
) {
    BackHandler(enabled = show, onBack = onDismissRequest)
    val visibility = remember { MutableTransitionState(false) }.apply { targetState = show }
    Column(Modifier.fillMaxSize().imePadding()) {
        Spacer(
            Modifier.weight(1f).fillMaxWidth()
                .clickable(interactionSource = null, indication = null, enabled = show, onClick = onDismissRequest)
        )
        AnimatedVisibility(visibleState = visibility, enter = slideInVertically { it }, exit = slideOutVertically { it }) {
            GlasmioSheetSurface(
                modifier = modifier.semantics { paneTitle = title },
                backdrop = rememberCanvasBackdrop(LocalGlassColors.current.groupedBackground),
                interactive = false,
                applyDragScale = false,
            ) {
                val backdrop = rememberLayerBackdrop()
                val headerHeight = UiDp.dp12 + UiDp.dp54
                Box(
                    Modifier.fillMaxWidth().navigationBarsPadding().layerBackdrop(backdrop)
                        .scrollEdgeContentFade(blurProgress, headerHeight)
                ) {
                    content(PaddingValues(top = headerHeight))
                }
                Box(
                    Modifier.fillMaxWidth()
                        .height(headerHeight + UiDp.dp32)
                        .progressiveBlurBackdrop(backdrop, blurProgress)
                )
                Box(Modifier.padding(top = UiDp.dp12)) {
                    CompositionLocalProvider(LocalGlassBackdrop provides backdrop, content = toolbar)
                }
            }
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
