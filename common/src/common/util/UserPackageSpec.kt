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

package com.github.yumeyucca.yumebox.common.util

import android.os.Process
import android.os.UserHandle

/** Android's per-user UID multiplier (`UserHandle.PER_USER_RANGE`). */
const val ANDROID_PER_USER_UID_RANGE = 100_000

private const val MAX_ANDROID_USER_ID = Int.MAX_VALUE / ANDROID_PER_USER_UID_RANGE

fun uidToAndroidUserId(uid: Int): Int = if (uid >= 0) uid / ANDROID_PER_USER_UID_RANGE else 0

fun currentAndroidUserId(): Int = uidToAndroidUserId(Process.myUid())

fun userHandleForUserId(userId: Int): UserHandle {
    val clamped = userId.coerceIn(0, MAX_ANDROID_USER_ID)
    return UserHandle.getUserHandleForUid(clamped * ANDROID_PER_USER_UID_RANGE)
}

/**
 * Identifies one installed package instance inside a specific Android user/profile.
 *
 * Primary user (`userId == 0`) serializes as bare [packageName] (`com.tencent.mm`); secondary users and cloned/work
 * profiles serialize as `packageName#userId` (`com.tencent.mm#999`).
 */
data class UserPackageSpec(
    val packageName: String,
    val userId: Int = 0,
) {
    val key: String
        get() = formatUserPackageKey(packageName, userId)
}

fun formatUserPackageKey(packageName: String, userId: Int): String =
    if (userId <= 0) packageName else "$packageName#$userId"

/** Bare legacy names resolve to [legacyUserId]; use the calling Android user for persisted selections. */
fun parseUserPackageSpec(raw: String, legacyUserId: Int = 0): UserPackageSpec? {
    val trimmed = raw.trim()
    if (trimmed.isEmpty()) return null
    val separatorIndex = trimmed.indexOf('#')
    if (separatorIndex < 0) {
        return UserPackageSpec(packageName = trimmed, userId = legacyUserId.coerceIn(0, MAX_ANDROID_USER_ID))
    }
    val packageName = trimmed.substring(0, separatorIndex).trim()
    val userPart = trimmed.substring(separatorIndex + 1).trim()
    val userId = userPart.toIntOrNull()
    if (packageName.isEmpty() || packageName.contains('#') || userId == null || userId !in 0..MAX_ANDROID_USER_ID) {
        return null
    }
    return UserPackageSpec(packageName = packageName, userId = userId)
}
