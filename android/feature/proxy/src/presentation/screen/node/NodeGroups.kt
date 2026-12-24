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

package com.github.yumeyucca.yumebox.presentation.screen.node

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import com.github.panpf.sketch.AsyncImage as SketchAsyncImage
import com.github.panpf.sketch.request.ImageRequest
import com.github.panpf.sketch.state.IntColorDrawableStateImage
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.util.ProxyGroupIconMatcher
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupDelayIndex
import com.github.yumeyucca.yumebox.domain.model.ProxyGroupInfo
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.AppChip
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.CountryFlagCircle
import com.github.yumeyucca.yumebox.presentation.component.appSquircleBorder
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.chevron
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.inactiveSurfaceColor

/**
 * What a group is currently dialing, resolved once for every surface that shows a group (page switcher, sheet row and
 * card). [proxyName] is the name whose live delay flow carries the measurement; [fallbackDelay] is the snapshot value.
 */
@Immutable
internal data class ProxyGroupSelection(
    val proxyName: String,
    val displayName: String,
    val countryCode: String?,
    val fallbackDelay: Int,
)

@Composable
internal fun rememberProxyGroupSelection(
    group: ProxyGroupInfo,
    allGroups: List<ProxyGroupInfo>,
): ProxyGroupSelection {
    val delayIndex = remember(allGroups) { ProxyGroupDelayIndex(allGroups) }
    return rememberProxyGroupSelection(group, delayIndex)
}

@Composable
internal fun rememberProxyGroupSelection(
    group: ProxyGroupInfo,
    delayIndex: ProxyGroupDelayIndex,
): ProxyGroupSelection {
    val currentProxy =
        remember(group.name, group.now, delayIndex) {
            delayIndex.resolveTerminalProxy(group.now) ?: group.proxies.firstOrNull { it.name == group.now }
        }
    val presentation =
        remember(currentProxy?.name, currentProxy?.title, group.now) {
            resolveProxyDisplayPresentation(
                name = currentProxy?.name ?: group.now,
                title = currentProxy?.title,
            )
        }
    val displayName =
        remember(presentation.displayName, group.now) {
            presentation.displayName.ifBlank { group.now.trim() }.ifBlank { YumeTxt.Proxy.Mode.Direct }
        }
    val fallbackDelay = remember(group.name, delayIndex) { delayIndex.selectedLeafDelay(group.name) }
    val proxyName = currentProxy?.name ?: group.now
    return remember(proxyName, displayName, presentation.countryCode, fallbackDelay) {
        ProxyGroupSelection(
            proxyName = proxyName,
            displayName = displayName,
            countryCode = presentation.countryCode,
            fallbackDelay = fallbackDelay,
        )
    }
}

/** The selected node's latency, or `null` while it has no measurement to show. */
@Composable
internal fun rememberGroupLatencyLabel(selection: ProxyGroupSelection): NodeLatency? {
    val delay = rememberLiveNodeDelay(selection.proxyName, selection.fallbackDelay)
    return if (delay != 0) nodeLatencyLabel(delay) else null
}

@Composable
internal fun rememberProxyGroupIconUri(group: ProxyGroupInfo): String =
    remember(group.name, group.type, group.icon) {
        ProxyGroupIconMatcher.resolveIconUrl(
            groupName = group.name,
            groupType = group.type,
            explicitIcon = group.icon,
        )
    }

/**
 * One row per group. [allGroups] stays the full visible list even when [groups] is filtered, because a nested group's
 * selected node is resolved through the unfiltered set.
 */
internal fun LazyListScope.nodeGroupItems(
    groups: List<ProxyGroupInfo>,
    allGroups: List<ProxyGroupInfo>,
    onGroupClick: (ProxyGroupInfo) -> Unit,
    selectedGroupName: String? = null,
    itemVerticalPadding: Dp = UiDp.dp5,
    delayIndex: ProxyGroupDelayIndex? = null,
) {
    itemsIndexed(
        items = groups,
        key = { _, group -> "${group.type}:${group.name}" },
        contentType = { _, _ -> "NodeGroupCard" },
    ) { _, group ->
        NodeGroupCard(
            group = group,
            allGroups = allGroups,
            selected = group.name == selectedGroupName,
            onClick = onGroupClick,
            modifier = Modifier.fillMaxWidth().padding(vertical = itemVerticalPadding),
            delayIndex = delayIndex,
        )
    }
}

@Composable
internal fun NodeGroupCard(
    group: ProxyGroupInfo,
    allGroups: List<ProxyGroupInfo>,
    onClick: (ProxyGroupInfo) -> Unit,
    modifier: Modifier = Modifier,
    selected: Boolean = false,
    delayIndex: ProxyGroupDelayIndex? = null,
) {
    val resolvedDelayIndex = delayIndex ?: remember(allGroups) { ProxyGroupDelayIndex(allGroups) }
    val selection = rememberProxyGroupSelection(group, resolvedDelayIndex)
    val iconUri = rememberProxyGroupIconUri(group)
    val selectionInset = UiDp.dp10
    val cornerRadius = UiDp.dp24

    Box(modifier) {
        AppCard(
            modifier = Modifier.fillMaxWidth(),
            applyHorizontalPadding = false,
            cornerRadius = cornerRadius,
            insideMargin = PaddingValues(horizontal = UiDp.dp16, vertical = UiDp.dp10),
            onClick = { onClick(group) },
            pressFeedback = true,
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(UiDp.dp16),
            ) {
                NodeGroupIcon(
                    iconUri = iconUri,
                    modifier = Modifier.size(UiDp.dp44).clip(RoundedCornerShape(UiDp.dp14)),
                )

                Column(
                    modifier = Modifier.weight(1f),
                    verticalArrangement = Arrangement.spacedBy(UiDp.dp10),
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        AppText(
                            text = group.name,
                            style = AppTheme.type.body1,
                            color = AppTheme.scheme.content,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.weight(1f).padding(start = selectionInset),
                        )
                        AppChip(
                            text = group.type,
                            color = AppTheme.scheme.accent,
                        )
                    }

                    Box(
                        modifier =
                            Modifier.fillMaxWidth()
                                .clip(RoundedCornerShape(UiDp.dp14))
                                .background(inactiveSurfaceColor())
                                .padding(horizontal = selectionInset, vertical = UiDp.dp6)
                    ) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Row(
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(UiDp.dp8),
                                modifier = Modifier.weight(1f),
                            ) {
                                CountryFlagCircle(
                                    countryCode = selection.countryCode,
                                    size = UiDp.dp20,
                                )
                                AppText(
                                    text = selection.displayName,
                                    style = AppTheme.type.body2,
                                    color = AppTheme.scheme.secondaryContent,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            }

                            Box(
                                modifier = Modifier.padding(start = UiDp.dp8),
                                contentAlignment = Alignment.CenterEnd,
                            ) {
                                GroupDelayLabel(selection)
                            }
                        }
                    }
                }
            }
        }
        if (selected) {
            Spacer(
                Modifier.matchParentSize()
                    .appSquircleBorder(
                        width = UiDp.dp2,
                        color = AppTheme.scheme.accent,
                        cornerRadius = cornerRadius,
                    )
            )
        }
    }
}

@Composable
private fun GroupDelayLabel(selection: ProxyGroupSelection) {
    val latency = rememberGroupLatencyLabel(selection)
    if (latency != null) {
        AppText(
            text = latency.text,
            style = AppTheme.type.footnote1,
            color = latency.color,
        )
    } else {
        AppIcon(
            Yume.chevron,
            contentDescription = null,
            modifier = Modifier.size(UiDp.dp18),
            tint = AppTheme.scheme.tertiaryContent,
        )
    }
}

@Composable
internal fun NodeGroupIcon(iconUri: String, modifier: Modifier = Modifier) {
    val context = LocalContext.current
    val placeholderColorInt = AppTheme.scheme.content.copy(alpha = 0.10f).toArgb()
    val request =
        remember(context, iconUri, placeholderColorInt) {
            ImageRequest(context, iconUri) {
                placeholder(IntColorDrawableStateImage(placeholderColorInt))
                error(IntColorDrawableStateImage(placeholderColorInt))
                crossfade(true)
            }
        }
    SketchAsyncImage(
        request = request,
        contentDescription = null,
        contentScale = ContentScale.Crop,
        modifier = modifier,
    )
}
