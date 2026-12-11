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

package com.github.yumeyucca.yumebox.presentation.screen.node

import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.ProxySortMode
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.ListChevronsUpDown
import com.github.yumeyucca.yumebox.presentation.theme.LocalTopBarBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.lucide.ArrowUpDown
import io.github.yumeyucca.lucide.lucide.Gift
import top.yukonga.miuix.kmp.basic.DropdownEntry
import top.yukonga.miuix.kmp.basic.DropdownItem
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.glass.GlassIconDropdownMenu
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Sort1
import top.yukonga.miuix.kmp.symbol.rememberSymbolPainter
import top.yukonga.miuix.kmp.theme.MiuixTheme

internal val NodeSortModes = listOf(ProxySortMode.DEFAULT, ProxySortMode.BY_NAME, ProxySortMode.BY_LATENCY)

/**
 * Everything the "more" menu can offer, as one value.
 *
 * A capability that is absent never renders, and each capability carries its own state together with the callback that
 * changes it, so a caller cannot half-provide one action (the old shape had two nullable callbacks driving a single
 * row, which could disagree) and the menu never repeats `?.invoke`. Row order and labels stay owned by
 * [NodeActionsMenu], not by the caller.
 */
@Immutable
internal data class NodeMenuActions(
    val sortMode: ProxySortMode,
    val onSortSelected: (ProxySortMode) -> Unit,
    /** Entry that opens the providers/routing page. */
    val routing: (() -> Unit)? = null,
)

/**
 * The "more" menu, composed in the page root so its panel can span the page; a bar clips its own contents.
 *
 * Rows are [DropdownItem]s: the sort modes are a `children` page, which Miuix's menu opens over itself.
 */
@Composable
internal fun BoxScope.NodeActionsMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    actions: NodeMenuActions,
    anchor: GlassPopupAnchor,
    anchorContent: @Composable () -> Unit = { NodeMenuGlyph(Yume.ListChevronsUpDown) },
) {
    val routing = actions.routing
    val entries =
        listOf(
            DropdownEntry(
                items =
                    buildList {
                        if (routing != null) {
                            add(
                                DropdownItem(
                                    text = YumeTxt.Providers.TabTitle,
                                    icon = { MenuIcon(Lucide.Gift, it) },
                                    onClick = {
                                        routing()
                                        onDismiss()
                                    },
                                )
                            )
                        }
                        add(
                            DropdownItem(
                                text = YumeTxt.Proxy.Action.Sort,
                                icon = { MenuIcon(Lucide.ArrowUpDown, it) },
                                children =
                                    NodeSortModes.map { mode ->
                                        DropdownItem(
                                            text = mode.displayName,
                                            selected = mode == actions.sortMode,
                                            onClick = {
                                                if (mode != actions.sortMode) actions.onSortSelected(mode)
                                                onDismiss()
                                            },
                                        )
                                    },
                            )
                        )
                    }
            )
        )
    GlassIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = anchor,
        anchorContent = anchorContent,
        entries = entries,
        backdrop = LocalTopBarBackdrop.current ?: glassSurfaceBackdrop(),
    )
}

@Composable
private fun MenuIcon(imageVector: ImageVector, modifier: Modifier) {
    Icon(imageVector, contentDescription = null, modifier = modifier.size(UiDp.dp18))
}

/** The sort modes alone, for the sheet header's sort button. */
@Composable
internal fun BoxScope.NodeSortMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    anchor: GlassPopupAnchor,
    anchorContent: @Composable () -> Unit = {
        Icon(
            painter = rememberSymbolPainter(MiuixIcons.Symbol.Sort1),
            contentDescription = null,
            tint = MiuixTheme.colorScheme.onBackground,
        )
    },
    sortMode: ProxySortMode,
    onSortSelected: (ProxySortMode) -> Unit,
) {
    val entry =
        DropdownEntry(
            items =
                NodeSortModes.map { mode ->
                    DropdownItem(
                        text = mode.displayName,
                        selected = mode == sortMode,
                        onClick = {
                            if (mode != sortMode) onSortSelected(mode)
                            onDismiss()
                        },
                    )
                }
        )
    GlassIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = anchor,
        anchorContent = anchorContent,
        entries = listOf(entry),
        backdrop = LocalTopBarBackdrop.current ?: glassSurfaceBackdrop(),
    )
}

/** The glyph a panel morphs out of: the bar's button and its menu start from the same icon. */
@Composable
private fun NodeMenuGlyph(imageVector: ImageVector) {
    Icon(
        imageVector = imageVector,
        contentDescription = null,
        modifier = Modifier.size(UiDp.dp22),
        tint = MiuixTheme.colorScheme.onSurface,
    )
}
