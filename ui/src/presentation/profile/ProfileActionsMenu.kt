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

import androidx.compose.foundation.layout.BoxScope
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.graphics.Color
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppPopupAnchor
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import com.github.yumeyucca.yumebox.runtime.api.Profile
import top.yukonga.miuix.kmp.glass.GlassPopupItem
import top.yukonga.miuix.kmp.glass.GlassTransformPopup
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Delete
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

    data object Update : ProfileAction

    data object Delete : ProfileAction
}

/**
 * A profile's action menu.
 *
 * The page composes it at its root — the menu draws page-sized layers, and the card it belongs to sits inside a
 * scrolling list that would clip them. The panel morphs out of the card's read-only status icon [anchor].
 *
 * [GlassPopupItem] applies the destructive color to both the delete icon and its label.
 */
@Composable
fun BoxScope.ProfileActionsMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    anchor: AppPopupAnchor,
    profile: Profile?,
    isDownloading: Boolean,
    onAction: (Profile, ProfileAction) -> Unit,
) {
    val strings = YumeTxt.Component.ProfileCard
    // Rows that mutate the profile wait for an import to finish: it owns the same files.
    val rowsEnabled = !isDownloading

    GlassTransformPopup(
        show = show && profile != null,
        onDismissRequest = onDismiss,
        anchor = anchor.delegate,
        backdrop = glassSurfaceBackdrop()?.delegate,
        anchorAlpha = 0f,
        anchorContent = {
            if (profile != null) {
                ProfileEnabledToggleVisual(
                    isActive = profile.active,
                    enabled = !isDownloading,
                    activeColor = profileActiveColor(profile),
                )
            }
        },
    ) {
        val current = profile ?: return@GlassTransformPopup
        val dispatch: (ProfileAction) -> Unit = { action -> onAction(current, action) }
        MenuRow(
            text = if (current.active) strings.Disable else strings.Enable,
            icon = MiuixIcons.Symbol.Play,
            enabled = rowsEnabled,
            onClick = { dispatch(ProfileAction.Toggle) },
        )
        MenuRow(
            text = strings.Edit,
            icon = MiuixIcons.Symbol.Edit,
            enabled = rowsEnabled,
            onClick = { dispatch(ProfileAction.Edit) },
        )
        MenuRow(
            text = YumeTxt.ProfilesPage.SettingsDialog.SectionOverride,
            icon = MiuixIcons.Symbol.Settings,
            enabled = rowsEnabled,
            onClick = { dispatch(ProfileAction.OverrideSettings) },
        )
        if (current.type == Profile.Type.Url) {
            MenuRow(
                text = strings.Update,
                icon = MiuixIcons.Symbol.Refresh,
                enabled = rowsEnabled,
                onClick = { dispatch(ProfileAction.Update) },
            )
        }
        MenuRow(
            text = strings.Delete,
            icon = MiuixIcons.Symbol.Delete,
            enabled = rowsEnabled,
            contentColor = AppTheme.scheme.destructive,
            onClick = { dispatch(ProfileAction.Delete) },
        )
    }
}

@Composable
private fun MenuRow(
    text: String,
    icon: VariableSymbol,
    enabled: Boolean,
    onClick: () -> Unit,
    contentColor: Color = AppTheme.scheme.onSurfaceContainer,
) {
    GlassPopupItem(
        text = text,
        icon = remember(icon) { icon.toImageVector() },
        enabled = enabled,
        contentColor = contentColor,
        onClick = onClick,
    )
}
