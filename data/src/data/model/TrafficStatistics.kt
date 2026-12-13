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

@file:Suppress("UnusedSymbol")

package com.github.yumeyucca.yumebox.data.model

import kotlinx.serialization.Serializable

@Serializable
data class DailyTrafficSummary(
    val dateMillis: Long,
    val totalUpload: Long,
    val totalDownload: Long,
    /**
     * This day's share for [appKey] after [totalUpload]/[totalDownload] are summed: the day query groups by day and app
     * without grouping the app columns away, one row per app.
     */
    val appKey: String = "",
    val appName: String = "",
    val packageName: String? = null,
    val lastActiveAt: Long = 0L,
) {
    val total: Long
        get() = totalUpload + totalDownload

    companion object {
        val empty = DailyTrafficSummary(0L, 0L, 0L)
    }
}

@Serializable
data class HourlyTrafficSummary(
    val hourStartMillis: Long,
    val totalUpload: Long,
    val totalDownload: Long,
) {
    val total: Long
        get() = totalUpload + totalDownload
}

@Serializable
data class AppTrafficUsage(
    val appKey: String,
    val packageName: String? = null,
    val appName: String,
    val totalUpload: Long = 0L,
    val totalDownload: Long = 0L,
    val lastActiveAt: Long = 0L,
) {
    val totalBytes: Long
        get() = totalUpload + totalDownload

    /** Unattributed and unresolved traffic stand for everything the resolver could not name. */
    val isAggregateBucket: Boolean
        get() =
            appKey == TrafficStatisticsBuckets.UNATTRIBUTED_APP_KEY || appKey == TrafficStatisticsBuckets.UNKNOWN_APP_KEY
}

/** Largest total in the list, ignoring the aggregate buckets that would otherwise flatten every real app. */
fun List<AppTrafficUsage>.maxAttributedBytes(): Long =
    fold(0L) { max, usage -> if (usage.isAggregateBucket) max else maxOf(max, usage.totalBytes) }

data class AppTrafficDeltaRecord(
    val appKey: String,
    val packageName: String? = null,
    val appName: String,
    val uploadDelta: Long,
    val downloadDelta: Long,
    val routeKey: String? = null,
    val routeLabel: String? = null,
)

object TrafficStatisticsBuckets {
    const val UNATTRIBUTED_APP_KEY = "system:unattributed"
    // Written by AppIdentityResolver; it cannot name this file's type, so the key lives here.
    const val UNKNOWN_APP_KEY = "unknown"
    const val UNATTRIBUTED_APP_NAME = "未归属流量"
    const val UNATTRIBUTED_ROUTE_KEY = "route:unattributed"
    const val UNATTRIBUTED_ROUTE_NAME = "未归属线路"

    fun buildUnattributedRecord(uploadDelta: Long, downloadDelta: Long) =
        AppTrafficDeltaRecord(
            appKey = UNATTRIBUTED_APP_KEY,
            packageName = null,
            appName = UNATTRIBUTED_APP_NAME,
            uploadDelta = uploadDelta,
            downloadDelta = downloadDelta,
            routeKey = UNATTRIBUTED_ROUTE_KEY,
            routeLabel = UNATTRIBUTED_ROUTE_NAME,
        )
}

@Serializable
data class ConnectionTrafficBaseline(
    val upload: Long,
    val download: Long,
    val appKey: String,
    val packageName: String? = null,
    val appName: String,
)

enum class StatisticsTimeRange(val days: Int) {
    TODAY(1),
    WEEK(7);

    val label: String
        get() =
            when (this) {
                TODAY -> com.github.yumeyucca.yumebox.core.locale.YumeTxt.TrafficStatistics.TimeRange.Today
                WEEK -> com.github.yumeyucca.yumebox.core.locale.YumeTxt.TrafficStatistics.TimeRange.Week
            }
}
