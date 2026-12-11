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

package com.github.yumeyucca.yumebox.feature.override.presentation.screen

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.sp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.OverrideConfig
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.*
import com.github.yumeyucca.yumebox.presentation.icon.yume.Delete
import com.github.yumeyucca.yumebox.presentation.icon.yume.Edit
import com.github.yumeyucca.yumebox.presentation.icon.yume.Share
import com.github.yumeyucca.yumebox.presentation.icon.yume.ShieldCheck
import com.github.yumeyucca.yumebox.presentation.icon.yume.ShieldMinus
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.Spacing
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.glassSurfaceBackdrop
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.lucide.TextCursorInput

private val overrideConfigItemGap = Spacing().space12

@Composable
internal fun OverrideConfigCard(
    config: OverrideConfig,
    isDragging: Boolean,
    isInUse: Boolean,
    isBuiltIn: Boolean,
    actionsMenuAnchor: AppPopupAnchor,
    onActionsClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    AppCard(
        modifier =
            Modifier.fillMaxWidth()
                .padding(vertical = overrideConfigItemGap / 2)
                .then(modifier)
                .alpha(if (isDragging) 0.92f else 1f),
        insideMargin = PaddingValues(UiDp.dp16),
        onClick = onActionsClick,
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp12),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(UiDp.dp8),
            ) {
                AppText(
                    text = config.name,
                    fontSize = 17.sp,
                    fontWeight = FontWeight(550),
                    color = AppTheme.scheme.content,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                AppText(
                    text = config.contentType.displayName,
                    fontSize = 14.sp,
                    lineHeight = 20.sp,
                    fontWeight = FontWeight.Medium,
                    color = AppTheme.scheme.secondaryContent,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Box(
                modifier =
                    Modifier.appPopupAnchor(
                        anchor = actionsMenuAnchor,
                        cornerRadius = AppTheme.sizes.statusCapsuleHeight / 2,
                    )
            ) {
                OverrideConfigStatusBadge(
                    isBuiltIn = isBuiltIn,
                    isInUse = isInUse,
                    modifier = Modifier.appPopupAnchorContent(actionsMenuAnchor),
                )
            }
        }
    }
}

/** What the page-root actions menu acts on, captured when a card's badge is tapped. */
internal data class OverrideActionTarget(
    val anchor: AppPopupAnchor,
    val isBuiltIn: Boolean,
    val isInUse: Boolean,
    val onEdit: () -> Unit,
    val onRename: () -> Unit,
    val onExport: () -> Unit,
    val onDelete: (() -> Unit)?,
)

/**
 * The card actions menu, composed by the page root so its page-sized layers are not clipped by the list.
 *
 * Rows are [DropdownItem]s; the badge the panel morphs from is the card's own trailing control, reached through the
 * anchor captured in [target]. The menu stays composed for the page's lifetime so its collapse can play out, and the
 * target it opened from is kept until that collapse finishes.
 */
@Composable
internal fun BoxScope.OverrideConfigActionsMenu(
    show: Boolean,
    onDismiss: () -> Unit,
    target: OverrideActionTarget?,
) {
    val fallbackAnchor = rememberAppPopupAnchor()
    var retained by remember { mutableStateOf(target) }
    if (target != null) retained = target
    val shown = retained
    val entries =
        remember(shown, onDismiss) {
            val actions = shown ?: return@remember emptyList()
            val run: (() -> Unit) -> () -> Unit = { action ->
                {
                    onDismiss()
                    action()
                }
            }
            listOf(
                AppDropdownEntry(
                    items =
                        buildList {
                            add(
                                AppMenuItem(
                                    text = YumeTxt.Override.Card.Edit,
                                    icon = { MenuIcon(Yume.Edit, it) },
                                    onClick = run(actions.onEdit),
                                )
                            )
                            if (!actions.isBuiltIn) {
                                add(
                                    AppMenuItem(
                                        text = YumeTxt.Override.Card.Rename,
                                        icon = { MenuIcon(Lucide.TextCursorInput, it) },
                                        onClick = run(actions.onRename),
                                    )
                                )
                            }
                            add(
                                AppMenuItem(
                                    text = YumeTxt.Override.Card.Export,
                                    icon = { MenuIcon(Yume.Share, it) },
                                    onClick = run(actions.onExport),
                                )
                            )
                            actions.onDelete?.let { delete ->
                                add(
                                    AppMenuItem(
                                        text = YumeTxt.Override.Card.Delete,
                                        icon = { MenuIcon(Yume.Delete, it) },
                                        onClick = run(delete),
                                    )
                                )
                            }
                        }
                )
            )
        }
    AppIconDropdownMenu(
        show = show,
        onDismissRequest = onDismiss,
        anchor = shown?.anchor ?: fallbackAnchor,
        anchorContent = { shown?.let { OverrideConfigStatusBadge(isBuiltIn = it.isBuiltIn, isInUse = it.isInUse) } },
        entries = entries,
        backdrop = glassSurfaceBackdrop(),
    )
}

@Composable
private fun MenuIcon(
    imageVector: androidx.compose.ui.graphics.vector.ImageVector,
    modifier: Modifier,
) {
    AppIcon(imageVector, contentDescription = null, modifier = modifier.size(UiDp.dp18))
}

/** The single badge the card and its menu anchor share: built-in wins over in-use. */
@Composable
private fun OverrideConfigStatusBadge(
    isBuiltIn: Boolean,
    isInUse: Boolean,
    modifier: Modifier = Modifier,
) {
    val active = isInUse && !isBuiltIn
    val spacing = AppTheme.spacing
    val sizes = AppTheme.sizes

    Box(
        modifier =
            modifier
                .size(sizes.statusCapsuleHeight + spacing.space4)
                .background(
                    color =
                        if (active) {
                            AppTheme.scheme.accent.copy(alpha = AppTheme.opacity.subtle)
                        } else {
                            AppTheme.scheme.surfaceVariant.copy(alpha = AppTheme.opacity.surfaceVariant)
                        },
                    shape = CircleShape,
                ),
        contentAlignment = Alignment.Center,
    ) {
        AppIcon(
            imageVector = if (isBuiltIn || isInUse) Yume.ShieldCheck else Yume.ShieldMinus,
            contentDescription =
                when {
                    isBuiltIn -> YumeTxt.Override.Status.BuiltIn
                    isInUse -> YumeTxt.Override.Status.InUse
                    else -> YumeTxt.Override.Status.NotInUse
                },
            tint = if (active) AppTheme.scheme.accent else AppTheme.scheme.secondaryContent,
            modifier = Modifier.size(UiDp.dp18),
        )
    }
}
