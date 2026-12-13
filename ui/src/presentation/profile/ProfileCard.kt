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

package com.github.yumeyucca.yumebox.presentation.profile

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.boundsInWindow
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import com.github.yumeyucca.yumebox.common.util.ByteFormatter
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiSp
import com.github.yumeyucca.yumebox.presentation.theme.horizontalPadding
import com.github.yumeyucca.yumebox.presentation.util.*
import com.github.yumeyucca.yumebox.runtime.api.Profile
import io.github.neoruaa.glasmio.glass.GlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.glasmioMenuAnchor
import io.github.neoruaa.glasmio.glass.rememberGlasmioMenuAnchorState
import kotlin.math.roundToInt

/** 整张卡片共用一个点击入口。右上角图标只展示状态并提供菜单锚点。 */
@Composable
fun ProfileCard(
    profile: Profile,
    onActionsClick: (GlasmioMenuAnchorState, Rect) -> Unit,
    modifier: Modifier = Modifier,
    isDownloading: Boolean = false,
    animateWave: Boolean = true,
) {
    val traffic = profile.trafficPreview
    val expiry = profile.expiryPreview
    val progressColor = profileActiveColor(profile)

    val fallbackInfoText =
        when {
            traffic != null -> {
                ""
            }

            profile.usedBytes > 0 -> {
                YumeTxt.Component.ProfileCard.UsedTraffic.format(ByteFormatter.format(profile.usedBytes))
            }

            profile.type == Profile.Type.Url -> {
                YumeTxt.Component.ProfileCard.ClickToUpdate
            }

            else -> {
                YumeTxt.Component.ProfileCard.LocalConfig
            }
        }

    val strings = YumeTxt.Component.ProfileCard
    ConfigCard(
        name = profile.name,
        active = profile.active,
        status = if (profile.active) strings.CurrentProfile else strings.NotEnabled,
        onActionsClick = onActionsClick,
        modifier = modifier,
        enabled = !isDownloading,
        activeColor = progressColor,
    ) {
        ProfileTrafficSummary(
            traffic = traffic,
            expiry = expiry,
            fallbackInfoText = fallbackInfoText,
            animateWave = animateWave,
        )
    }
}

/** The whole card opens the menu, even when its status icon has scrolled out of view. */
@Composable
fun ConfigCard(
    name: String,
    active: Boolean,
    status: String,
    onActionsClick: (GlasmioMenuAnchorState, Rect) -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    activeColor: Color = AppTheme.scheme.accent,
    summary: @Composable () -> Unit,
) {
    val spacing = AppTheme.spacing
    val colorScheme = AppTheme.scheme
    val actionsAnchor = rememberGlasmioMenuAnchorState()
    val cardHolder = remember { arrayOfNulls<LayoutCoordinates>(1) }
    val open = {
        val bounds = cardHolder[0]?.takeIf { it.isAttached }?.boundsInWindow()
        if (bounds != null && !bounds.isEmpty) onActionsClick(actionsAnchor, bounds)
    }
    AppCard(
        modifier =
            modifier.onGloballyPositioned { cardHolder[0] = it }
                .fillMaxWidth()
                .padding(vertical = AppTheme.sizes.listItemVerticalMinimal)
                .horizontalPadding(),
        applyHorizontalPadding = false,
        insideMargin = PaddingValues(spacing.space12),
        onClick = if (enabled) open else null,
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = spacing.space2, end = spacing.space2),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(spacing.space8),
        ) {
            AppText(
                text = name,
                fontSize = UiSp.sp18,
                fontWeight = FontWeight(650),
                color = colorScheme.content,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
            ProfileEnabledToggleVisual(
                isActive = active,
                status = status,
                enabled = enabled,
                activeColor = activeColor,
                modifier = Modifier.glasmioMenuAnchor(actionsAnchor),
            )
        }

        Column(Modifier.fillMaxWidth().padding(top = spacing.space6, start = spacing.space2, end = spacing.space2)) {
            summary()
        }
    }
}

/** 状态图标和流量进度条在低流量时使用相同的警示色。 */
@Composable
internal fun profileActiveColor(profile: Profile): Color =
    if (profile.trafficPreview?.lowTraffic == true) {
        AppTheme.colors.moe.pingWarning
    } else {
        AppTheme.scheme.accent
    }

/** 剩余流量、到期徽章与波形进度:卡片下半部分只负责排版,数据与配色由调用方给定。 */
@Composable
private fun ProfileTrafficSummary(
    traffic: ProfileTrafficPreview?,
    expiry: ProfileExpiryPreview?,
    fallbackInfoText: String,
    animateWave: Boolean,
) {
    val spacing = AppTheme.spacing
    val colorScheme = AppTheme.scheme
    val warnColor = AppTheme.colors.moe.pingWarning
    // 剩余流量 + 到期徽章。
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (traffic != null) {
            val usedPercent = (traffic.usedRatio.coerceIn(0f, 1f) * 100f).roundToInt()
            Row(
                modifier = Modifier.weight(1f),
                verticalAlignment = Alignment.Bottom,
                horizontalArrangement = Arrangement.spacedBy(spacing.space4),
            ) {
                AppText(
                    text = traffic.remainingNumber,
                    fontSize = UiSp.sp28,
                    fontWeight = FontWeight(800),
                    letterSpacing = UiSp.tightNumericTracking,
                    color = if (traffic.lowTraffic) warnColor else colorScheme.content,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    style = TextStyle(fontFeatureSettings = "tnum"),
                    modifier = Modifier.alignByBaseline(),
                )
                AppText(
                    text = YumeTxt.Component.ProfileCard.RemainingOfTotal.format(traffic.totalText),
                    fontSize = UiSp.sp13,
                    color = colorScheme.secondaryContent,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    style = TextStyle(fontFeatureSettings = "tnum"),
                    modifier = Modifier.alignByBaseline(),
                )
                Spacer(modifier = Modifier.weight(1f))
                AppText(
                    text = "$usedPercent%",
                    fontSize = UiSp.sp13,
                    color = if (traffic.lowTraffic) warnColor else colorScheme.secondaryContent,
                    maxLines = 1,
                    style = TextStyle(fontFeatureSettings = "tnum"),
                    modifier = Modifier.alignByBaseline(),
                )
            }
        } else {
            AppText(
                text = fallbackInfoText,
                fontSize = UiSp.sp14,
                color = colorScheme.secondaryContent,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
        }

        if (expiry != null) {
            ProfileExpiryBadge(expiry = expiry)
        }
    }

    // 波形进度:着力色表示已用流量(文案展示的是剩余),否则会把剩余当成已用造成误导。
    if (traffic != null) {
        TrafficWaveProgress(
            ratio = traffic.usedRatio,
            warn = traffic.lowTraffic,
            animate = animateWave,
            modifier =
                Modifier.fillMaxWidth()
                    .padding(top = spacing.space12),
        )
    }
}
