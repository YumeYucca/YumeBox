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

package com.github.yumeyucca.yumebox.presentation.screen.node

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.keyframes
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ColorProducer
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.Proxy
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.CountryFlagCircle
import com.github.yumeyucca.yumebox.presentation.component.appSinkFeedback
import com.github.yumeyucca.yumebox.presentation.component.appSquircleBackground
import com.github.yumeyucca.yumebox.presentation.component.appSquircleBorder
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.BadgeDollarSign
import com.github.yumeyucca.yumebox.presentation.icon.yume.CircleGauge
import com.github.yumeyucca.yumebox.presentation.icon.yume.Tags
import com.github.yumeyucca.yumebox.presentation.icon.yume.clock
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.resolve
import com.github.yumeyucca.yumebox.presentation.util.extractNodeTags

/** Measured delay rendered as a chip label plus the colour its bucket resolves to. */
@Immutable internal data class NodeLatency(val text: String, val color: Color)

/** "Ping" reads the same in every shipped language, so it stays out of the generated locale files. */
private const val UntestedLatencyText = "Ping"

private const val MaxKeywordChips = 2

@Composable
internal fun nodeLatencyLabel(delay: Int?): NodeLatency =
    when {
        delay == null || delay == 0 -> NodeLatency(UntestedLatencyText, AppTheme.scheme.secondaryContent)
        delay < 0 -> NodeLatency(YumeTxt.Proxy.Node.Timeout, AppTheme.colors.latency.timeout.resolve())
        delay in 1..300 ->
            NodeLatency(
                YumeTxt.Home.NodeInfo.DelayValue.format(delay),
                AppTheme.colors.latency.fast.resolve(),
            )
        delay in 301..1000 ->
            NodeLatency(
                YumeTxt.Home.NodeInfo.DelayValue.format(delay),
                AppTheme.colors.latency.moderate.resolve(),
            )

        else ->
            NodeLatency(
                YumeTxt.Home.NodeInfo.DelayValue.format(delay),
                AppTheme.colors.latency.slow.resolve(),
            )
    }

/** Delay measured by the running core for [proxyName], falling back to the snapshot's own value. */
@Composable
internal fun rememberLiveNodeDelay(proxyName: String, fallbackDelay: Int): Int {
    val delayProvider = LocalProxyDelayFlow.current
    val delayFlow = remember(proxyName, delayProvider) { delayProvider(proxyName) }
    val liveDelay by delayFlow.collectAsState()
    return liveDelay ?: fallbackDelay
}

/** 每种协议只在这张表里描述一次:[badge] 是卡片角标,[name] 是给人看的协议名,为空就显示原始类型串。 以前角标和显示名是两张各三十多行的 when,改一种协议要记得同时改两处。 */
private data class NodeTypeLabel(val badge: String, val name: String? = null)

private val nodeTypeLabels =
    mapOf(
        Proxy.Type.Direct to NodeTypeLabel("DI"),
        Proxy.Type.Reject to NodeTypeLabel("RJ"),
        Proxy.Type.RejectDrop to NodeTypeLabel("RD"),
        Proxy.Type.Compatible to NodeTypeLabel("CP"),
        Proxy.Type.Pass to NodeTypeLabel("PS"),
        Proxy.Type.PassRule to NodeTypeLabel("PR"),
        Proxy.Type.Relay to NodeTypeLabel("RL"),
        Proxy.Type.Selector to NodeTypeLabel("SE"),
        Proxy.Type.Fallback to NodeTypeLabel("FB"),
        Proxy.Type.URLTest to NodeTypeLabel("UT"),
        Proxy.Type.LoadBalance to NodeTypeLabel("LB"),
        Proxy.Type.Smart to NodeTypeLabel("SM"),
        Proxy.Type.Unknown to NodeTypeLabel("UN"),
        Proxy.Type.Shadowsocks to NodeTypeLabel("SS", name = "SS"),
        Proxy.Type.ShadowsocksR to NodeTypeLabel("SR", name = "SSR"),
        Proxy.Type.Snell to NodeTypeLabel("SN"),
        Proxy.Type.Socks5 to NodeTypeLabel("S5", name = "SOCKS5"),
        Proxy.Type.Http to NodeTypeLabel("HT", name = "HTTP"),
        Proxy.Type.Vmess to NodeTypeLabel("VM", name = "VMess"),
        Proxy.Type.Vless to NodeTypeLabel("VL", name = "VLESS"),
        Proxy.Type.Trojan to NodeTypeLabel("TR"),
        Proxy.Type.Hysteria to NodeTypeLabel("HY"),
        Proxy.Type.Hysteria2 to NodeTypeLabel("H2"),
        Proxy.Type.Tuic to NodeTypeLabel("TU", name = "TUIC"),
        Proxy.Type.WireGuard to NodeTypeLabel("WG"),
        Proxy.Type.Dns to NodeTypeLabel("DN", name = "DNS"),
        Proxy.Type.Ssh to NodeTypeLabel("SH", name = "SSH"),
        Proxy.Type.Mieru to NodeTypeLabel("MI"),
        Proxy.Type.AnyTLS to NodeTypeLabel("AT"),
        Proxy.Type.Sudoku to NodeTypeLabel("SU"),
        Proxy.Type.Masque to NodeTypeLabel("MQ"),
        Proxy.Type.TrustTunnel to NodeTypeLabel("TT"),
        Proxy.Type.OpenVPN to NodeTypeLabel("OP"),
        Proxy.Type.Tailscale to NodeTypeLabel("Tl"),
        Proxy.Type.GostRelay to NodeTypeLabel("GR"),
    )

internal fun displayName(type: String): String = nodeTypeLabels[type]?.name ?: type

internal fun iconLabel(type: String): String = nodeTypeLabels[type]?.badge ?: type.take(2).uppercase()

@Composable
internal fun RotatingCircleGauge(
    isRotating: Boolean,
    modifier: Modifier = Modifier,
    tint: Color = AppTheme.scheme.accent,
    contentDescription: String? = YumeTxt.Proxy.Action.Test,
) {
    val iconModifier =
        if (isRotating) {
            val rotation =
                rememberInfiniteTransition(label = "circle_gauge_rotation")
                    .animateFloat(
                        initialValue = 0f,
                        targetValue = 360f,
                        animationSpec =
                            infiniteRepeatable(animation = tween(durationMillis = 1000, easing = LinearEasing)),
                        label = "circle_gauge_rotation_value",
                    )
            modifier.graphicsLayer { rotationZ = rotation.value }
        } else {
            modifier
        }

    AppIcon(
        imageVector = Yume.CircleGauge,
        contentDescription = contentDescription,
        tint = tint,
        modifier = iconModifier,
    )
}

@Composable
internal fun NodeSelectableCard(
    isSelected: Boolean,
    onClick: (() -> Unit)?,
    modifier: Modifier = Modifier,
    paddingVertical: Dp,
    paddingHorizontal: Dp = UiDp.dp16,
    cornerRadius: Dp = UiDp.dp24,
    content: @Composable BoxScope.(isSelected: Boolean) -> Unit,
) {
    val hapticFeedback = LocalHapticFeedback.current
    val selection =
        animateFloatAsState(
            targetValue = if (isSelected) 1f else 0f,
            animationSpec = tween(360),
            label = "node_card_selection",
        )
    val showBorder by remember { derivedStateOf { selection.value > 0.001f } }
    val click =
        onClick?.let { click ->
            Modifier.clickable(
                interactionSource = remember { MutableInteractionSource() },
                indication = appSinkFeedback(),
                onClick = {
                    if (!isSelected) hapticFeedback.performHapticFeedback(HapticFeedbackType.VirtualKey)
                    click()
                },
            )
        } ?: Modifier
    Box(
        modifier =
            modifier
                .fillMaxWidth()
                .semantics { selected = isSelected }
                .appSquircleBackground(AppTheme.scheme.surfaceContainer, cornerRadius)
                .then(click)
                .padding(horizontal = paddingHorizontal, vertical = paddingVertical)
    ) {
        content(isSelected)
        if (showBorder) {
            Spacer(
                Modifier.matchParentSize()
                    .graphicsLayer { alpha = selection.value }
                    .appSquircleBorder(
                        width = AppTheme.sizes.nodeCardBorderWidth,
                        color = AppTheme.scheme.accent,
                        cornerRadius = cornerRadius,
                    )
            )
        }
    }
}

@Composable
internal fun NodeCard(
    proxy: Proxy,
    isSelected: Boolean,
    onClick: ((String) -> Unit)?,
    onTestClick: ((String) -> Unit)? = null,
    isDelayTesting: Boolean? = null,
    modifier: Modifier = Modifier,
    showCountryFlag: Boolean = true,
    compact: Boolean = false,
) {
    val sizes = AppTheme.sizes
    val onCardClick = onClick?.let { click -> { click(proxy.name) } }

    NodeSelectableCard(
        isSelected = isSelected,
        onClick = onCardClick,
        modifier = modifier,
        paddingVertical = sizes.nodeCardPaddingVertical,
        paddingHorizontal = if (compact) UiDp.dp12 else sizes.nodeCardPaddingHorizontal,
        cornerRadius = if (compact) UiDp.dp20 else UiDp.dp24,
    ) { selected ->
        val presentation =
            remember(proxy.name, proxy.title) {
                resolveProxyDisplayPresentation(name = proxy.name, title = proxy.title)
            }
        if (compact) {
            NodeCompactCardContent(
                proxy = proxy,
                presentation = presentation,
                isDelayTesting = isDelayTesting,
                onTestClick = onTestClick,
                showCountryFlag = showCountryFlag,
            )
        } else {
            val tags = remember(proxy.name) { extractNodeTags(proxy.name) }
            val typeLabel = remember(proxy.type) { displayName(proxy.type) }
            val iconLabel = remember(proxy.type) { iconLabel(proxy.type) }
            val keywords = tags.keywords
            val hiddenKeywords = keywords.size - MaxKeywordChips

            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(sizes.nodeCardContentGap),
            ) {
                NodeLargeIcon(
                    countryCode = presentation.countryCode,
                    showCountryFlag = showCountryFlag,
                    typeName = iconLabel,
                )

                Column(
                    modifier = Modifier.weight(1f),
                    verticalArrangement = Arrangement.spacedBy(sizes.nodeCardTitleGap),
                ) {
                    Box(
                        Modifier.heightIn(min = UiDp.dp24),
                        contentAlignment = Alignment.CenterStart,
                    ) {
                        NodeDisplayName(presentation.displayName)
                    }

                    val chipSpacing = Arrangement.spacedBy(sizes.listItemVerticalMinimal)
                    Row(
                        modifier = Modifier.fillMaxWidth().heightIn(min = UiDp.dp20),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = chipSpacing,
                    ) {
                        Row(
                            modifier = Modifier.weight(1f, fill = false).clipToBounds(),
                            horizontalArrangement = chipSpacing,
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            NodeTagChip(typeLabel)
                            keywords.take(MaxKeywordChips).forEach { keyword -> NodeTagChip(keyword) }
                            tags.multiplier?.let { multiplier ->
                                if (multiplier > 0f) NodeMultiplierChip(multiplier)
                            }
                            if (hiddenKeywords > 0) NodeTagChip("+$hiddenKeywords")
                        }
                        LiveNodeLatencyChip(
                            proxy = proxy,
                            isDelayTesting = isDelayTesting,
                            onTestClick = onTestClick,
                        )
                    }
                }
                NodeSelectionTag(isSelected = selected)
            }
        }
    }
}

@Composable
private fun NodeCompactCardContent(
    proxy: Proxy,
    presentation: ProxyDisplayPresentation,
    isDelayTesting: Boolean?,
    onTestClick: ((String) -> Unit)?,
    showCountryFlag: Boolean,
) {
    val iconLabel = remember(proxy.type) { iconLabel(proxy.type) }

    Column(verticalArrangement = Arrangement.spacedBy(AppTheme.sizes.nodeCardTitleGap)) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(UiDp.dp6),
        ) {
            NodeLargeIcon(
                countryCode = presentation.countryCode,
                showCountryFlag = showCountryFlag,
                typeName = iconLabel,
                compact = true,
            )
            NodeDisplayName(
                presentation.displayName,
                modifier = Modifier.weight(1f),
            )
        }

        Row(
            modifier = Modifier.fillMaxWidth().heightIn(min = UiDp.dp20),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            AppText(
                text = proxy.type,
                style = AppTheme.type.footnote1,
                color = AppTheme.scheme.secondaryContent,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
            Box(modifier = Modifier.padding(start = UiDp.dp8)) {
                LiveNodeLatencyChip(
                    proxy = proxy,
                    isDelayTesting = isDelayTesting,
                    onTestClick = onTestClick,
                )
            }
        }
    }
}

/** A node's name: one line, one style, wherever a card shows it. */
@Composable
private fun NodeDisplayName(name: String, modifier: Modifier = Modifier) {
    val baseStyle = AppTheme.type.body2
    val style =
        remember(baseStyle) {
            baseStyle.copy(fontWeight = FontWeight.SemiBold)
        }
    AppText(
        text = name,
        style = style,
        color = AppTheme.scheme.content,
        maxLines = 1,
        overflow = TextOverflow.Ellipsis,
        modifier = modifier,
    )
}

@Composable
private fun LiveNodeLatencyChip(
    proxy: Proxy,
    isDelayTesting: Boolean?,
    onTestClick: ((String) -> Unit)?,
) {
    val latency = rememberNodeDelayLabel(proxy)
    val testing =
        if (isDelayTesting != null) {
            isDelayTesting
        } else {
            val delayTests = LocalDelayTestState.current
            val derived by
                remember(delayTests, proxy.name) {
                    derivedStateOf { proxy.name in delayTests.value.proxyNames }
                }
            derived
        }
    NodeLatencyChip(
        label = latency.text,
        color = latency.color,
        isTesting = testing,
        onClick = onTestClick?.let { test -> { test(proxy.name) } },
    )
}

@Composable
private fun rememberNodeDelayLabel(proxy: Proxy): NodeLatency =
    nodeLatencyLabel(rememberLiveNodeDelay(proxy.name, proxy.delay))

@Composable
internal fun NodeLargeIcon(
    modifier: Modifier = Modifier,
    countryCode: String?,
    showCountryFlag: Boolean,
    typeName: String,
    compact: Boolean = false,
) {
    val sizes = AppTheme.sizes
    val backgroundColor = AppTheme.scheme.content.copy(alpha = .065f)
    Box(
        modifier =
            modifier
                .size(if (compact) UiDp.dp28 else sizes.nodeLargeIconSize)
                .clip(RoundedCornerShape(if (compact) UiDp.dp9 else sizes.nodeLargeIconCornerRadius))
                .background(backgroundColor),
        contentAlignment = Alignment.Center,
    ) {
        if (showCountryFlag) {
            CountryFlagCircle(
                countryCode = countryCode,
                size = if (compact) UiDp.dp20 else sizes.nodeLargeIconFlagSize,
            )
        } else {
            AppText(
                text = typeName.take(2),
                style = AppTheme.type.footnote1,
                color = AppTheme.scheme.secondaryContent,
            )
        }
    }
}

@Composable
private fun NodeTagChip(text: String, modifier: Modifier = Modifier) {
    NodeChip(
        text = text,
        color = AppTheme.scheme.secondaryContent,
        background = AppTheme.scheme.secondaryContent.copy(alpha = AppTheme.opacity.faint),
        modifier = modifier,
    )
}

@Composable
private fun NodeMultiplierChip(multiplier: Float) {
    val isHigh = multiplier >= 2.0f
    val color = if (isHigh) AppTheme.colors.status.destructive else AppTheme.scheme.accent
    val background =
        if (isHigh) AppTheme.colors.status.destructiveContainer else color.copy(alpha = AppTheme.opacity.faint)
    val label = if (multiplier == multiplier.toLong().toFloat()) "×${multiplier.toLong()}" else "×$multiplier"
    NodeChip(
        text = label,
        color = color,
        background = background,
        leading = {
            AppIcon(
                imageVector = Yume.BadgeDollarSign,
                contentDescription = null,
                tint = color,
                modifier = Modifier.size(AppTheme.sizes.nodeTagIconSize),
            )
        },
    )
}

@Composable
private fun NodeLatencyChip(
    label: String,
    color: Color,
    isTesting: Boolean,
    onClick: (() -> Unit)?,
) {
    val iconSize = AppTheme.sizes.nodeTagIconSize
    NodeChip(
        text = label,
        color = color,
        background = color.copy(alpha = AppTheme.opacity.faint),
        modifier = Modifier.widthIn(min = UiDp.dp48),
        onClick = onClick,
        enabled = !isTesting,
        tabularDigits = true,
        leading = {
            Box(Modifier.size(iconSize), contentAlignment = Alignment.Center) {
                if (isTesting) {
                    RotatingCircleGauge(
                        isRotating = true,
                        modifier = Modifier.size(iconSize),
                        tint = color,
                        contentDescription = null,
                    )
                } else {
                    AppIcon(
                        imageVector = Yume.clock,
                        contentDescription = if (onClick == null) null else YumeTxt.Proxy.Action.Test,
                        tint = color,
                        modifier = Modifier.size(iconSize),
                    )
                }
            }
        },
    )
}

/** Capsule drawn directly on the node card; no clip layer and one text node. */
@Composable
private fun NodeChip(
    text: String,
    color: Color,
    background: Color,
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null,
    enabled: Boolean = true,
    tabularDigits: Boolean = false,
    leading: (@Composable () -> Unit)? = null,
) {
    val spacing = AppTheme.spacing
    val baseStyle = AppTheme.type.chip
    val style =
        remember(baseStyle, tabularDigits) {
            if (tabularDigits) baseStyle.copy(fontFeatureSettings = "tnum") else baseStyle
        }
    val colorProducer = remember(color) { ColorProducer { color } }
    val click =
        if (onClick == null) {
            Modifier
        } else {
            Modifier.clickable(
                interactionSource = remember { MutableInteractionSource() },
                indication = appSinkFeedback(),
                enabled = enabled,
                onClick = onClick,
            )
        }
    val capsule =
        Modifier.drawBehind { drawRoundRect(color = background, cornerRadius = CornerRadius(size.height / 2)) }
            .then(click)
    Row(
        modifier = modifier.then(capsule).height(UiDp.dp20).padding(horizontal = UiDp.dp7),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(spacing.space3),
    ) {
        leading?.invoke()
        BasicText(
            text = text,
            style = style,
            color = colorProducer,
            maxLines = 1,
            softWrap = false,
        )
    }
}

@Composable
private fun NodeSelectionTag(isSelected: Boolean) {
    val scale = remember { Animatable(if (isSelected) 0.72f else 1f) }

    LaunchedEffect(isSelected) {
        if (isSelected) {
            scale.snapTo(0.72f)
            scale.animateTo(
                targetValue = 1f,
                animationSpec =
                    keyframes {
                        durationMillis = 260
                        1.1f at 150 using FastOutSlowInEasing
                    },
            )
        }
    }
    if (!isSelected) return
    AppIcon(
        imageVector = Yume.Tags,
        contentDescription = null,
        tint = AppTheme.scheme.accent,
        modifier =
            Modifier.size(UiDp.dp24).graphicsLayer {
                scaleX = scale.value
                scaleY = scale.value
            },
    )
}
