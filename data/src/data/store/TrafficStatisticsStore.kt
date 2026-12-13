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

@file:Suppress("DuplicatedCode")

package com.github.yumeyucca.yumebox.data.store

import com.github.yumeyucca.yumebox.data.model.*
import com.github.yumeyucca.yumebox.data.store.room.AppTrafficDelta
import com.github.yumeyucca.yumebox.data.store.room.RouteTrafficDelta
import com.github.yumeyucca.yumebox.data.store.room.TrafficStatisticsDao
import com.tencent.mmkv.MMKV
import java.util.*
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow

/**
 * Facade over traffic statistics persistence.
 *
 * Daily per-app / per-route aggregation lives in Room (see [TrafficStatisticsDao]); each record is a row-level
 * accumulate rather than a whole-history JSON rewrite.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class TrafficStatisticsStore(
    private val mmkv: MMKV,
    private val dao: TrafficStatisticsDao,
    private val now: () -> Long = { System.currentTimeMillis() },
) {
    init {
        // One-time, idempotent cleanup: the daily-summary aggregation now lives in Room, so drop
        // the
        // legacy MMKV blobs (current v2/v3 keys + legacy v1 keys). Baseline scalars are
        // intentionally
        // left in MMKV.
        mmkv.removeValueForKey(KEY_DAILY_APP_SUMMARIES)
        mmkv.removeValueForKey(KEY_DAILY_ROUTE_SUMMARIES)
        mmkv.removeValueForKey(KEY_STATS_SCHEMA_VERSION)
        mmkv.removeValueForKey(LEGACY_KEY_DAILY_SUMMARIES)
        mmkv.removeValueForKey(LEGACY_KEY_PROFILE_USAGES)
    }

    // region writes (Room row-level accumulate)

    suspend fun recordAppTrafficBatch(timestamp: Long, records: List<AppTrafficDeltaRecord>) {
        if (records.isEmpty()) return

        val dayKey = startOfDay(timestamp)
        val appDeltas = ArrayList<AppTrafficDelta>(records.size)
        val routeDeltas = ArrayList<RouteTrafficDelta>(records.size)

        records.forEach { record ->
            if (record.uploadDelta <= 0L && record.downloadDelta <= 0L) return@forEach

            appDeltas +=
                AppTrafficDelta(
                    dateMillis = dayKey,
                    appKey = record.appKey,
                    packageName = record.packageName,
                    appName = record.appName,
                    uploadDelta = record.uploadDelta,
                    downloadDelta = record.downloadDelta,
                    lastActiveAt = timestamp,
                )
            routeDeltas +=
                RouteTrafficDelta(
                    dateMillis = dayKey,
                    appKey = record.appKey,
                    routeKey =
                        record.routeKey?.takeIf(String::isNotBlank) ?: TrafficStatisticsBuckets.UNATTRIBUTED_ROUTE_KEY,
                    routeLabel =
                        record.routeLabel?.takeIf(String::isNotBlank)
                            ?: TrafficStatisticsBuckets.UNATTRIBUTED_ROUTE_NAME,
                    uploadDelta = record.uploadDelta,
                    downloadDelta = record.downloadDelta,
                    lastActiveAt = timestamp,
                )
        }

        if (appDeltas.isEmpty()) return

        dao.recordBatch(
            hourStartMillis = startOfHour(timestamp),
            hourlyUploadDelta = appDeltas.sumOf(AppTrafficDelta::uploadDelta),
            hourlyDownloadDelta = appDeltas.sumOf(AppTrafficDelta::downloadDelta),
            appDeltas = appDeltas,
            routeDeltas = routeDeltas,
            retentionCutoffMillis = now() - (MAX_APP_DAYS_TO_KEEP * DAY_MS),
        )
    }

    // endregion

    // region reads (SQL aggregation)

    fun getDailyTotalsFlow(range: StatisticsTimeRange): Flow<List<DailyTrafficSummary>> =
        dayStartFlow().flatMapLatest { dayStart -> dao.getDailyTotalsFlow(rangeCutoff(dayStart, range)) }

    fun getTodayHourlyTotalsFlow(): Flow<List<HourlyTrafficSummary>> =
        dayStartFlow().flatMapLatest { dayStart -> dao.getHourlyTotalsFlow(dayStart) }

    // endregion

    // region clear

    suspend fun clearAll() {
        dao.clearAll()
    }

    // region helpers

    private fun startOfDay(timestamp: Long): Long {
        val calendar = Calendar.getInstance().apply { timeInMillis = timestamp }
        calendar.set(Calendar.HOUR_OF_DAY, 0)
        calendar.set(Calendar.MINUTE, 0)
        calendar.set(Calendar.SECOND, 0)
        calendar.set(Calendar.MILLISECOND, 0)
        return calendar.timeInMillis
    }

    private fun startOfHour(timestamp: Long): Long {
        val calendar = Calendar.getInstance().apply { timeInMillis = timestamp }
        calendar.set(Calendar.MINUTE, 0)
        calendar.set(Calendar.SECOND, 0)
        calendar.set(Calendar.MILLISECOND, 0)
        return calendar.timeInMillis
    }

    /**
     * Today is the one-day range, so today's rows already are the day slice and the caller can derive every week value
     * from them instead of querying the seven-day aggregate on each range switch.
     */
    fun getTodayAppUsagesFlow(): Flow<List<AppTrafficUsage>> =
        dayStartFlow().flatMapLatest { dayStart -> dao.getTodayAppUsagesFlow(dayStart) }

    /**
     * Local midnights as they happen. The screen keeps its subscriptions alive across a range switch, so a cutoff
     * evaluated once when the Flow object was built would still be yesterday's after midnight, or after a timezone
     * change. Repeated day starts are dropped so an unchanged window never re-queries.
     */
    private fun dayStartFlow(): Flow<Long> = flow {
        while (true) {
            val current = now()
            emit(startOfDay(current))
            delay(minOf(millisUntilNextDayStart(current), DAY_RECHECK_MS).coerceAtLeast(MIN_DAY_TICK_MS))
        }
    }
        .distinctUntilChanged()

    /** Day arithmetic goes through [Calendar]; a fixed 24 h step is off by the DST shift and drops the last day. */
    private fun rangeCutoff(
        dayStart: Long,
        range: StatisticsTimeRange,
    ): Long =
        Calendar.getInstance()
            .apply {
                timeInMillis = dayStart
                add(Calendar.DAY_OF_YEAR, -(range.days - 1))
            }
            .timeInMillis

    private fun millisUntilNextDayStart(timestamp: Long): Long =
        Calendar.getInstance()
            .apply {
                timeInMillis = startOfDay(timestamp)
                add(Calendar.DAY_OF_YEAR, 1)
            }
            .timeInMillis - timestamp

    // endregion

    companion object {
        private const val KEY_DAILY_APP_SUMMARIES = "daily_app_summaries_v2"
        private const val KEY_DAILY_ROUTE_SUMMARIES = "daily_route_summaries_v2"
        private const val KEY_STATS_SCHEMA_VERSION = "traffic_stats_schema_version"
        private const val LEGACY_KEY_DAILY_SUMMARIES = "daily_summaries"
        private const val LEGACY_KEY_PROFILE_USAGES = "profile_usages"
        private const val DAY_MS = 24 * 60 * 60 * 1000L
        private const val MAX_APP_DAYS_TO_KEEP = 90

        /** How often the day window is re-checked while subscribed, so clock and timezone changes are picked up. */
        private const val DAY_RECHECK_MS = 60_000L
        private const val MIN_DAY_TICK_MS = 1_000L
    }
}
