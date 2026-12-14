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

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ConnectionInfo
import com.github.yumeyucca.yumebox.core.util.ByteFormatter
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.displayTarget
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.hostPort
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.networkName
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.stringOrEmpty
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import java.time.DateTimeException
import kotlinx.coroutines.delay
import kotlinx.serialization.json.JsonObject

private const val EmptyDurationText = "00:00:00"

/**
 * The body of the connection details sheet: grouped Glasmio rows for connection info, rule, proxy chain and the
 * interrupt action, all inside the sheet rather than as a full page.
 */
@Composable
fun ConnectionDetailContent(
    connectionInfo: ConnectionInfo,
    canInterrupt: Boolean,
    isInterrupting: Boolean,
    onInterrupt: () -> Unit,
) {
    val state = remember(connectionInfo) { connectionInfo.toDetailState() }
    val section = YumeTxt.Connection.Detail.Section
    val label = YumeTxt.Connection.Detail.Label

    Column(
        modifier = Modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(UiDp.dp12),
    ) {
        DetailSheetSection(section.Info) {
            GlasmioListRow(
                title = state.displayHost.ifEmpty { YumeTxt.Connection.Detail.Title },
                leading = {
                    ConnectionLeadingIcon(
                        metadata = state.metadata,
                        network = state.network,
                        size = UiDp.dp28,
                    )
                },
                showDisclosure = false,
            )
            DetailValueRow(
                title = label.Host,
                value = state.displayHost.ifEmpty { "—" },
            )
            DetailValueRow(
                title = label.Protocol,
                value = state.network.uppercase(),
            )
            if (state.process.isNotEmpty()) {
                DetailValueRow(
                    title = label.Process,
                    value = state.process,
                )
            }
            DetailValueRow(
                title = label.SourceAddress,
                value = state.sourceAddress.ifEmpty { "—" },
            )
            if (state.destinationAddress.isNotEmpty()) {
                DetailValueRow(
                    title = label.DestinationAddress,
                    value = state.destinationAddress,
                )
            }
            ElapsedDurationRow(
                title = label.Duration,
                start = connectionInfo.start,
                isActive = canInterrupt,
            )
            DetailValueRow(
                title = label.Upload,
                value = ByteFormatter.format(connectionInfo.upload),
                valueColor = AppTheme.colors.protocol.tcp,
            )
            DetailValueRow(
                title = label.Download,
                value = ByteFormatter.format(connectionInfo.download),
                valueColor = AppTheme.colors.protocol.udp,
            )
        }

        if (connectionInfo.rule.isNotEmpty()) {
            DetailSheetSection(section.Rule) {
                DetailValueRow(
                    title = label.Type,
                    value = connectionInfo.rule,
                )
                if (connectionInfo.rulePayload.isNotEmpty()) {
                    DetailValueRow(
                        title = label.Content,
                        value = connectionInfo.rulePayload,
                    )
                }
            }
        }

        if (connectionInfo.chains.isNotEmpty()) {
            DetailSheetSection(section.Chain) {
                DetailValueRow(
                    title = label.Chain,
                    value = connectionInfo.chains.joinToString(" → "),
                )
            }
        }

        if (canInterrupt) {
            GlasmioGroupedList {
                GlasmioListRow(
                    title =
                        if (isInterrupting) {
                            YumeTxt.Connection.Detail.Action.Interrupting
                        } else {
                            YumeTxt.Connection.Detail.Action.Interrupt
                        },
                    showDisclosure = false,
                    enabled = !isInterrupting,
                    titleColor = GlasmioTheme.colors.destructive,
                    onClick = onInterrupt,
                )
            }
        }
    }
}

/** One labelled sheet section, matching the shared form sheet section title and grouped-list layout. */
@Composable
private fun DetailSheetSection(
    title: String,
    content: @Composable ColumnScope.() -> Unit,
) {
    Column(
        modifier = Modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(UiDp.dp8),
    ) {
        AppText(
            text = title,
            style = GlasmioTheme.textStyles.subheadline.copy(fontWeight = FontWeight.Normal),
            color = GlasmioTheme.colors.secondaryContent,
            modifier =
                Modifier.padding(top = UiDp.dp12, start = UiDp.dp16, end = UiDp.dp16)
                    .semantics { heading() },
        )
        GlasmioGroupedList(content = content)
    }
}

@Composable
private fun DetailValueRow(
    title: String,
    value: String,
    valueColor: Color = GlasmioTheme.colors.secondaryContent,
) {
    GlasmioListRow(
        title = title,
        showDisclosure = false,
        trailing = {
            AppText(
                text = value,
                style = GlasmioTheme.textStyles.body,
                color = valueColor,
                textAlign = TextAlign.End,
                modifier = Modifier.widthIn(max = 220.dp),
            )
        },
    )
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
 * Elapsed time of a live connection isolated to its own row composable so the 1s timer only recomposes the duration
 * label, and stops ticking once the connection is closed.
 */
@Composable
private fun ElapsedDurationRow(
    title: String,
    start: String,
    isActive: Boolean,
) {
    val startInstant =
        remember(start) {
            if (start.isEmpty()) null else runCatching { java.time.OffsetDateTime.parse(start).toInstant() }.getOrNull()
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
