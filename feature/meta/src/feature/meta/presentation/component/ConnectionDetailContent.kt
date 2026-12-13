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

package com.github.yumeyucca.yumebox.feature.meta.presentation.component

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.github.yumeyucca.yumebox.common.util.ByteFormatter
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ConnectionInfo
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.displayTarget
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.hostPort
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.networkName
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.stringOrEmpty
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.Title
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import java.time.DateTimeException
import kotlinx.coroutines.delay
import kotlinx.serialization.json.JsonObject

private const val CONNECTION_LEADING_ICON_BITMAP_SIZE = 96
private const val EmptyDurationText = "00:00:00"

/**
 * Full-page connection detail body. Mirrors the settings-style label/value rows (screenshot reference: large title +
 * card groups) instead of the old bottom sheet.
 */
@Composable
fun ConnectionDetailContent(
    connectionInfo: ConnectionInfo,
    canInterrupt: Boolean,
    isInterrupting: Boolean,
    onInterrupt: () -> Unit,
) {
    val spacing = AppTheme.spacing
    val state = remember(connectionInfo) { connectionInfo.toDetailState() }

    Column(modifier = Modifier.fillMaxWidth()) {
        Title(YumeTxt.Connection.Detail.Section.Info)
        AppCard {
            ConnectionHeaderRow(state = state)
            DetailValueRow(
                title = YumeTxt.Connection.Detail.Label.Host,
                value = state.displayHost.ifEmpty { "—" },
            )
            DetailValueRow(
                title = YumeTxt.Connection.Detail.Label.Protocol,
                value = state.network.uppercase(),
            )
            if (state.process.isNotEmpty()) {
                DetailValueRow(
                    title = YumeTxt.Connection.Detail.Label.Process,
                    value = state.process,
                )
            }
            DetailValueRow(
                title = YumeTxt.Connection.Detail.Label.SourceAddress,
                value = state.sourceAddress.ifEmpty { "—" },
            )
            if (state.destinationAddress.isNotEmpty()) {
                DetailValueRow(
                    title = YumeTxt.Connection.Detail.Label.DestinationAddress,
                    value = state.destinationAddress,
                )
            }
            ElapsedDurationRow(
                title = YumeTxt.Connection.Detail.Label.Duration,
                start = connectionInfo.start,
                isActive = canInterrupt,
            )
            DetailValueRow(
                title = YumeTxt.Connection.Detail.Label.Upload,
                value = ByteFormatter.format(connectionInfo.upload),
                valueColor = AppTheme.colors.protocol.tcp,
            )
            DetailValueRow(
                title = YumeTxt.Connection.Detail.Label.Download,
                value = ByteFormatter.format(connectionInfo.download),
                valueColor = AppTheme.colors.protocol.udp,
            )
        }

        if (connectionInfo.rule.isNotEmpty()) {
            Title(YumeTxt.Connection.Detail.Section.Rule)
            AppCard {
                DetailValueRow(
                    title = YumeTxt.Connection.Detail.Label.Type,
                    value = connectionInfo.rule,
                )
                if (connectionInfo.rulePayload.isNotEmpty()) {
                    DetailValueRow(
                        title = YumeTxt.Connection.Detail.Label.Content,
                        value = connectionInfo.rulePayload,
                    )
                }
            }
        }

        if (connectionInfo.chains.isNotEmpty()) {
            Title(YumeTxt.Connection.Detail.Section.Chain)
            AppCard {
                ProxyChainRow(
                    chains = connectionInfo.chains,
                    modifier =
                        Modifier.padding(
                            horizontal = spacing.space16,
                            vertical = spacing.space12,
                        ),
                )
            }
        }

        if (canInterrupt) {
            Spacer(modifier = Modifier.height(spacing.space16))
            InterruptConnectionButton(
                isInterrupting = isInterrupting,
                onInterrupt = onInterrupt,
                modifier = Modifier.fillMaxWidth().padding(horizontal = spacing.screenHorizontal),
            )
            Spacer(modifier = Modifier.height(spacing.space12))
        }
    }
}

@Composable
private fun ConnectionHeaderRow(state: ConnectionDetailState) {
    val spacing = AppTheme.spacing
    val sizes = AppTheme.sizes
    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = spacing.space16, vertical = spacing.space12),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(spacing.space12),
    ) {
        ConnectionLeadingIcon(
            metadata = state.metadata,
            network = state.network,
            size = sizes.connectionLeadingIconSize,
            bitmapSize = CONNECTION_LEADING_ICON_BITMAP_SIZE,
        )
        AppText(
            text = state.displayHost.ifEmpty { YumeTxt.Connection.Detail.Title },
            style = AppTheme.type.headline1,
            color = AppTheme.scheme.content,
            maxLines = 2,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f),
        )
    }
}

@Composable
private fun DetailValueRow(
    title: String,
    value: String,
    valueColor: Color = AppTheme.scheme.secondaryContent,
) {
    AppSettingsItem(
        title = title,
        endActions = {
            AppText(
                text = value,
                style = AppTheme.type.body2,
                color = valueColor,
                textAlign = TextAlign.End,
                modifier = Modifier.widthIn(max = 220.dp),
            )
        },
    )
}

@Composable
private fun ProxyChainRow(chains: List<String>, modifier: Modifier = Modifier) {
    val spacing = AppTheme.spacing
    val appColors = AppTheme.colors
    FlowRow(
        modifier = modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.spacedBy(spacing.space2),
        verticalArrangement = Arrangement.spacedBy(spacing.space2),
    ) {
        chains.forEachIndexed { index, chain ->
            val isLast = index == chains.lastIndex
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(spacing.space2),
            ) {
                ChainNode(name = chain, isActive = isLast)
                if (!isLast) {
                    AppText(
                        text = "→",
                        style = AppTheme.type.footnote1,
                        color = appColors.connection.chainArrow,
                        modifier = Modifier.padding(horizontal = spacing.space2),
                    )
                }
            }
        }
    }
}

@Composable
private fun InterruptConnectionButton(
    isInterrupting: Boolean,
    onInterrupt: () -> Unit,
    modifier: Modifier = Modifier,
) {
    AppButton(
        onClick = onInterrupt,
        enabled = !isInterrupting,
        modifier = modifier,
        emphasis = AppButtonEmphasis.Primary,
        text =
            if (isInterrupting) {
                YumeTxt.Connection.Detail.Action.Interrupting
            } else {
                YumeTxt.Connection.Detail.Action.Interrupt
            },
    )
}

@Composable
private fun ChainNode(name: String, isActive: Boolean) {
    val spacing = AppTheme.spacing
    val radii = AppTheme.radii
    val opacity = AppTheme.opacity
    val sizes = AppTheme.sizes
    val appColors = AppTheme.colors
    val backgroundColor =
        if (isActive) {
            appColors.connection.chainActive.copy(alpha = opacity.subtleStrong)
        } else {
            AppTheme.scheme.surfaceVariant
        }
    val textColor =
        if (isActive) {
            appColors.connection.chainActive
        } else {
            appColors.connection.chainInactiveText
        }

    Row(
        modifier =
            Modifier.clip(RoundedCornerShape(radii.radius8))
                .background(backgroundColor)
                .padding(
                    horizontal = sizes.nodeChainNodeHorizontalPadding,
                    vertical = sizes.nodeChainNodeVerticalPadding,
                ),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(spacing.space4),
    ) {
        if (isActive) {
            Box(
                modifier =
                    Modifier.size(sizes.nodeChainIndicatorSize)
                        .clip(CircleShape)
                        .background(appColors.connection.chainActive)
            )
        }
        AppText(
            text = name,
            style = AppTheme.type.footnote1.copy(fontSize = 11.sp),
            color = textColor,
            maxLines = 1,
        )
    }
}

internal data class ConnectionDetailState(
    val metadata: JsonObject,
    val displayHost: String,
    val network: String,
    val process: String,
    val sourceAddress: String,
    val destinationAddress: String,
)

internal fun ConnectionInfo.toDetailState(): ConnectionDetailState {
    val process = metadata.stringOrEmpty("process")
    val destinationPort = metadata.stringOrEmpty("destinationPort")
    val sourceIP = metadata.stringOrEmpty("sourceIP")
    val sourcePort = metadata.stringOrEmpty("sourcePort")
    val destinationIP = metadata.stringOrEmpty("destinationIP")

    return ConnectionDetailState(
        metadata = metadata,
        displayHost = displayTarget(),
        network = networkName(),
        process = process,
        sourceAddress = hostPort(sourceIP, sourcePort),
        destinationAddress = hostPort(destinationIP, destinationPort),
    )
}

/**
 * Elapsed time of a live connection isolated to its own row composable so the 1s timer only
 * recomposes the duration label, and stops ticking once the connection is closed.
 */
@Composable
private fun ElapsedDurationRow(
    title: String,
    start: String,
    isActive: Boolean,
) {
    val startInstant =
        remember(start) {
            if (start.isEmpty()) null
            else runCatching { java.time.OffsetDateTime.parse(start).toInstant() }.getOrNull()
        }
    var ticks by remember(startInstant) { mutableIntStateOf(0) }
    LaunchedEffect(startInstant, isActive) {
        if (startInstant == null || !isActive) return@LaunchedEffect
        while (true) {
            delay(1_000L)
            ticks += 1
        }
    }
    val value =
        remember(startInstant, ticks) {
            if (startInstant == null) EmptyDurationText else calculateDuration(startInstant)
        }
    DetailValueRow(title = title, value = value)
}

private fun calculateDuration(startTime: java.time.Instant): String =
    try {
        val now = java.time.Instant.now()
        val duration = java.time.Duration.between(startTime, now)

        val hours = duration.toHours()
        val minutes = duration.toMinutes() % 60
        val seconds = duration.seconds % 60

        "%02d:%02d:%02d".format(hours, minutes, seconds)
    } catch (_: DateTimeException) {
        "00:00:00"
    }
