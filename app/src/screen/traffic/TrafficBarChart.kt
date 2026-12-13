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

package com.github.yumeyucca.yumebox.screen.traffic

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.common.util.ByteFormatter
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.BarChartItem
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.appSquircleBackground
import com.github.yumeyucca.yumebox.presentation.component.appSquircleSurface
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.UiSp

/**
 * Traffic chart shared by the 24-hour and seven-day views.
 *
 * [animationKey] identifies a chart session. Live traffic updates deliberately do not participate in the key, so
 * polling cannot restart the entrance animation.
 */
@Composable
internal fun TrafficBarChart(
    items: List<BarChartItem>,
    modifier: Modifier = Modifier,
    animationKey: Any? = null,
    averageValue: Long? = null,
    averageLabel: String? = null,
    showSelectionTip: Boolean = false,
    tipTitleFor: (BarChartItem) -> String = { it.label },
    chartHeight: Dp = AppTheme.sizes.trafficBarChartHeight,
    barWidth: Dp = AppTheme.sizes.trafficBarWidth,
) {
    val spacing = AppTheme.spacing
    val radii = AppTheme.radii
    val sizes = AppTheme.sizes
    val displayItems = items.ifEmpty { listOf(BarChartItem("", 0L)) }
    val slotCount = displayItems.size
    val safeMaxValue = maxOf(displayItems.maxOfOrNull(BarChartItem::value) ?: 0L, averageValue ?: 0L).coerceAtLeast(1L)
    val hasTraffic = displayItems.any { it.value > 0L }

    val growth = remember(animationKey) { Animatable(0f) }
    LaunchedEffect(animationKey, hasTraffic) {
        if (hasTraffic) {
            growth.snapTo(0f)
            growth.animateTo(
                targetValue = 1f,
                animationSpec = tween(durationMillis = 1200, easing = FastOutSlowInEasing),
            )
        } else {
            growth.snapTo(1f)
        }
    }

    val defaultIndex =
        displayItems.indexOfFirst(BarChartItem::isHighlighted).takeIf { it >= 0 } ?: displayItems.lastIndex
    var internalSelectedIndex by remember(animationKey, slotCount) { mutableIntStateOf(defaultIndex) }
    val activeIndex = internalSelectedIndex.takeIf { it in displayItems.indices } ?: defaultIndex
    val averageFraction =
        averageValue?.takeIf { it > 0L }?.let { (it.toFloat() / safeMaxValue.toFloat()).coerceIn(0f, 1f) }

    val horizontalGridColor = AppTheme.scheme.content.copy(alpha = 0.12f)
    val verticalGridColor = AppTheme.scheme.content.copy(alpha = 0.24f)
    val guideColor = AppTheme.scheme.content.copy(alpha = 0.28f)
    val labelColor = AppTheme.scheme.secondaryContent
    // One ramp for every bar: the selected bar is the full-strength accent, the rest sit just
    // under it, so selection reads as emphasis rather than as a second series.
    val barColor = AppTheme.scheme.accent
    val averageLineColor = AppTheme.scheme.accent.copy(alpha = 0.48f)
    val tipBubbleHeight = UiDp.dp60
    val tipHeight = if (showSelectionTip) UiDp.dp72 else UiDp.dp0
    val scaleWidth = UiDp.dp60

    Column(modifier = modifier.fillMaxWidth()) {
        BoxWithConstraints(modifier = Modifier.fillMaxWidth().height(chartHeight)) {
            val plotWidth = (maxWidth - scaleWidth).coerceAtLeast(UiDp.dp1)
            val plotHeight = (chartHeight - tipHeight).coerceAtLeast(UiDp.dp1)
            val slotWidth = plotWidth / slotCount
            val actualBarWidth = barWidth.coerceAtMost(slotWidth * 0.68f)

            if (showSelectionTip && activeIndex in displayItems.indices) {
                val selectedCenter = slotWidth * (activeIndex + 0.5f)
                Canvas(modifier = Modifier.width(plotWidth).fillMaxHeight()) {
                    drawLine(
                        color = guideColor,
                        start = Offset(selectedCenter.toPx(), tipBubbleHeight.toPx()),
                        end = Offset(selectedCenter.toPx(), size.height),
                        strokeWidth = UiDp.dp0_75.toPx(),
                    )
                }
            }

            val density = LocalDensity.current
            val dashPx = with(density) { UiDp.dp3.toPx() }
            val verticalDash = remember(dashPx) { PathEffect.dashPathEffect(floatArrayOf(dashPx, dashPx)) }
            Box(modifier = Modifier.width(plotWidth).height(plotHeight).align(Alignment.BottomStart)) {
                Canvas(modifier = Modifier.fillMaxSize()) {
                    val thinStroke = UiDp.dp0_5.toPx()

                    drawLine(
                        color = horizontalGridColor,
                        start = Offset.Zero,
                        end = Offset(size.width, 0f),
                        strokeWidth = thinStroke,
                    )
                    val midY = size.height / 2f
                    drawLine(
                        color = horizontalGridColor,
                        start = Offset(0f, midY),
                        end = Offset(size.width, midY),
                        strokeWidth = thinStroke,
                    )
                    drawLine(
                        color = horizontalGridColor,
                        start = Offset(0f, size.height),
                        end = Offset(size.width, size.height),
                        strokeWidth = thinStroke,
                    )

                    val verticalStep = if (slotCount == 24) 6 else 1
                    var position = 0
                    while (position <= slotCount) {
                        val x = size.width * position / slotCount
                        drawLine(
                            color = verticalGridColor,
                            start = Offset(x, 0f),
                            end = Offset(x, size.height),
                            strokeWidth = thinStroke,
                            pathEffect = verticalDash,
                        )
                        position += verticalStep
                    }

                    averageFraction?.let { fraction ->
                        val y = size.height * (1f - fraction)
                        drawLine(
                            color = averageLineColor,
                            start = Offset(0f, y),
                            end = Offset(size.width, y),
                            strokeWidth = UiDp.dp1_25.toPx(),
                        )
                    }
                }

                Row(
                    modifier = Modifier.fillMaxSize(),
                    horizontalArrangement = Arrangement.SpaceEvenly,
                    verticalAlignment = Alignment.Bottom,
                ) {
                    displayItems.forEachIndexed { index, item ->
                        val targetFraction = (item.value.toFloat() / safeMaxValue.toFloat()).coerceIn(0f, 1f)
                        Box(
                            modifier =
                                Modifier.weight(1f).fillMaxHeight().clickable(
                                    enabled = showSelectionTip,
                                    indication = null,
                                    interactionSource = remember { MutableInteractionSource() },
                                ) {
                                    internalSelectedIndex = index
                                },
                            contentAlignment = Alignment.BottomCenter,
                        ) {
                            if (targetFraction > 0f) {
                                Spacer(
                                    modifier =
                                        Modifier.width(actualBarWidth)
                                            .fillMaxHeight(targetFraction)
                                            .appSquircleBackground(
                                                if (index == activeIndex && showSelectionTip) {
                                                    barColor
                                                } else {
                                                    barColor.copy(alpha = 0.92f)
                                                },
                                                topStart = radii.radius4,
                                                topEnd = radii.radius4,
                                                bottomEnd = UiDp.dp0,
                                                bottomStart = UiDp.dp0,
                                            )
                                            // Scaling in the draw layer keeps the entrance animation off the
                                            // composition and layout phases: a tab switch only redraws bars.
                                            .graphicsLayer {
                                                scaleY = growth.value
                                                transformOrigin = TransformOrigin(0.5f, 1f)
                                            }
                                )
                            }
                        }
                    }
                }
            }

            Box(
                modifier =
                    Modifier.width(scaleWidth)
                        .height(plotHeight)
                        .align(Alignment.BottomEnd)
                        .padding(start = spacing.space8)
            ) {
                ScaleLabel(ByteFormatter.format(safeMaxValue), Modifier.align(Alignment.TopStart))
                ScaleLabel(ByteFormatter.format(safeMaxValue / 2), Modifier.align(Alignment.CenterStart))
                ScaleLabel("0", Modifier.align(Alignment.BottomStart))

                if (averageFraction != null && !averageLabel.isNullOrBlank()) {
                    val labelHeight = UiDp.dp16
                    val top =
                        (plotHeight * (1f - averageFraction) - labelHeight / 2f).coerceIn(
                            UiDp.dp0,
                            plotHeight - labelHeight,
                        )
                    AppText(
                        text = averageLabel,
                        modifier = Modifier.offset(y = top),
                        style = AppTheme.type.footnote1.copy(fontSize = UiSp.sp10),
                        color = AppTheme.scheme.content,
                        fontWeight = FontWeight.Medium,
                        maxLines = 1,
                    )
                }
            }

            if (showSelectionTip && activeIndex in displayItems.indices) {
                val selectedItem = displayItems[activeIndex]
                val selectedCenter = slotWidth * (activeIndex + 0.5f)
                val bubbleWidth = UiDp.dp136.coerceAtMost(maxWidth)
                val bubbleLeft =
                    (selectedCenter - bubbleWidth / 2f).coerceIn(
                        UiDp.dp0,
                        (maxWidth - bubbleWidth).coerceAtLeast(UiDp.dp0),
                    )
                Box(
                    modifier =
                        Modifier.offset(x = bubbleLeft)
                            .width(bubbleWidth)
                            .height(tipBubbleHeight)
                            .appSquircleSurface(AppTheme.scheme.content.copy(alpha = 0.06f), radii.radius14)
                            .padding(horizontal = spacing.space14, vertical = spacing.space10)
                ) {
                    Column(verticalArrangement = Arrangement.spacedBy(spacing.space2)) {
                        AppText(
                            text = tipTitleFor(selectedItem),
                            style = AppTheme.type.footnote1.copy(fontSize = UiSp.sp11),
                            color = labelColor,
                            maxLines = 1,
                        )
                        AppText(
                            text = ByteFormatter.format(selectedItem.value),
                            style = AppTheme.type.body2,
                            color = AppTheme.scheme.content,
                            fontWeight = FontWeight.SemiBold,
                            maxLines = 1,
                        )
                    }
                }
            }
        }

        Spacer(modifier = Modifier.height(spacing.space8))

        BoxWithConstraints(modifier = Modifier.fillMaxWidth().height(sizes.trafficBarLabelHeight)) {
            val plotWidth = (maxWidth - scaleWidth).coerceAtLeast(UiDp.dp1)
            val slotWidth = plotWidth / slotCount
            val labelWidth = if (slotCount == 24) UiDp.dp44 else slotWidth
            displayItems.forEachIndexed { index, item ->
                if (item.label.isEmpty()) return@forEachIndexed
                val center = slotWidth * (index + 0.5f)
                val left =
                    (center - labelWidth / 2f).coerceIn(
                        UiDp.dp0,
                        (plotWidth - labelWidth).coerceAtLeast(UiDp.dp0),
                    )
                AppText(
                    text = item.label,
                    modifier = Modifier.offset(x = left).width(labelWidth),
                    style = AppTheme.type.footnote1.copy(fontSize = UiSp.sp10),
                    color =
                        if (showSelectionTip && index == activeIndex) {
                            AppTheme.scheme.accent
                        } else {
                            labelColor
                        },
                    textAlign = TextAlign.Center,
                    maxLines = 1,
                )
            }
        }
    }
}

@Composable
private fun ScaleLabel(text: String, modifier: Modifier = Modifier) {
    AppText(
        text = text,
        modifier = modifier.wrapContentWidth(),
        style = AppTheme.type.footnote1.copy(fontSize = UiSp.sp10),
        color = AppTheme.scheme.secondaryContent,
        maxLines = 1,
    )
}
