/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 */

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.screen.settings

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.DpSize
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.WifiAutomationAction
import com.github.yumeyucca.yumebox.data.model.WifiAutomationRule
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.runtime.api.Profile
import com.github.yumeyucca.yumebox.screen.profiles.ImportTypeRow
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.yumeyucca.lucide.Check
import io.github.yumeyucca.lucide.Lucide

/** Shared inside margin of the Wi-Fi automation sheets. */
private val WifiSheetInsideMargin = DpSize(UiDp.dp12, UiDp.dp8)

/**
 * Adds one Wi-Fi rule: scan the networks around the device, pick one, then pick what connecting to it should do.
 *
 * The body is Glasmio rows because the sheet is Glasmio chrome; the previous card-and-radio mix drew Miuix surfaces
 * inside a glass sheet. Height follows the content, so the scan spinner and the results list resize the sheet once
 * instead of fighting a nested scroll viewport.
 */
@Composable
internal fun WifiScanSheet(
    show: Boolean,
    session: Int,
    phase: WifiScanPhase,
    profiles: List<Profile>,
    onDismiss: () -> Unit,
    onDismissFinished: () -> Unit,
    onConfirm: (ssid: String, action: WifiAutomationAction, profileUuid: String?) -> Unit,
) {
    val spacing = AppTheme.spacing
    var selectedSsid by remember(session) { mutableStateOf<String?>(null) }
    var action by remember(session) { mutableStateOf(WifiAutomationAction.Start) }
    var profileUuid by remember(session) { mutableStateOf<String?>(null) }
    // A scan the platform refuses is announced by the screen's toast; the sheet closes instead of drawing the failure.
    LaunchedEffect(phase) {
        if (phase == WifiScanPhase.Unavailable) onDismiss()
    }

    AppBottomSheet(
        show = show,
        title = YumeTxt.NetworkSettings.WifiAutomation.ManualDialogTitle,
        endAction = {
            AppBottomSheetConfirmAction(
                enabled = selectedSsid != null,
                onClick = { selectedSsid?.let { onConfirm(it, action, profileUuid) } },
            )
        },
        onDismissRequest = onDismiss,
        onDismissFinished = onDismissFinished,
        insideMargin = WifiSheetInsideMargin,
        fitContent = true,
    ) {
        Column(
            modifier = Modifier.fillMaxWidth(),
            verticalArrangement = Arrangement.spacedBy(spacing.space12),
        ) {
            when (phase) {
                WifiScanPhase.Idle,
                WifiScanPhase.Scanning ->
                    Box(
                        modifier = Modifier.fillMaxWidth().heightIn(min = UiDp.dp176),
                        contentAlignment = Alignment.Center,
                    ) {
                        Column(
                            horizontalAlignment = Alignment.CenterHorizontally,
                            verticalArrangement = Arrangement.spacedBy(spacing.space12),
                        ) {
                            AppProgress()
                            AppText(
                                text = YumeTxt.NetworkSettings.WifiAutomation.Scanning,
                                style = AppTheme.type.body2,
                                color = AppTheme.scheme.content,
                            )
                        }
                    }

                WifiScanPhase.Unavailable -> Unit

                WifiScanPhase.Empty -> WifiSheetNotice(YumeTxt.NetworkSettings.WifiAutomation.ScanEmpty)

                is WifiScanPhase.Results -> {
                    // Always composed: the picker describes the rule being added, not the row being
                    // tapped, and a reveal here would shift the list under the finger on every
                    // selection.
                    WifiActionEditor(
                        action = action,
                        onActionChange = { action = it },
                        profiles = profiles,
                        profileUuid = profileUuid,
                        onProfileUuidChange = { profileUuid = it },
                    )
                    GlasmioGroupedList {
                        phase.networks.forEachIndexed { row, network ->
                            WifiSsidRow(
                                ssid = network.ssid,
                                summary = network.label,
                                selected = selectedSsid == network.ssid,
                                showTopSeparator = row > 0,
                                onClick = { selectedSsid = network.ssid },
                            )
                        }
                    }
                }
            }
        }
    }
}

/**
 * Edits the saved rules: pick a rule, change what it does, delete it.
 *
 * The draft rule is the whole editor state, so the list row and the editor below it read one value and a selection and
 * its pending edits can never disagree.
 */
@Composable
internal fun WifiRuleEditSheet(
    show: Boolean,
    session: Int,
    rules: List<WifiAutomationRule>,
    profiles: List<Profile>,
    onDismiss: () -> Unit,
    onConfirm: (ssid: String, action: WifiAutomationAction, profileUuid: String?) -> Unit,
    onDelete: (ssid: String) -> Unit,
) {
    val spacing = AppTheme.spacing
    var draft by remember(session) { mutableStateOf<WifiAutomationRule?>(null) }

    AppBottomSheet(
        show = show,
        title = YumeTxt.NetworkSettings.WifiAutomation.EditDialogTitle,
        endAction = {
            AppBottomSheetConfirmAction(
                enabled = draft != null,
                onClick = { draft?.let { onConfirm(it.ssid, it.action, it.profileUuid) } },
            )
        },
        onDismissRequest = onDismiss,
        insideMargin = WifiSheetInsideMargin,
        fitContent = true,
    ) {
        Column(
            modifier = Modifier.fillMaxWidth(),
            verticalArrangement = Arrangement.spacedBy(spacing.space12),
        ) {
            if (rules.isEmpty()) {
                WifiSheetNotice(YumeTxt.NetworkSettings.WifiAutomation.EmptyRules)
            } else {
                GlasmioGroupedList {
                    rules.forEachIndexed { row, rule ->
                        WifiSsidRow(
                            ssid = rule.ssid,
                            summary = actionLabel(rule.action),
                            selected = draft?.ssid == rule.ssid,
                            showTopSeparator = row > 0,
                            onClick = { draft = rule },
                        )
                    }
                }
            }
            AnimatedVisibility(
                visible = draft != null,
                enter = fadeIn() + expandVertically(),
                exit = fadeOut() + shrinkVertically(),
            ) {
                WifiActionEditor(
                    action = draft?.action ?: WifiAutomationAction.Start,
                    onActionChange = { draft = draft?.copy(action = it) },
                    profiles = profiles,
                    profileUuid = draft?.profileUuid,
                    onProfileUuidChange = { draft = draft?.copy(profileUuid = it) },
                )
            }
            AnimatedVisibility(
                visible = draft != null,
                enter = fadeIn() + expandVertically(),
                exit = fadeOut() + shrinkVertically(),
            ) {
                GlasmioGroupedList {
                    GlasmioListRow(
                        title = YumeTxt.Component.ProfileCard.Delete,
                        showDisclosure = false,
                        onClick = {
                            draft?.let { onDelete(it.ssid) }
                            draft = null
                        },
                    )
                }
            }
        }
    }
}

/** One selectable SSID row, shared by the scan list and the saved-rule list. */
@Composable
private fun WifiSsidRow(
    ssid: String,
    summary: String?,
    selected: Boolean,
    showTopSeparator: Boolean,
    onClick: () -> Unit,
) {
    GlasmioListRow(
        title = ssid,
        detail = summary?.takeIf { it.isNotBlank() },
        showTopSeparator = showTopSeparator,
        showDisclosure = false,
        modifier = Modifier.semantics { this.selected = selected },
        trailing = {
            if (selected) {
                AppIcon(
                    imageVector = Lucide.Check,
                    contentDescription = null,
                    modifier = Modifier.size(UiDp.dp20),
                    tint = GlasmioTheme.colors.accent,
                )
            }
        },
        onClick = onClick,
    )
}

/** A sheet's empty state: one quiet line where the list would be, not a fake list row. */
@Composable
private fun WifiSheetNotice(text: String) {
    Box(
        modifier = Modifier.fillMaxWidth().padding(vertical = UiDp.dp24),
        contentAlignment = Alignment.Center,
    ) {
        AppText(text = text, style = AppTheme.type.body2, color = AppTheme.scheme.secondaryContent)
    }
}

@Composable
internal fun WifiProfileSwitchSelector(
    profiles: List<Profile>,
    profileUuid: String?,
    onProfileUuidChange: (String?) -> Unit,
) {
    val options =
        remember(profiles) {
            listOf(
                GlassDropdownOption<String?>(
                    null,
                    YumeTxt.NetworkSettings.WifiAutomation.NoSwitchAction,
                )
            ) + profiles.map { GlassDropdownOption<String?>(it.uuid.toString(), it.name) }
        }

    GlassDropdownPreference(
        title = YumeTxt.NetworkSettings.WifiAutomation.ProfileAction,
        options = options,
        selected = profileUuid,
        onSelected = onProfileUuidChange,
    )
}

/**
 * Renders the rule action picker plus, for [WifiAutomationAction.Start], the target profile row.
 *
 * Both rows are menu rows: a two-entry dropdown does not need a whole sheet section, and the sheet body stays one
 * grouped list per question.
 */
@Composable
private fun WifiActionEditor(
    action: WifiAutomationAction,
    onActionChange: (WifiAutomationAction) -> Unit,
    profiles: List<Profile>,
    profileUuid: String?,
    onProfileUuidChange: (String?) -> Unit,
) {
    // One column, because the sheet reveals the editor through AnimatedVisibility, which stacks its
    // children on top of each other instead of arranging them.
    Column(verticalArrangement = Arrangement.spacedBy(AppTheme.spacing.space12)) {
        ImportTypeRow(
            title = YumeTxt.NetworkSettings.WifiAutomation.ActionTitle,
            selected = action,
            items = WifiAutomationAction.entries,
            onSelected = onActionChange,
            label = { actionLabel(it) },
        )
        if (action == WifiAutomationAction.Start) {
            val uuids = remember(profiles) { listOf<String?>(null) + profiles.map { it.uuid.toString() } }
            ImportTypeRow(
                title = YumeTxt.NetworkSettings.WifiAutomation.ProfileAction,
                selected = profileUuid,
                items = uuids,
                onSelected = onProfileUuidChange,
                label = { uuid ->
                    profiles.firstOrNull { uuid != null && it.uuid.toString() == uuid }?.name
                        ?: YumeTxt.NetworkSettings.WifiAutomation.NoSwitchAction
                },
            )
        }
    }
}

