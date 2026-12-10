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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.layout.BoxScope
import androidx.compose.runtime.Composable
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import com.github.yumeyucca.yumebox.runtime.api.Profile
import top.yukonga.miuix.kmp.basic.DropdownEntry
import top.yukonga.miuix.kmp.basic.DropdownItem
import top.yukonga.miuix.kmp.glass.GlassIconDropdownMenu
import top.yukonga.miuix.kmp.glass.GlassPopupAnchor

/**
 * One row the card's menu can run. Sealed rather than a lambda per row so the page hands the whole menu back through a
 * single exhaustive `when`, and the menu owns nothing but presentation.
 *
 * Enabling and disabling is deliberately not a row here: it is the only action whose caller-visible effect is a state
 * (`enabled`) rather than a command, so it travels on its own callback instead of as a payload-less case the caller
 * would have to re-derive.
 */
sealed interface ProfileAction {
    data object Edit : ProfileAction

    data object OverrideSettings : ProfileAction

    data object Update : ProfileAction

    data object ShareFile : ProfileAction

    data object ShareLink : ProfileAction

    data object Delete : ProfileAction
}

/**
 * A profile's action menu, Miuix's own [GlassIconDropdownMenu].
 *
 * The page composes it at its root — the menu draws page-sized layers, and the card it belongs to sits inside a
 * scrolling list that would clip them. The panel morphs out of the profile's enable pill, which is the same switch the
 * card registers as [anchor].
 */
@Composable
fun BoxScope.ProfileActionsMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    anchor: GlassPopupAnchor,
    profile: Profile,
    isDownloading: Boolean,
    onToggleRequest: () -> Unit,
    onAction: (ProfileAction) -> Unit,
) {
    val strings = YumeTxt.Component.ProfileCard
    // Rows that mutate the profile wait for an import to finish: it owns the same files.
    val rowsEnabled = !isDownloading
    val dispatch: (ProfileAction) -> Unit = { action ->
        onDismiss()
        onAction(action)
    }

    val entries =
        listOf(
            DropdownEntry(
                items =
                    buildList {
                        add(
                            DropdownItem(
                                text = if (profile.active) strings.Disable else strings.Enable,
                                enabled = rowsEnabled,
                                onClick = {
                                    onDismiss()
                                    onToggleRequest()
                                },
                            )
                        )
                        add(
                            DropdownItem(
                                text = strings.Edit,
                                enabled = rowsEnabled,
                                onClick = { dispatch(ProfileAction.Edit) },
                            )
                        )
                        add(
                            DropdownItem(
                                text = YumeTxt.ProfilesPage.SettingsDialog.SectionOverride,
                                enabled = rowsEnabled,
                                onClick = { dispatch(ProfileAction.OverrideSettings) },
                            )
                        )
                        if (profile.type == Profile.Type.Url) {
                            add(
                                DropdownItem(
                                    text = strings.Update,
                                    enabled = rowsEnabled,
                                    onClick = { dispatch(ProfileAction.Update) },
                                )
                            )
                        }
                        add(
                            DropdownItem(
                                text = strings.Share,
                                enabled = rowsEnabled,
                                children =
                                    listOf(
                                        DropdownItem(
                                            text = strings.ShareFile,
                                            enabled = rowsEnabled,
                                            onClick = { dispatch(ProfileAction.ShareFile) },
                                        ),
                                        DropdownItem(
                                            text = strings.ShareLink,
                                            enabled = rowsEnabled && profile.type == Profile.Type.Url,
                                            onClick = { dispatch(ProfileAction.ShareLink) },
                                        ),
                                    ),
                            )
                        )
                        add(
                            DropdownItem(
                                text = strings.Delete,
                                enabled = rowsEnabled,
                                onClick = { dispatch(ProfileAction.Delete) },
                            )
                        )
                    }
            )
        )

    GlassIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = anchor,
        anchorContent = {
            ProfileEnabledToggleVisual(
                isActive = profile.active,
                enabled = !isDownloading,
                activeColor = profileActiveColor(profile),
            )
        },
        entries = entries,
        backdrop = glassSurfaceBackdrop(),
    )
}
