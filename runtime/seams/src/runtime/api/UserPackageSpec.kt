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

package com.github.yumeyucca.yumebox.runtime.api

import android.os.Process
import android.os.UserHandle
import com.github.yumeyucca.yumebox.core.util.ANDROID_PER_USER_UID_RANGE
import com.github.yumeyucca.yumebox.core.util.uidToAndroidUserId

fun currentAndroidUserId(): Int = uidToAndroidUserId(Process.myUid())

fun userHandleForUserId(userId: Int): UserHandle {
    val clamped = userId.coerceIn(0, Int.MAX_VALUE / ANDROID_PER_USER_UID_RANGE)
    return UserHandle.getUserHandleForUid(clamped * ANDROID_PER_USER_UID_RANGE)
}
