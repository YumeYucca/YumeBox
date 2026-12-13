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

package com.github.yumeyucca.yumebox.presentation.screen

import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.layout
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.screen.node.NodeGroupIcon
import com.github.yumeyucca.yumebox.presentation.screen.node.ProxyGroupSelection
import com.github.yumeyucca.yumebox.presentation.screen.node.rememberGroupLatencyLabel
import com.github.yumeyucca.yumebox.presentation.screen.node.rememberProxyGroupIconUri
import com.github.yumeyucca.yumebox.presentation.screen.node.rememberProxyGroupSelection
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarAccessoryItem
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.core.LocalGlassColors
import io.github.yumeyucca.lucide.ChevronsUpDown
import io.github.yumeyucca.lucide.Lucide
import kotlin.math.roundToInt

@Immutable
internal data class ProxyGroupBarItem(
    override val contentKey: String,
    override val selectedIndex: Int,
    override val selectedKey: String,
    val iconUri: String,
    val selection: ProxyGroupSelection,
) : BottomBarAccessoryItem

/** Resolve the bar from the exact group rendered by the page, not a second lookup during an animation. */
@Composable
internal fun rememberProxyGroupBarItem(
    group: ProxyGroupInfo,
    groups: List<ProxyGroupInfo>,
    master: Boolean,
): ProxyGroupBarItem {
    val icon = rememberProxyGroupIconUri(group)
    val selection = rememberProxyGroupSelection(group, groups)
    val index =
        if (master) {
            remember(groups, group.name) { groups.indexOfFirst { it.name == group.name } }
        } else {
            remember(group.proxies, group.now) {
                // Only the node list has a header before its rows.
                val row = group.proxies.indexOfFirst { it.name == group.now }
                if (row < 0) -1 else row + 1
            }
        }
    return remember(group.name, group.type, group.now, master, index, icon, selection) {
        ProxyGroupBarItem(
            contentKey = group.name,
            selectedIndex = index,
            selectedKey = if (master) "${group.type}:${group.name}" else group.now,
            iconUri = icon,
            selection = selection,
        )
    }
}

@Composable
internal fun ProxyGroupBar(item: ProxyGroupBarItem, compactProgress: State<Float>) {
    val latency = rememberGroupLatencyLabel(item.selection)
    val colors = LocalGlassColors.current
    // Only animate the incoming foreground. A reversal disposes it instead of stacking outgoing groups.
    val entrance = remember { Animatable(0f) }
    LaunchedEffect(entrance) { entrance.animateTo(1f, AnimationSpecs.TopBar.ActionSpring) }
    Row(
        modifier =
            Modifier.fillMaxSize()
                .graphicsLayer {
                    val progress = entrance.value.coerceIn(0f, 1f)
                    alpha = .6f + .4f * progress
                    scaleX = .92f + .08f * progress
                    scaleY = scaleX
                }
                .padding(horizontal = UiDp.dp14),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        NodeGroupIcon(
            iconUri = item.iconUri,
            modifier = Modifier.size(UiDp.dp28).clip(RoundedCornerShape(UiDp.dp8)),
        )
        Column(Modifier.weight(1f).padding(horizontal = UiDp.dp8)) {
            AppText(
                text = item.contentKey,
                style = AppTheme.type.footnote1,
                fontWeight = FontWeight.SemiBold,
                color = colors.content,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            AppText(
                text = item.selection.displayName,
                style = AppTheme.type.footnote2,
                color = colors.secondaryContent,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (latency != null) {
            AppText(
                text = latency.text,
                style = AppTheme.type.footnote2,
                color = latency.color,
                maxLines = 1,
                modifier =
                    Modifier.clipToBounds()
                        .layout { measurable, constraints ->
                            val label = measurable.measure(constraints)
                            val fraction = (1f - compactProgress.value).coerceIn(0f, 1f)
                            layout((label.width * fraction).roundToInt(), label.height) {
                                if (fraction > 0f) label.placeRelative(0, 0)
                            }
                        }
                        .graphicsLayer {
                            alpha = (1f - compactProgress.value).coerceIn(0f, 1f)
                            scaleX = .82f + .18f * alpha
                            scaleY = scaleX
                        }
                        .padding(end = UiDp.dp8),
            )
        }
        AppIcon(
            imageVector = Lucide.ChevronsUpDown,
            contentDescription = YumeTxt.Proxy.Group.Switch,
            tint = colors.content,
            modifier = Modifier.size(UiDp.dp20),
        )
    }
}
