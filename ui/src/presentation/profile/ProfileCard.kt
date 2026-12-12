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
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import com.github.yumeyucca.yumebox.common.util.ByteFormatter
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.AppPopupAnchor
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.appPopupAnchor
import com.github.yumeyucca.yumebox.presentation.component.appPopupAnchorContent
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiSp
import com.github.yumeyucca.yumebox.presentation.theme.horizontalPadding
import com.github.yumeyucca.yumebox.presentation.util.*
import com.github.yumeyucca.yumebox.runtime.api.Profile
import kotlin.math.roundToInt
import kotlinx.coroutines.delay

/**
 * 订阅卡片。
 *
 * 交互约定:点右上角开关 = 启停该配置;点卡片其余位置 = 请求打开操作列表。 卡片本身只保留「名称 + 启用开关 + 流量 + 到期 + 波形进度」,更新时间等次要信息不再上卡。
 *
 * 操作列表由页面根部的 [ProfileActionsMenu] 承载:卡片只把自己的开关注册为 [actionsAnchor],再通过 [onActionsClick] 请求打开;卡片自己不判断业务,也不认识任何具体跳转。
 */
@Composable
fun ProfileCard(
    profile: Profile,
    actionsAnchor: AppPopupAnchor,
    onActionsClick: () -> Unit,
    onToggleEnabled: (Profile, Boolean) -> Unit,
    modifier: Modifier = Modifier,
    isDownloading: Boolean = false,
) {
    val spacing = AppTheme.spacing
    val colorScheme = AppTheme.scheme

    // Keep the pill on the user's chosen state while the profile list refreshes. A stale refresh
    // must not flip "当前配置" back to "未启用" for a frame.
    var pendingActive by remember(profile.uuid) { mutableStateOf<Boolean?>(null) }
    val isActive = pendingActive ?: profile.active
    LaunchedEffect(profile.active, pendingActive) {
        val pending = pendingActive ?: return@LaunchedEffect
        // Let a burst of refresh emissions settle before handing the pill back to the list.
        delay(
            if (pending == profile.active) {
                ProfileToggleSettleMillis
            } else {
                ProfileToggleTimeoutMillis
            }
        )
        if (pendingActive == pending) pendingActive = null
    }
    val toggleEnabled = {
        val target = !isActive
        pendingActive = target
        onToggleEnabled(profile, target)
    }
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

    AppCard(
        modifier = modifier.fillMaxWidth().padding(bottom = spacing.space12).horizontalPadding(),
        applyHorizontalPadding = false,
        // 底部留白由 insideMargin 统一提供,进度条不再压到卡片边框。
        insideMargin =
            PaddingValues(
                start = spacing.space12,
                top = spacing.space12,
                end = spacing.space12,
                bottom = spacing.space12,
            ),
        onClick = { if (!isDownloading) onActionsClick() },
    ) {
        // 标题 + 右上角启用开关(独立点击,不触发卡片弹窗)。
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = spacing.space2, end = spacing.space2),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(spacing.space8),
        ) {
            AppText(
                text = profile.name,
                fontSize = UiSp.sp18,
                fontWeight = FontWeight(650),
                color = colorScheme.content,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
            ProfileEnabledToggle(
                isActive = isActive,
                enabled = !isDownloading,
                activeColor = progressColor,
                onToggle = toggleEnabled,
                modifier =
                    Modifier.appPopupAnchor(anchor = actionsAnchor, cornerRadius = AppTheme.radii.radius14)
                        .appPopupAnchorContent(actionsAnchor),
            )
        }

        ProfileTrafficSummary(
            traffic = traffic,
            expiry = expiry,
            fallbackInfoText = fallbackInfoText,
        )
    }
}

/**
 * 开关药丸的着力色:剩余流量偏低时用警示色,否则用主题主色。
 *
 * 卡片与页面根部的 [ProfileActionsMenu] 都要画同一个药丸(弹窗从它morph 出来),所以两边共用这一处取色。
 */
@Composable
internal fun profileActiveColor(profile: Profile): Color =
    if (profile.trafficPreview?.lowTraffic == true) {
        AppTheme.colors.moe.pingWarning
    } else {
        AppTheme.scheme.accent
    }

/**
 * 开关乐观态的保留时长。
 *
 * 点击开关后本地先按目标态渲染,避免列表刷新把「当前配置」闪回「未启用」:
 * - [ProfileToggleSettleMillis]:列表已经回填了同一状态,再等一小段以吞掉连续多次刷新;
 * - [ProfileToggleTimeoutMillis]:列表迟迟没有回写(失败 / 离线),到点也放弃乐观态, 让药丸回到列表的真实状态,而不是永久停在用户点选的位置。
 */
private const val ProfileToggleSettleMillis = 1_000L
private const val ProfileToggleTimeoutMillis = 4_000L

/** 剩余流量、到期徽章与波形进度:卡片下半部分只负责排版,数据与配色由调用方给定。 */
@Composable
private fun ProfileTrafficSummary(
    traffic: ProfileTrafficPreview?,
    expiry: ProfileExpiryPreview?,
    fallbackInfoText: String,
) {
    val spacing = AppTheme.spacing
    val colorScheme = AppTheme.scheme
    val warnColor = AppTheme.colors.moe.pingWarning
    // 剩余流量 + 到期徽章。
    Row(
        modifier = Modifier.fillMaxWidth().padding(top = spacing.space6, start = spacing.space2, end = spacing.space2),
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
            modifier =
                Modifier.fillMaxWidth()
                    .padding(
                        top = spacing.space12,
                        start = spacing.space2,
                        end = spacing.space2,
                    ),
        )
    }
}
