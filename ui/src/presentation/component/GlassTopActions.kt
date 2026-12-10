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

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.blur.LayerBackdrop
import top.yukonga.miuix.kmp.glass.GlassIconButton
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchor
import top.yukonga.miuix.kmp.glass.glassPopupAnchorContent
import top.yukonga.miuix.kmp.symbol.VariableSymbol
import top.yukonga.miuix.kmp.symbol.rememberSymbolPainter
import top.yukonga.miuix.kmp.theme.MiuixTheme

/** NexioSchedule top-bar chrome sizing: 42dp containers carrying 22dp icons. */
object GlassTopActionDefaults {
    val ContainerSize = UiDp.dp42
    val IconSize = UiDp.dp22

    /** Gap between the icons sharing one action container. */
    val PillIconGap = UiDp.dp14
}

/** One tappable action inside a frosted top-bar container. */
data class GlassTopAction(
    val icon: ImageVector,
    val contentDescription: String,
    val onClick: () -> Unit,
    val modifier: Modifier = Modifier,
    val iconModifier: Modifier = Modifier,
    /** Icon tint override; [Color.Unspecified] keeps the chrome's own on-surface tint. */
    val tint: Color = Color.Unspecified,
    /**
     * Menu hosted by this button. Declaring it here keeps the menu next to the action that opens it, so the pill never
     * has to guess which overlay slot belongs to which icon.
     */
    val popup: (@Composable () -> Unit)? = null,
    /**
     * Anchor [popup] is placed against. The button binds itself to it, so call sites no longer have to hand-wire
     * `glassPopupAnchor` on [modifier] and `glassPopupAnchorContent` on [iconModifier].
     */
    val anchor: GlassPopupAnchor? = null,
)

/**
 * The glyph an anchored top-bar action keeps showing while its popup is collapsed into the button. Shared so the anchor
 * an icon hands to [GlassPopupHost] cannot drift in size or tint from the glyph every menu redraws in its own header.
 */
@Composable
fun GlassTopActionAnchorIcon(imageVector: ImageVector) {
    Icon(
        imageVector = imageVector,
        contentDescription = null,
        modifier = Modifier.size(GlassTopActionDefaults.IconSize),
        tint = MiuixTheme.colorScheme.onSurface,
    )
}

/** The same anchor glyph for Miuix's variable symbol set, which has no [ImageVector] form. */
@Composable
fun GlassTopActionAnchorIcon(symbol: VariableSymbol) {
    Icon(
        painter = rememberSymbolPainter(symbol),
        contentDescription = null,
        modifier = Modifier.size(GlassTopActionDefaults.IconSize),
        tint = MiuixTheme.colorScheme.onSurface,
    )
}

/** Binds this button's bounds to its own [GlassTopAction.anchor], so its menu grows out of the button. */
private val GlassTopAction.anchorModifier: Modifier
    get() =
        anchor?.let {
            Modifier.glassPopupAnchor(
                anchor = it,
                cornerRadius = GlassTopActionDefaults.IconSize / 2,
                floating = true,
            )
        } ?: Modifier

/** Draws the collapsed glyph that [GlassPopupHost] morphs out of, when this button owns a menu. */
private val GlassTopAction.anchorIconModifier: Modifier
    get() = anchor?.let { Modifier.glassPopupAnchorContent(it) } ?: Modifier

/**
 * NexioSchedule-style frosted top-bar actions: two or more icons share one capsule pill, single icons stand in their
 * own circles (the reference topbar's pill+circle chrome).
 *
 * The chrome itself is Miuix's own [GlassIconButton]: inside a `GlassTopAppBar` actions slot it inherits the bar's
 * material, stroke, fill and shadow, and the library keeps the button's collapse surface wired to the action's own
 * [GlassTopAction.anchor] — the app no longer has to build that surface by hand.
 */
@Composable
fun GlassTopActionPill(
    actions: List<GlassTopAction>,
    backdrop: LayerBackdrop?,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier,
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(GlassTopActionDefaults.PillIconGap),
    ) {
        actions.forEach { action -> PillActionSlot(action) { GlassIconTopAction(action, backdrop) } }
    }
}

/**
 * Single frosted circle button, the one-icon variant of [GlassTopActionPill]'s chrome.
 */
@Composable
fun GlassTopIconButton(
    action: GlassTopAction,
    backdrop: LayerBackdrop?,
    modifier: Modifier = Modifier,
) {
    GlassIconTopAction(action, backdrop, modifier)
}

/** One action rendered as Miuix's glass icon button, carrying its own [GlassTopAction.popup] slot. */
@Composable
private fun GlassIconTopAction(
    action: GlassTopAction,
    backdrop: LayerBackdrop?,
    modifier: Modifier = Modifier,
) {
    GlassIconButton(
        onClick = action.onClick,
        // [GlassTopAction.modifier] belongs to the action, so it survives both the pill and the one-icon path.
        modifier = action.modifier.then(modifier).then(action.anchorModifier),
        backdrop = backdrop,
        size = GlassTopActionDefaults.ContainerSize,
    ) {
        Icon(
            imageVector = action.icon,
            contentDescription = action.contentDescription,
            modifier =
                Modifier.size(GlassTopActionDefaults.IconSize)
                    .then(action.iconModifier)
                    .then(action.anchorIconModifier),
            tint = action.tint.takeOr(MiuixTheme.colorScheme.onSurface),
        )
    }
}

/**
 * One button of the pill together with the menu it hosts. The menu is painted in the same slot as its own button, so an
 * action carries its menu instead of the pill juggling parallel index lists.
 */
@Composable
private fun PillActionSlot(action: GlassTopAction, icon: @Composable () -> Unit) {
    Box {
        icon()
        action.popup?.let { popup -> Box(Modifier.matchParentSize()) { popup() } }
    }
}

/** [fallback] unless this colour carries an explicit tint. */
private fun Color.takeOr(fallback: Color): Color = if (this == Color.Unspecified) fallback else this
