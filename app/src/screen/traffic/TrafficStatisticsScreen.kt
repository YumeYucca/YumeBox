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

@file:Suppress("FunctionName", "UnusedVariable")

package com.github.yumeyucca.yumebox.screen.traffic

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.common.util.ByteFormatter
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.AppTrafficUsage
import com.github.yumeyucca.yumebox.data.model.StatisticsTimeRange
import com.github.yumeyucca.yumebox.data.model.maxAttributedBytes
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.TrafficStatisticsUiState
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.TrafficStatisticsViewModel
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.TrafficTotals
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import java.text.Collator
import org.koin.androidx.compose.koinViewModel

private enum class AppTrafficSortMode {
    NAME,
    USAGE,
}

/** Localized label, resolved per read so a locale switch is visible without touching the enum. */
private val AppTrafficSortMode.label: String
    get() =
        when (this) {
            AppTrafficSortMode.NAME -> YumeTxt.TrafficStatistics.Metric.SortByName
            AppTrafficSortMode.USAGE -> YumeTxt.TrafficStatistics.Metric.SortByUsage
        }

/** A non-zero share keeps a sliver of fill, so a tiny usage never reads as "nothing here". */
private const val MinTrafficBarFraction = 0.02f

/**
 * Everything today and this week differ in — wording and chart geometry — so the differences live in one place instead
 * of scattered boolean ternaries.
 */
private data class TrafficRangePresentation(
    val appsSectionTitle: String,
    val summaryCaption: String,
    val chartHeight: Dp,
    val barWidth: Dp,
    val isToday: Boolean,
)

@Composable
private fun trafficRangePresentation(range: StatisticsTimeRange): TrafficRangePresentation {
    val componentSizes = AppTheme.sizes
    val today = range == StatisticsTimeRange.TODAY
    return TrafficRangePresentation(
        appsSectionTitle =
            if (today) {
                YumeTxt.TrafficStatistics.Section.TodayApps
            } else {
                YumeTxt.TrafficStatistics.Section.WeekApps
            },
        summaryCaption =
            if (today) {
                YumeTxt.TrafficStatistics.Summary.TodayTraffic
            } else {
                YumeTxt.TrafficStatistics.Summary.WeekTraffic
            },
        chartHeight = if (today) componentSizes.trafficChartHeight else componentSizes.trafficBarChartHeight,
        barWidth = if (today) UiDp.dp8 else componentSizes.trafficBarWidth,
        isToday = today,
    )
}

private const val TrafficSummaryCardKey = "__traffic_summary_card__"
private const val TrafficAppsHeaderKey = "__traffic_apps_header__"

/**
 * Screen-time-style traffic statistics with day/week charts and one app-usage list. Large TopBar title is left as-is.
 *
 * Only [TrafficSummaryCard] is rebuilt on a live update, so a switch between today and the week walks the same keyed
 * rows and the app list keeps its icons, names and positions.
 */
@Composable
fun TrafficStatisticsScreen() {
    val viewModel = koinViewModel<TrafficStatisticsViewModel>()
    val scrollBehavior = rememberAppScrollBehavior()
    val spacing = AppTheme.spacing
    // The tab row travels with this page, so it keeps its position across range switches.
    val listState = rememberLazyListState()

    val uiState by viewModel.uiState.collectAsState()
    // The row follows the tap; the cards follow the derived state, which changes only when its range is computed.
    val selectedRange by viewModel.selectedTimeRange.collectAsState()
    var appSortMode by rememberSaveable { mutableStateOf(AppTrafficSortMode.USAGE) }
    // The collator binds the locale it was created with; an in-app language switch must not keep the old collation.
    val locale = LocalConfiguration.current.locales[0]
    val appNameCollator = remember(locale) { Collator.getInstance(locale) }
    val displayedApps =
        remember(uiState.topApps, appSortMode, appNameCollator) {
            when (appSortMode) {
                AppTrafficSortMode.NAME ->
                    uiState.topApps.sortedWith { left, right ->
                        appNameCollator.compare(left.appName, right.appName)
                    }

                AppTrafficSortMode.USAGE -> uiState.topApps.sortedByDescending(AppTrafficUsage::totalBytes)
            }
        }
    val timeRanges = StatisticsTimeRange.entries
    val selectedTabIndex = selectedRange.ordinal
    // Reads the theme, so it recomposes with the screen on a theme switch like the cards below it.
    val presentation = trafficRangePresentation(uiState.selectedTimeRange)
    val chartAverage = uiState.chartAverage.takeIf { !presentation.isToday && it > 0L }

    AppScaffold(
        topBar = {
            TopBar(
                title = YumeTxt.TrafficStatistics.Title,
                scrollBehavior = scrollBehavior,
            )
        }
    ) { innerPadding ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
            lazyListState = listState,
        ) {
            stickySegmentedTabs(
                key = "__time_range_tabs__",
                tabs = timeRanges.map { it.label },
                selectedTabIndex = selectedTabIndex,
                onTabSelected = { index -> timeRanges.getOrNull(index)?.let(viewModel::setTimeRange) },
                tabRowPadding = spacing.screenHorizontal,
                // The band owns the 4dp band gutters; this adds the card's 8dp top gap, so the row-to-card spacing is
                // one 12dp constant that stays put instead of a spacer row scrolling away under the pinned row.
                bottomPadding = spacing.space8,
            )

            item(key = TrafficSummaryCardKey) {
                TrafficSummaryCard(
                    state = uiState,
                    presentation = presentation,
                    chartAverage = chartAverage,
                )
            }

            item(key = TrafficAppsHeaderKey) {
                Spacer(modifier = Modifier.height(spacing.space12))
                TrafficAppsHeader(
                    presentation = presentation,
                    appSortMode = appSortMode,
                    onSortModeChange = { appSortMode = it },
                )
            }

            trafficAppItems(displayedApps, uiState.summary)
        }
    }
}

/**
 * The card header with the sort dropdown.
 *
 * A lazy item cannot open a card that later items fill, so the rows continue the card themselves: each draws its slice
 * of the card surface, and only the header above and the last row below round their corners.
 */
@Composable
private fun TrafficAppsHeader(
    presentation: TrafficRangePresentation,
    appSortMode: AppTrafficSortMode,
    onSortModeChange: (AppTrafficSortMode) -> Unit,
) {
    val radii = AppTheme.radii
    Box(
        modifier =
            Modifier
                .padding(horizontal = AppTheme.spacing.screenHorizontal)
                .background(
                    AppTheme.scheme.surfaceContainer,
                    RoundedCornerShape(topStart = radii.radius24, topEnd = radii.radius24),
                )
    ) {
        GlassDropdownPreference(
            options = AppTrafficSortMode.entries.map { GlassDropdownOption(it, it.label) },
            selected = appSortMode,
            title = presentation.appsSectionTitle,
            maxHeight = UiDp.dp200,
            onSelected = onSortModeChange,
        )
    }
}

/** Totals plus the chart card; every value it draws is already decided by the caller. */
@Composable
private fun TrafficSummaryCard(
    state: TrafficStatisticsUiState,
    presentation: TrafficRangePresentation,
    chartAverage: Long?,
) {
    val spacing = AppTheme.spacing
    AppCard(insideMargin = PaddingValues(spacing.space16)) {
        Column(verticalArrangement = Arrangement.spacedBy(spacing.space16)) {
            if (presentation.isToday) {
                TrafficTodaySummary(
                    caption = presentation.summaryCaption,
                    totals = state.summary,
                )
            }

            TrafficBarChart(
                items = state.chartBars,
                animationKey = state.selectedTimeRange,
                averageValue = chartAverage,
                averageLabel = YumeTxt.TrafficStatistics.Summary.Average.takeIf { chartAverage != null },
                showSelectionTip = !presentation.isToday,
                tipTitleFor = { bar -> YumeTxt.TrafficStatistics.Summary.DayTrafficTip.format(bar.label) },
                chartHeight = presentation.chartHeight,
                barWidth = presentation.barWidth,
            )
        }
    }
}

/**
 * The card's body when no app has traffic. The total still shows — an unnamed bucket that skipped recording would
 * otherwise leave a week of traffic looking like a week of nothing — and the card closes here as it would on a row.
 */
@Composable
private fun TrafficAppsEmpty(summary: TrafficTotals) {
    val spacing = AppTheme.spacing
    val radii = AppTheme.radii
    Box(
        modifier =
            Modifier.padding(horizontal = spacing.screenHorizontal)
                .background(
                    AppTheme.scheme.surfaceContainer,
                    RoundedCornerShape(bottomStart = radii.radius24, bottomEnd = radii.radius24),
                )
    ) {
        Column(
            modifier = Modifier.fillMaxWidth().padding(horizontal = spacing.space16, vertical = spacing.space16),
            verticalArrangement = Arrangement.spacedBy(spacing.space6),
        ) {
            AppText(
                text = ByteFormatter.format(summary.total),
                style = AppTheme.type.title3,
                color = AppTheme.scheme.content,
                fontWeight = FontWeight.SemiBold,
            )
            AppText(
                text = YumeTxt.TrafficStatistics.Section.EmptyApps,
                style = AppTheme.type.footnote1,
                color = AppTheme.scheme.secondaryContent,
            )
        }
    }
}

/**
 * The today-header above the chart: one big total plus a download/upload/delta caption.
 *
 * Kept separate from [TrafficStatisticsScreen] because it renders nothing the screen decides — it only formats [totals]
 * against [caption].
 */
@Composable
private fun TrafficTodaySummary(caption: String, totals: TrafficTotals) {
    val spacing = AppTheme.spacing
    val download = ByteFormatter.format(totals.totalDownload)
    val upload = ByteFormatter.format(totals.totalUpload)
    Column(
        modifier = Modifier.height(UiDp.dp56),
        verticalArrangement = Arrangement.spacedBy(spacing.space6),
    ) {
        AppText(
            text = ByteFormatter.format(totals.total),
            style = AppTheme.type.title3,
            color = AppTheme.scheme.content,
            fontWeight = FontWeight.SemiBold,
        )
        AppText(
            text =
                "$caption · ${YumeTxt.TrafficStatistics.Metric.Download} $download · ${YumeTxt.TrafficStatistics.Metric.Upload} $upload",
            style = AppTheme.type.footnote1,
            color = AppTheme.scheme.secondaryContent,
        )
    }
}

private const val TrafficAppsEmptyKey = "__traffic_apps_empty__"

/** What one app row needs besides its own usage: its bar scale and whether it closes the card. */
private data class TrafficAppRow(
    val usage: AppTrafficUsage,
    val progress: Float,
    val isLast: Boolean,
)

/**
 * The per-app usage rows below the sort header, one list item each so a range switch swaps rows by key instead of
 * recomposing one long block.
 *
 * The bar length is relative to the busiest *attributed* app: unattributed and unknown buckets carry the aggregate of
 * everything the resolver could not name, which would otherwise pin every real app to a sliver of the track.
 */
private fun LazyListScope.trafficAppItems(
    apps: List<AppTrafficUsage>,
    summary: TrafficTotals,
) {
    if (apps.isEmpty()) {
        item(key = TrafficAppsEmptyKey) { TrafficAppsEmpty(summary) }
        return
    }
    val maxBytes = apps.maxAttributedBytes().coerceAtLeast(1L)
    items(
        items = apps.mapIndexed { index, usage ->
            TrafficAppRow(
                usage = usage,
                progress = (usage.totalBytes.toFloat() / maxBytes.toFloat()).coerceIn(0f, 1f),
                isLast = index == apps.lastIndex,
            )
        },
        key = { row -> row.usage.appKey },
        contentType = { "traffic_app" },
    ) { row ->
        TrafficAppRowCard(row)
    }
}

/** One app row on the card surface, rounded only when it closes the card. */
@Composable
private fun TrafficAppRowCard(row: TrafficAppRow) {
    val spacing = AppTheme.spacing
    val componentSizes = AppTheme.sizes
    val radii = AppTheme.radii
    Box(
        modifier =
            Modifier.padding(horizontal = spacing.screenHorizontal)
                .background(
                    AppTheme.scheme.surfaceContainer,
                    RoundedCornerShape(
                        topStart = UiDp.dp0,
                        topEnd = UiDp.dp0,
                        bottomEnd = if (row.isLast) radii.radius24 else UiDp.dp0,
                        bottomStart = if (row.isLast) radii.radius24 else UiDp.dp0,
                    ),
                )
    ) {
        Column {
            AppTrafficProgressRow(usage = row.usage, progress = row.progress)
            if (!row.isLast) {
                AppDivider(
                    modifier = Modifier.padding(start = UiDp.dp72, end = spacing.space16),
                    thickness = componentSizes.thinDividerThickness,
                    color = AppTheme.scheme.outline.copy(alpha = AppTheme.opacity.outline),
                )
            }
        }
    }
}

@Composable
private fun AppTrafficProgressRow(
    usage: AppTrafficUsage,
    progress: Float,
) {
    val spacing = AppTheme.spacing
    val componentSizes = AppTheme.sizes
    val radii = AppTheme.radii

    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = spacing.space16, vertical = spacing.space12),
        horizontalArrangement = Arrangement.spacedBy(spacing.space12),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        AppIconBadge(
            packageName = usage.packageName,
            appName = usage.appName,
        )
        Column(
            modifier = Modifier.weight(1f),
            verticalArrangement = Arrangement.spacedBy(spacing.space6),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                AppText(
                    text = usage.appName,
                    style = AppTheme.type.body1,
                    color = AppTheme.scheme.content,
                    fontWeight = FontWeight.Medium,
                    maxLines = 1,
                    modifier = Modifier.weight(1f, fill = false),
                )
                AppText(
                    text = ByteFormatter.format(usage.totalBytes),
                    style = AppTheme.type.footnote1,
                    color = AppTheme.scheme.secondaryContent,
                )
            }
            // Track + fill (screen-time progress bar)
            Box(
                modifier =
                    Modifier.fillMaxWidth()
                        .height(UiDp.dp6)
                        .clip(RoundedCornerShape(radii.full))
                        .background(AppTheme.scheme.surfaceVariant.copy(alpha = 0.9f))
            ) {
                Box(
                    modifier =
                        Modifier.fillMaxWidth(progress.coerceAtLeast(MinTrafficBarFraction))
                            .height(UiDp.dp6)
                            .clip(RoundedCornerShape(radii.full))
                            .background(AppTheme.scheme.accent)
                )
            }
        }
    }
}

@Composable
private fun AppIconBadge(packageName: String?, appName: String) {
    val componentSizes = AppTheme.sizes
    val opacity = AppTheme.opacity
    val radii = AppTheme.radii

    // Decode at the size the badge actually draws, so the icon is sharp at every density.
    val iconPx = with(LocalDensity.current) { componentSizes.iconBadgeMedium.roundToPx() }
    val bitmap = rememberAppIconBitmap(packageName, iconPx)
    if (bitmap != null) {
        Image(
            bitmap = bitmap,
            contentDescription = appName,
            modifier = Modifier.size(componentSizes.iconBadgeMedium).clip(RoundedCornerShape(radii.radius12)),
        )
        return
    }

    Box(
        modifier =
            Modifier.size(componentSizes.iconBadgeMedium)
                .clip(RoundedCornerShape(radii.radius12))
                .background(AppTheme.scheme.accent.copy(alpha = opacity.subtleStrong)),
        contentAlignment = Alignment.Center,
    ) {
        AppText(
            text = appName.take(1).ifBlank { "?" },
            style = AppTheme.type.body1,
            color = AppTheme.scheme.accent,
            fontWeight = FontWeight.Bold,
        )
    }
}
