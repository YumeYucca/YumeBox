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

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.DpSize
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.Check
import com.github.yumeyucca.yumebox.presentation.icon.yume.Close
import com.github.yumeyucca.yumebox.presentation.navigation.LocalDetailNavigator
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import top.yukonga.miuix.kmp.glass.GlassBottomSheet
import top.yukonga.miuix.kmp.glass.GlassBottomSheetDefaults
import top.yukonga.miuix.kmp.layout.BottomSheetDefaults

private val DefaultSheetMargin = DpSize(UiDp.dp24, UiDp.dp16)

@Composable
fun AppBottomSheetCloseAction(
    onClick: () -> Unit,
    enabled: Boolean = true,
    contentDescription: String = YumeTxt.Component.Button.Cancel,
) {
    AppBottomSheetIconAction(
        icon = Yume.Close,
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
        icon = Yume.Check,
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
 * A glass sheet hosted in the pane's root scaffold so it can cover the floating bottom bar.
 *
 * With [AppBottomSheetScroll.Managed], the sheet applies the header padding and body margins inside its scrolling
 * column; [content] receives zero padding. Use [AppBottomSheetScroll.Custom] for a body with its own scroll container,
 * such as a `LazyColumn`, and apply the padding passed to [content] so the first item clears the overlaid header.
 * Managed sheets default to a close button; use `null` for [startAction] to hide it.
 */
@Composable
fun AppBottomSheet(
    show: Boolean,
    title: String,
    onDismissRequest: () -> Unit,
    modifier: Modifier = Modifier,
    scroll: AppBottomSheetScroll = AppBottomSheetScroll.Managed,
    backdrop: AppLayerBackdrop? = glassSurfaceBackdrop(),
    startAction: (@Composable () -> Unit)? =
        if (scroll == AppBottomSheetScroll.Managed) {
            { AppBottomSheetCloseAction(onClick = onDismissRequest) }
        } else null,
    endAction: (@Composable () -> Unit)? = null,
    onDismissFinished: (() -> Unit)? = null,
    insideMargin: DpSize = if (scroll == AppBottomSheetScroll.Managed) DefaultSheetMargin else DpSize.Unspecified,
    interaction: AppBottomSheetInteraction = AppBottomSheetInteraction.Modal,
    content: @Composable (PaddingValues) -> Unit,
) {
    val scrollState = if (scroll == AppBottomSheetScroll.Managed) rememberScrollState() else null
    val sheetMaxWidth =
        if (scrollState != null && LocalDetailNavigator.current != null) Dp.Infinity else BottomSheetDefaults.maxWidth
    val scrollOffset =
        if (scrollState != null) {
            { scrollState.value.toFloat() }
        } else (scroll as? AppBottomSheetScroll.Custom)?.offsetPx

    GlassBottomSheet(
        show = show,
        modifier = modifier,
        backdrop = backdrop?.delegate,
        progressiveBlur = true,
        scrollOffset = scrollOffset,
        title = title,
        startAction =
            if (scrollState == null) startAction
            else
                startAction?.let { action ->
                    { Box(Modifier.padding(start = UiDp.dp12)) { action() } }
                },
        endAction =
            if (scrollState == null) endAction
            else
                endAction?.let { action ->
                    { Box(Modifier.padding(end = UiDp.dp12)) { action() } }
                },
        sheetMaxWidth = sheetMaxWidth,
        insideMargin = if (scrollState != null) DpSize.Zero else insideMargin,
        onDismissRequest = onDismissRequest,
        onDismissFinished = onDismissFinished,
        enableWindowDim = interaction == AppBottomSheetInteraction.Modal,
        enableNestedScroll = interaction == AppBottomSheetInteraction.Modal,
        dragHandleColor =
            if (scrollState != null) AppTheme.scheme.tertiaryContent else BottomSheetDefaults.dragHandleColor(),
    ) { innerPadding ->
        if (scrollState == null) {
            content(innerPadding)
        } else {
            Column(
                modifier =
                    Modifier.fillMaxWidth()
                        .verticalScroll(scrollState)
                        .padding(innerPadding)
                        .padding(horizontal = insideMargin.width)
                        .padding(bottom = insideMargin.height)
            ) {
                content(NoSheetContentPadding)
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
        else Modifier.appPopupAnchor(popupAnchor, cornerRadius = GlassBottomSheetDefaults.ButtonSize / 2)
    AppIconButton(onClick = onClick, modifier = buttonModifier, enabled = enabled, style = AppIconButtonStyle.Glass) {
        AppIcon(
            imageVector = icon,
            contentDescription = contentDescription,
            modifier = if (popupAnchor == null) Modifier else Modifier.appPopupAnchorContent(popupAnchor),
            tint = if (tint == Color.Unspecified) AppTheme.scheme.content else tint,
        )
    }
}
