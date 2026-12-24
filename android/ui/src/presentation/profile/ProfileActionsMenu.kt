/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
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

package com.github.yumeyucca.yumebox.presentation.profile

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.vector.ImageVector
import com.github.yumeyucca.yumebox.core.locale.currentYumeStrings
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.runtime.api.Profile
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.glass.GlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.render.Backdrop
import io.github.neoruaa.glasmio.ui.GlasmioMenu
import io.github.neoruaa.glasmio.ui.GlasmioMenuItem
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Delete
import top.yukonga.miuix.kmp.icon.symbol.Document
import top.yukonga.miuix.kmp.icon.symbol.Edit
import top.yukonga.miuix.kmp.icon.symbol.Play
import top.yukonga.miuix.kmp.icon.symbol.Refresh
import top.yukonga.miuix.kmp.icon.symbol.Settings
import top.yukonga.miuix.kmp.symbol.VariableSymbol
import top.yukonga.miuix.kmp.symbol.toImageVector

/**
 * One row the card's menu can run. Sealed rather than a lambda per row so the page hands the whole menu back through a
 * single exhaustive `when`, and the menu owns nothing but presentation.
 */
sealed interface ProfileAction {
    data object Toggle : ProfileAction

    data object Edit : ProfileAction

    data object OverrideSettings : ProfileAction

    data object RuntimeConfig : ProfileAction

    data object Update : ProfileAction

    data object Delete : ProfileAction
}

/** The card owns the trigger. Keep the popup mounted until Glasmio has restored its status icon. */
@Composable
fun ProfileActionsMenu(
    anchor: GlasmioMenuAnchorState,
    cardBounds: Rect,
    backdrop: Backdrop,
    profile: Profile,
    isDownloading: Boolean,
    onClosed: (ProfileAction?) -> Unit,
) {
    val strings = currentYumeStrings.Component.ProfileCard
    val canUpdate = profile.type == Profile.Type.Url
    val enabled = !isDownloading
    ConfigCardMenu(anchor, cardBounds, backdrop, if (canUpdate) 6 else 5, onClosed) { menuBackdrop, select ->
        MenuRow(
            text = if (profile.active) strings.Disable else strings.Enable,
            icon = MiuixIcons.Symbol.Play,
            backdrop = menuBackdrop,
            enabled = enabled,
        ) {
            select(ProfileAction.Toggle)
        }
        MenuRow(strings.Edit, MiuixIcons.Symbol.Edit, menuBackdrop, enabled) { select(ProfileAction.Edit) }
        MenuRow(
            text = currentYumeStrings.ProfilesPage.SettingsDialog.SectionOverride,
            icon = MiuixIcons.Symbol.Settings,
            backdrop = menuBackdrop,
            enabled = enabled,
        ) {
            select(ProfileAction.OverrideSettings)
        }
        MenuRow(currentYumeStrings.Editor.Title.RuntimeConfig, MiuixIcons.Symbol.Document, menuBackdrop, enabled) {
            select(ProfileAction.RuntimeConfig)
        }
        if (canUpdate) {
            MenuRow(strings.Update, MiuixIcons.Symbol.Refresh, menuBackdrop, enabled) { select(ProfileAction.Update) }
        }
        MenuRow(strings.Delete, MiuixIcons.Symbol.Delete, menuBackdrop, enabled, destructive = true) {
            select(ProfileAction.Delete)
        }
    }
}

@Composable
fun <T : Any> ConfigCardMenu(
    anchor: GlasmioMenuAnchorState,
    cardBounds: Rect,
    backdrop: Backdrop,
    itemCount: Int,
    onClosed: (T?) -> Unit,
    content: @Composable (Backdrop, (T) -> Unit) -> Unit,
) {
    var expanded by remember { mutableStateOf(true) }
    var pending by remember { mutableStateOf<T?>(null) }
    val finish by rememberUpdatedState(onClosed)
    val badgeBounds = remember(anchor) { anchor.bounds?.takeUnless { it.isEmpty } }

    AppGlassContent(backdrop) {
        GlasmioMenu(
            expanded = expanded,
            onExpandedChange = { expanded = it },
            itemCount = itemCount,
            menuAnchorState = anchor,
            externalAnchorBounds = badgeBounds ?: cardBounds,
            morphFromAnchor = badgeBounds != null,
            anchor = {},
            onClosed = { finish(pending) },
        ) { menuBackdrop, close ->
            val scroll = rememberScrollState()
            Column(Modifier.verticalScroll(scroll, enabled = scroll.maxValue > 0)) {
                content(menuBackdrop) { action ->
                    if (expanded && pending == null) {
                        pending = action
                        close()
                    }
                }
            }
        }
    }
}

@Composable
private fun MenuRow(
    text: String,
    icon: VariableSymbol,
    backdrop: Backdrop,
    enabled: Boolean,
    destructive: Boolean = false,
    onClick: () -> Unit,
) {
    ConfigMenuRow(text, remember(icon) { icon.toImageVector() }, backdrop, enabled, destructive, onClick)
}

@Composable
fun ConfigMenuRow(
    text: String,
    icon: ImageVector,
    backdrop: Backdrop,
    enabled: Boolean = true,
    destructive: Boolean = false,
    onClick: () -> Unit,
) {
    GlasmioMenuItem(
        title = text,
        icon = {
            AppIcon(
                imageVector = icon,
                contentDescription = null,
                modifier = Modifier.size(UiDp.dp20),
                tint = if (destructive) GlasmioTheme.colors.destructive else GlasmioTheme.colors.content,
            )
        },
        enabled = enabled,
        destructive = destructive,
        backdrop = backdrop,
        onClick = onClick,
    )
}
