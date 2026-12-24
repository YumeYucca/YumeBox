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

package com.github.yumeyucca.yumebox.runtime.service.util

import android.content.Context
import android.net.ConnectivityManager
import android.os.Process
import java.net.InetSocketAddress
import java.util.concurrent.ConcurrentHashMap

class SocketOwnerResolver(context: Context) {
    data class OwnerResult(val uid: Int, val packageName: String) {
        val isFound: Boolean
            get() = uid >= 0
    }

    private val connectivity = context.getSystemService(ConnectivityManager::class.java)
    private val packageManager = context.packageManager
    private val packageCache = ConcurrentHashMap<Int, String>()

    fun resolveOwner(protocol: Int, source: InetSocketAddress, target: InetSocketAddress): OwnerResult {
        val uid = resolveUid(protocol, source, target)
        if (uid < 0) {
            return UNKNOWN
        }
        return OwnerResult(uid, resolvePackageName(uid))
    }

    private fun resolveUid(
        protocol: Int,
        source: InetSocketAddress,
        target: InetSocketAddress,
    ): Int =
        try {
            connectivity?.getConnectionOwnerUid(protocol, source, target) ?: Process.INVALID_UID
        } catch (_: Throwable) {
            Process.INVALID_UID
        }

    private fun resolvePackageName(uid: Int): String {
        packageCache[uid]?.let {
            return it
        }

        val packageName =
            try {
                packageManager.getPackagesForUid(uid)?.firstOrNull().orEmpty()
            } catch (_: Throwable) {
                ""
            }

        if (packageName.isNotEmpty()) {
            packageCache[uid] = packageName
        }

        return packageName
    }

    companion object {
        val UNKNOWN = OwnerResult(uid = Process.INVALID_UID, packageName = "")
    }
}
