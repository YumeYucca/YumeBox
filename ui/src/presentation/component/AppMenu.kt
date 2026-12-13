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

import androidx.compose.foundation.layout.BoxScope
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import io.github.neoruaa.glasmio.glass.LocalBlurBackdrop
import io.github.neoruaa.glasmio.glass.render.Backdrop
import top.yukonga.miuix.kmp.basic.DropdownEntry
import top.yukonga.miuix.kmp.basic.DropdownItem
import top.yukonga.miuix.kmp.glass.GlassIconDropdownMenu
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.glass.glassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchorContent
import top.yukonga.miuix.kmp.glass.rememberGlassPopupAnchor

/** An anchored glass menu's geometry handle; the library tracks the composable it is attached to. */
@Stable class AppPopupAnchor internal constructor(internal val delegate: GlassPopupAnchor)

@Composable
fun rememberAppPopupAnchor(): AppPopupAnchor {
    val anchor = rememberGlassPopupAnchor()
    return remember(anchor) { AppPopupAnchor(anchor) }
}

/** Attaches [anchor] to the pressed surface and sizes the morph origin to [cornerRadius]. */
fun Modifier.appPopupAnchor(
    anchor: AppPopupAnchor,
    cornerRadius: Dp,
    floating: Boolean = false,
): Modifier = glassPopupAnchor(anchor = anchor.delegate, cornerRadius = cornerRadius, floating = floating)

/** Marks the glyph a menu morphs out of, so the popup starts from this content. */
fun Modifier.appPopupAnchorContent(anchor: AppPopupAnchor): Modifier = glassPopupAnchorContent(anchor.delegate)

object AppGlassDefaults {
    /** Side length of a top-bar glass button; the anchored menu uses half of it as its morph radius. */
    val ButtonSize: Dp = GlassTopAppBarDefaults.ButtonSize
}

/** One entry of a glass dropdown menu. [children] makes it a submenu. */
@Immutable
data class AppMenuItem(
    val text: String,
    val onClick: (() -> Unit)? = null,
    val selected: Boolean = false,
    val enabled: Boolean = true,
    val summary: String? = null,
    val icon: (@Composable (Modifier) -> Unit)? = null,
    val children: List<AppMenuItem> = emptyList(),
)

/** A group of menu items separated by the library's divider. */
@Immutable
data class AppDropdownEntry(
    val items: List<AppMenuItem>,
    val enabled: Boolean = true,
)

private fun AppMenuItem.toDropdownItem(): DropdownItem =
    DropdownItem(
        text = text,
        enabled = enabled,
        selected = selected,
        onClick = onClick,
        icon = icon,
        summary = summary,
        children = children.map { it.toDropdownItem() },
    )

private fun AppDropdownEntry.toDropdownEntry(): DropdownEntry =
    DropdownEntry(items = items.map { it.toDropdownItem() }, enabled = enabled)

/**
 * The anchored glass dropdown: the icon in [anchorContent] morphs into a menu of [entries]. The anchor must also be
 * attached to the pressed control with [appPopupAnchor]/[appPopupAnchorContent]. The menu samples the page recording by
 * default, like every other modal surface.
 */
@Composable
fun BoxScope.AppIconDropdownMenu(
    show: Boolean,
    onDismissRequest: () -> Unit,
    anchor: AppPopupAnchor,
    anchorContent: @Composable () -> Unit,
    entries: List<AppDropdownEntry>,
    backdrop: Backdrop? = LocalBlurBackdrop.current,
) {
    GlassIconDropdownMenu(
        show = show,
        onDismissRequest = onDismissRequest,
        anchor = anchor.delegate,
        anchorContent = anchorContent,
        entries = entries.map { it.toDropdownEntry() },
        backdrop = rememberMiuixBackdrop(backdrop),
    )
}
