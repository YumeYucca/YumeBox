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

import androidx.compose.runtime.Composable
import androidx.compose.runtime.key
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.text.style.TextOverflow
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.OverrideConfig
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.Delete
import com.github.yumeyucca.yumebox.presentation.icon.yume.Edit
import com.github.yumeyucca.yumebox.presentation.icon.yume.Eye
import com.github.yumeyucca.yumebox.presentation.icon.yume.Share
import com.github.yumeyucca.yumebox.presentation.icon.yume.Tags
import com.github.yumeyucca.yumebox.presentation.profile.ConfigCard
import com.github.yumeyucca.yumebox.presentation.profile.ConfigCardMenu
import com.github.yumeyucca.yumebox.presentation.profile.ConfigMenuRow
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiSp
import io.github.neoruaa.glasmio.glass.GlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.render.Backdrop

@Composable
internal fun OverrideConfigCard(
    config: OverrideConfig,
    isInUse: Boolean,
    onActionsClick: (GlasmioMenuAnchorState, Rect) -> Unit,
    modifier: Modifier = Modifier,
    isDragging: Boolean = false,
) {
    ConfigCard(
        name = config.name,
        active = isInUse,
        status = if (isInUse) YumeTxt.Override.Status.InUse else YumeTxt.Override.Status.NotInUse,
        onActionsClick = onActionsClick,
        modifier = if (isDragging) modifier.alpha(0.92f) else modifier,
    ) {
        AppText(
            text = config.contentType.displayName,
            fontSize = UiSp.sp14,
            color = AppTheme.scheme.secondaryContent,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
    }
}

internal enum class OverrideAction {
    Edit,
    Rename,
    Export,
    Delete,
}

internal class OverrideActionTarget(
    val anchor: GlasmioMenuAnchorState,
    val cardBounds: Rect,
    val isBuiltIn: Boolean,
    val onAction: (OverrideAction) -> Unit,
)

@Composable
fun OverrideListMenu(state: OverrideListMenuState, backdrop: Backdrop) {
    val target = state.target ?: return
    val strings = YumeTxt.Override.Card
    key(target) {
        ConfigCardMenu<OverrideAction>(
            anchor = target.anchor,
            cardBounds = target.cardBounds,
            backdrop = backdrop,
            itemCount = if (target.isBuiltIn) 2 else 4,
            onClosed = { action ->
                if (state.target === target) {
                    state.target = null
                    if (action != null) target.onAction(action)
                }
            },
        ) { menuBackdrop, select ->
            if (target.isBuiltIn) {
                ConfigMenuRow(YumeTxt.Editor.Title.Preview, Yume.Eye, menuBackdrop) { select(OverrideAction.Edit) }
            } else {
                ConfigMenuRow(strings.Edit, Yume.Edit, menuBackdrop) { select(OverrideAction.Edit) }
                ConfigMenuRow(strings.Rename, Yume.Tags, menuBackdrop) { select(OverrideAction.Rename) }
            }
            ConfigMenuRow(strings.Export, Yume.Share, menuBackdrop) { select(OverrideAction.Export) }
            if (!target.isBuiltIn) {
                ConfigMenuRow(strings.Delete, Yume.Delete, menuBackdrop, destructive = true) {
                    select(OverrideAction.Delete)
                }
            }
        }
    }
}
