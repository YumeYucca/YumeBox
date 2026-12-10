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

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.DpSize
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalGlassBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.basic.IconButton
import top.yukonga.miuix.kmp.blur.layerBackdrop
import top.yukonga.miuix.kmp.glass.GlassBottomSheet
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Close1
import top.yukonga.miuix.kmp.icon.symbol.Ok
import top.yukonga.miuix.kmp.layout.BottomSheetDefaults
import top.yukonga.miuix.kmp.symbol.VariableSymbol
import top.yukonga.miuix.kmp.symbol.rememberSymbolPainter
import top.yukonga.miuix.kmp.theme.MiuixTheme

object AppBottomSheetDefaults {

    val InsideMargin = DpSize(UiDp.dp24, UiDp.dp16)

    @Composable fun backgroundColor(): Color = MiuixTheme.colorScheme.surface

    @Composable fun dragHandleColor(): Color = MiuixTheme.colorScheme.onSurfaceVariantActions
}

data class AppBottomSheetAction(
    val icon: VariableSymbol,
    val contentDescription: String,
    val enabled: Boolean = true,
    val tint: Color = Color.Unspecified,
    val onClick: () -> Unit,
)

@Composable
fun AppBottomSheetIconAction(action: AppBottomSheetAction) {
    SheetHeaderIconButton(
        icon = action.icon,
        contentDescription = action.contentDescription,
        onClick = action.onClick,
        enabled = action.enabled,
        tint = action.tint,
    )
}

@Composable
fun AppBottomSheetCloseAction(
    onClick: () -> Unit,
    enabled: Boolean = true,
    contentDescription: String = YumeTxt.Component.Button.Cancel,
) {
    AppBottomSheetIconAction(
        action =
            AppBottomSheetAction(
                icon = MiuixIcons.Symbol.Close1,
                contentDescription = contentDescription,
                enabled = enabled,
                onClick = onClick,
            )
    )
}

@Composable
fun AppBottomSheetConfirmAction(
    onClick: () -> Unit,
    enabled: Boolean = true,
    contentDescription: String = YumeTxt.Component.Button.Confirm,
) {
    AppBottomSheetIconAction(
        action =
            AppBottomSheetAction(
                icon = MiuixIcons.Symbol.Ok,
                contentDescription = contentDescription,
                enabled = enabled,
                onClick = onClick,
            )
    )
}

/**
 * 通用底部弹窗:librar 的标准 `GlassBottomSheet` —— 拖拽条、标题行(标题居中、两侧动作)、圆角与内缩全部交给库。
 *
 * [content] 始终渲染在 `Column(verticalScroll(rememberScrollState()))` 内,因此内容里不能放高度不受限的懒加载列表: `LazyColumn` 套在
 * `verticalScroll` 里会抛 "Vertically scrollable component was measured with an infinity maximum height constraints"。
 * 需要列表时给列表一个上界,例如 `Modifier.heightIn(max = 360.dp)`(WifiAutomationSheets 的用法)。
 *
 * [startAction] 默认就是关闭按钮(`AppBottomSheetCloseAction([onDismissRequest])`);需要别的起始动作才传自己的 lambda,完全不需要时传 `null`。
 *
 * 尺寸/退场参数除 [insideMargin] 与 [defaultWindowInsetsPadding] 外不透传:没有任何调用点需要它们。确实需要时直接用 `GlassBottomSheet`。
 */
@Composable
fun AppActionBottomSheet(
    show: Boolean,
    title: String,
    onDismissRequest: () -> Unit,
    modifier: Modifier = Modifier,
    startAction: (@Composable () -> Unit)? = { AppBottomSheetCloseAction(onClick = onDismissRequest) },
    endAction: (@Composable () -> Unit)? = null,
    onDismissFinished: (() -> Unit)? = null,
    insideMargin: DpSize = AppBottomSheetDefaults.InsideMargin,
    defaultWindowInsetsPadding: Boolean = true,
    content: @Composable () -> Unit,
) {
    val sheetColor = AppBottomSheetDefaults.backgroundColor()
    // Dual-pane shell: each pane has its own root Scaffold. Rendering in that root lets sheets
    // cover the floating bottom bar while staying inside the left (or right) pane bounds.
    val inSplitShell = LocalDetailNavigator.current != null
    // Fill the pane Scaffold width rather than a centered phone card.
    val sheetMaxWidth = if (inSplitShell) Dp.Infinity else BottomSheetDefaults.maxWidth
    // Glass children inside the content sample the sheet surface, so it has to be recorded here.
    val sheetContentBackdrop = rememberSurfaceBackdrop(containerColor = sheetColor)

    // The panel does not sample the page (backdrop = null): it paints the opaque container colour,
    // which is what the reference sheet does ("弹窗本体不做壁纸玻璃模糊，纯实色").
    GlassBottomSheet(
        show = show,
        modifier = modifier,
        backdrop = null,
        containerColor = sheetColor,
        title = title,
        startAction = startAction,
        endAction = endAction,
        cornerRadius = BottomSheetDefaults.cornerRadius,
        sheetMaxWidth = sheetMaxWidth,
        insideMargin = insideMargin,
        onDismissRequest = onDismissRequest,
        onDismissFinished = onDismissFinished,
        defaultWindowInsetsPadding = defaultWindowInsetsPadding,
        dragHandleColor = AppBottomSheetDefaults.dragHandleColor(),
    ) {
        CompositionLocalProvider(LocalGlassBackdrop provides sheetContentBackdrop) {
            // The content column scrolls itself and wraps up to the sheet's max height. The sheet
            // column is not scrollable, so a tall non-lazy form (add profile, settings) would
            // otherwise be clipped with no way to reach the cut-off fields — especially with the IME
            // consuming half the window. The horizontal inset is the library's [insideMargin].
            Column(
                modifier =
                    Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).layerBackdrop(sheetContentBackdrop)
            ) {
                content()
            }
        }
    }
}

/** A sheet side action using Miuix's standard icon button and symbol. */
@Composable
fun SheetHeaderIconButton(
    icon: VariableSymbol,
    contentDescription: String,
    onClick: () -> Unit,
    enabled: Boolean = true,
    tint: Color = Color.Unspecified,
    iconModifier: Modifier = Modifier,
) {
    IconButton(
        onClick = onClick,
        enabled = enabled,
    ) {
        Icon(
            painter = rememberSymbolPainter(icon),
            contentDescription = contentDescription,
            modifier = iconModifier,
            tint = (if (tint == Color.Unspecified) MiuixTheme.colorScheme.onBackground else tint).let {
                if (enabled) it else it.copy(alpha = it.alpha * AppTheme.opacity.disabled)
            },
        )
    }
}
