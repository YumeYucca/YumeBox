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

package com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel

import androidx.lifecycle.viewModelScope
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.base.ContractStateViewModel
import com.github.yumeyucca.yumebox.presentation.base.LoadableState
import com.github.yumeyucca.yumebox.data.model.*
import com.github.yumeyucca.yumebox.data.store.TrafficStatisticsStore
import java.util.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.*

class TrafficStatisticsViewModel(private val trafficStatisticsStore: TrafficStatisticsStore) :
    ContractStateViewModel<TrafficStatisticsUiState, Unit>(TrafficStatisticsUiState()) {
    private val _selectedTimeRange = MutableStateFlow(StatisticsTimeRange.TODAY)

    /** The picked tab, published before the derived data: the segmented row must move on the tap, not on the query. */
    val selectedTimeRange: StateFlow<StatisticsTimeRange> = _selectedTimeRange.asStateFlow()

    // Every range and chart source stays subscribed across switches, so a switch re-derives from cached rows and
    // never waits on a query that has to be restarted. Derivation runs off the main thread: a live write can arrive
    // while the list is in composition, and summing the week's rows there would drop frames.
    override val uiState: StateFlow<TrafficStatisticsUiState> =
        combine(
            trafficStatisticsStore.getTodayAppUsagesFlow(),
            trafficStatisticsStore.getDailyTotalsFlow(StatisticsTimeRange.WEEK),
            trafficStatisticsStore.getTodayHourlyTotalsFlow(),
            _selectedTimeRange,
        ) { todayApps, weekAppTotals, hourlyTotals, range ->
            buildUiState(range, todayApps, weekAppTotals, hourlyTotals)
        }
            .distinctUntilChanged()
            .flowOn(Dispatchers.Default)
            .stateIn(
                viewModelScope,
                SharingStarted.WhileSubscribed(5000),
                TrafficStatisticsUiState(),
            )

    fun setTimeRange(range: StatisticsTimeRange) {
        _selectedTimeRange.value = range
    }

    private fun buildUiState(
        range: StatisticsTimeRange,
        todayApps: List<AppTrafficUsage>,
        weekAppTotals: List<DailyTrafficSummary>,
        hourlyTotals: List<HourlyTrafficSummary>,
    ): TrafficStatisticsUiState {
        // The week view lists every app active in the last seven days with its totals over that window; today's list
        // is the same order narrowed to today's rows, so a range switch only swaps rows, never re-queries.
        val topApps =
            when (range) {
                StatisticsTimeRange.TODAY -> todayApps.byRenderingOrder()
                StatisticsTimeRange.WEEK ->
                    weekUsages(
                        weekAppTotals,
                        todayApps.associateByTo(HashMap(), AppTrafficUsage::appKey),
                    )
                        .byRenderingOrder()
            }
        val totalUpload = topApps.sumOf(AppTrafficUsage::totalUpload)
        val totalDownload = topApps.sumOf(AppTrafficUsage::totalDownload)
        val summary = TrafficTotals(totalUpload = totalUpload, totalDownload = totalDownload)
        val bars =
            if (range == StatisticsTimeRange.WEEK) {
                buildWeekBars(weekAppTotals)
            } else {
                buildTodayBars(hourlyTotals)
            }
        val average =
            if (range == StatisticsTimeRange.WEEK) {
                bars.sumOf(BarChartItem::value) / bars.size
            } else {
                0L
            }

        return TrafficStatisticsUiState(
            selectedTimeRange = range,
            summary = summary,
            topApps = mergeSystemTraffic(topApps),
            chartBars = bars,
            chartAverage = average,
        )
    }

    /** Every app's totals over the given day rows, taking names from today's rows where the app is still active. */
    private fun weekUsages(
        weekDailyTotals: List<DailyTrafficSummary>,
        todayUsageByKey: Map<String, AppTrafficUsage>,
    ): List<AppTrafficUsage> {
        // Insertion-ordered so equal last-active times keep a stable row order between recomputes.
        val byApp = LinkedHashMap<String, TrafficAccumulator>(weekDailyTotals.size)
        weekDailyTotals.forEach { day -> byApp.getOrPut(day.appKey) { TrafficAccumulator(day) }.add(day) }
        return byApp.map { (appKey, usage) -> usage.toUsage(todayUsageByKey[appKey]) }
    }

    /**
     * Last activation and the aggregate bucket decide the order, not the range: an app keeps its place when the range
     * changes, and unspecified aggregates trail every named app even when they outweigh the rest.
     */
    private fun List<AppTrafficUsage>.byRenderingOrder(): List<AppTrafficUsage> =
        sortedWith(
            compareBy<AppTrafficUsage> { it.isAggregateBucket }.thenByDescending { it.lastActiveAt }
        )

    private fun mergeSystemTraffic(apps: List<AppTrafficUsage>): List<AppTrafficUsage> {
        val systemApps = apps.filter(AppTrafficUsage::isAggregateBucket)
        if (systemApps.isEmpty()) return apps

        val systemTraffic =
            AppTrafficUsage(
                appKey = TrafficStatisticsBuckets.UNATTRIBUTED_APP_KEY,
                packageName = ANDROID_SYSTEM_PACKAGE,
                appName = YumeTxt.TrafficStatistics.Section.SystemTraffic,
                totalUpload = systemApps.sumOf(AppTrafficUsage::totalUpload),
                totalDownload = systemApps.sumOf(AppTrafficUsage::totalDownload),
                lastActiveAt = systemApps.maxOfOrNull(AppTrafficUsage::lastActiveAt) ?: 0L,
            )
        // The rows split today first and name the aggregate later, so the merged bucket goes back where its inputs sat.
        return apps.filter { !it.isAggregateBucket } + systemTraffic
    }

    private fun buildTodayBars(hourlyTotals: List<HourlyTrafficSummary>): List<BarChartItem> {
        val totalsByHour = hourlyTotals.associateBy { it.hourStartMillis }
        val start = startOfDay(System.currentTimeMillis())
        val calendar = Calendar.getInstance().apply { timeInMillis = start }
        return (0 until HOURS_PER_DAY).map { hour ->
            calendar.set(Calendar.HOUR_OF_DAY, hour)
            BarChartItem(
                label = if (hour in LABELED_HOURS) "%02d:00".format(hour) else "",
                value = totalsByHour[calendar.timeInMillis]?.total ?: 0L,
            )
        }
    }

    /** Always emit 7 day slots ending today, filling missing days with 0. */
    private fun buildWeekBars(weekAppTotals: List<DailyTrafficSummary>): List<BarChartItem> {
        // The week query returns one row per day and app; folding those same rows keeps the chart and the app list on
        // one query instead of scanning the table twice per write.
        val totalByDay = HashMap<Long, Long>(WEEK_DAYS)
        weekAppTotals.forEach { row -> totalByDay.merge(row.dateMillis, row.total, Long::plus) }
        val today = Calendar.getInstance().apply { timeInMillis = startOfDay(System.currentTimeMillis()) }
        return ((WEEK_DAYS - 1) downTo 0).map { daysAgo ->
            val day = (today.clone() as Calendar).apply { add(Calendar.DAY_OF_YEAR, -daysAgo) }
            val dayStart = day.timeInMillis
            val total = totalByDay[dayStart] ?: 0L
            BarChartItem(
                label = weekdayLabel(dayStart, isToday = daysAgo == 0),
                value = total,
                isHighlighted = daysAgo == 0,
            )
        }
    }

    private fun weekdayLabel(dayStartMillis: Long, isToday: Boolean): String {
        if (isToday) return YumeTxt.TrafficStatistics.Weekday.Today
        val calendar = Calendar.getInstance().apply { timeInMillis = dayStartMillis }
        return when (calendar.get(Calendar.DAY_OF_WEEK)) {
            Calendar.MONDAY -> YumeTxt.TrafficStatistics.Weekday.Mon
            Calendar.TUESDAY -> YumeTxt.TrafficStatistics.Weekday.Tue
            Calendar.WEDNESDAY -> YumeTxt.TrafficStatistics.Weekday.Wed
            Calendar.THURSDAY -> YumeTxt.TrafficStatistics.Weekday.Thu
            Calendar.FRIDAY -> YumeTxt.TrafficStatistics.Weekday.Fri
            Calendar.SATURDAY -> YumeTxt.TrafficStatistics.Weekday.Sat
            else -> YumeTxt.TrafficStatistics.Weekday.Sun
        }
    }

    private fun startOfDay(timestamp: Long): Long {
        val calendar = Calendar.getInstance().apply { timeInMillis = timestamp }
        calendar.set(Calendar.HOUR_OF_DAY, 0)
        calendar.set(Calendar.MINUTE, 0)
        calendar.set(Calendar.SECOND, 0)
        calendar.set(Calendar.MILLISECOND, 0)
        return calendar.timeInMillis
    }

    /** One app's totals over several day rows. */
    private class TrafficAccumulator(private var lastRow: DailyTrafficSummary) {
        private var upload = 0L
        private var download = 0L
        private var lastActiveAt = 0L

        fun add(day: DailyTrafficSummary) {
            upload += day.totalUpload
            download += day.totalDownload
            lastActiveAt = maxOf(lastActiveAt, day.lastActiveAt)
            if (day.lastActiveAt >= lastRow.lastActiveAt) lastRow = day
        }

        /** [today] wins the name: it is the most recently written row, so a renamed app shows its current name. */
        fun toUsage(today: AppTrafficUsage?): AppTrafficUsage =
            AppTrafficUsage(
                appKey = lastRow.appKey,
                packageName = today?.packageName ?: lastRow.packageName,
                appName = today?.appName ?: lastRow.appName,
                totalUpload = upload,
                totalDownload = download,
                lastActiveAt = lastActiveAt,
            )
    }

    companion object {
        private const val ANDROID_SYSTEM_PACKAGE = "android"
        private const val HOURS_PER_DAY = 24
        private const val WEEK_DAYS = 7
        private val LABELED_HOURS = setOf(0, 6, 12, 18, 23)
    }
}

data class BarChartItem(
    val label: String,
    val value: Long,
    val isHighlighted: Boolean = false,
)

data class TrafficStatisticsUiState(
    val selectedTimeRange: StatisticsTimeRange = StatisticsTimeRange.TODAY,
    val summary: TrafficTotals = TrafficTotals.empty,
    val topApps: List<AppTrafficUsage> = emptyList(),
    val chartBars: List<BarChartItem> = emptyList(),
    val chartAverage: Long = 0L,
    override val isLoading: Boolean = false,
    override val error: String? = null,
    override val message: String? = null,
) : LoadableState<TrafficStatisticsUiState> {
    override fun withLoading(loading: Boolean): TrafficStatisticsUiState = copy(isLoading = loading)

    override fun withError(error: String?): TrafficStatisticsUiState = copy(error = error)

    override fun withMessage(message: String?): TrafficStatisticsUiState = copy(message = message)
}

/**
 * Transfer totals of the selected [StatisticsTimeRange]. The range is the period, so this type carries no timestamp at
 * all: a millis-named field must never hold a day count.
 */
data class TrafficTotals(
    val totalUpload: Long = 0L,
    val totalDownload: Long = 0L,
) {
    val total: Long
        get() = totalUpload + totalDownload

    companion object {
        val empty = TrafficTotals()
    }
}
