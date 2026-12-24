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

package com.github.yumeyucca.yumebox.presentation.component

import android.content.Context
import android.content.pm.LauncherApps
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Typeface
import android.graphics.drawable.Drawable
import android.os.Process
import android.os.UserHandle
import android.os.UserManager
import android.util.LruCache
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.LocalContext
import androidx.core.graphics.drawable.toBitmap
import com.github.yumeyucca.yumebox.core.util.ANDROID_PER_USER_UID_RANGE
import com.github.yumeyucca.yumebox.core.util.parseUserPackageSpec
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

private fun currentAndroidUserId(): Int = Process.myUid().coerceAtLeast(0) / ANDROID_PER_USER_UID_RANGE

private fun userHandleForUserId(userId: Int): UserHandle {
    val clamped = userId.coerceIn(0, Int.MAX_VALUE / ANDROID_PER_USER_UID_RANGE)
    return UserHandle.getUserHandleForUid(clamped * ANDROID_PER_USER_UID_RANGE)
}

/**
 * Decodes the launcher icon of [packageName] (`pkg` or `pkg#userId`) at [sizePx] square pixels, applying the
 * bottom-right multi-user/clone badge whenever the entry targets a non-primary Android user.
 *
 * Blocking: callers must be off the main thread. Returns `null` for a blank or unknown package — a missing icon is a
 * cosmetic fallback, so callers draw their own placeholder instead of failing.
 */
fun resolveAppIconBitmap(context: Context, packageName: String?, sizePx: Int): ImageBitmap? {
    val currentUserId = currentAndroidUserId()
    val spec = packageName?.let { parseUserPackageSpec(it, currentUserId) } ?: return null
    if (sizePx <= 0) return null
    return runCatching {
        if (spec.userId == 0 && currentUserId == 0) {
            context.packageManager
                .getApplicationIcon(spec.packageName)
                .toBitmap(width = sizePx, height = sizePx)
                .asImageBitmap()
        } else {
            resolveOtherUserIconBitmap(context, spec.packageName, spec.userId, sizePx)?.asImageBitmap()
        }
    }
        .getOrNull()
}

private fun resolveOtherUserIconBitmap(
    context: Context,
    packageName: String,
    userId: Int,
    sizePx: Int,
): Bitmap? {
    val pm = context.packageManager
    val userHandle = userHandleForUserId(userId)
    val userManager = context.getSystemService(UserManager::class.java)
    val launcherApps = context.getSystemService(LauncherApps::class.java)
    val isAccessibleProfile = userManager?.userProfiles?.contains(userHandle) == true

    val baseDrawable =
        loadUnbadgedAppDrawable(pm, launcherApps, packageName, userHandle, isAccessibleProfile) ?: return null
    val baseBitmap = baseDrawable.toBitmap(width = sizePx, height = sizePx, config = Bitmap.Config.ARGB_8888)
    if (userId == 0) return baseBitmap

    if (isAccessibleProfile && launcherApps != null) {
        val launcherBadged =
            runCatching { launcherApps.getActivityList(packageName, userHandle).firstOrNull()?.getBadgedIcon(0) }
                .getOrNull()
                ?: runCatching { launcherApps.getApplicationInfo(packageName, 0, userHandle)?.loadIcon(pm) }.getOrNull()
        if (launcherBadged != null) {
            val candidate = launcherBadged.toBitmap(width = sizePx, height = sizePx, config = Bitmap.Config.ARGB_8888)
            if (!candidate.sameAs(baseBitmap)) return candidate
        }
    }

    val freshBase = loadUnbadgedAppDrawable(pm, launcherApps, packageName, userHandle, isAccessibleProfile)
    if (freshBase != null) {
        val pmBadged = runCatching { pm.getUserBadgedIcon(freshBase, userHandle) }.getOrNull()
        if (pmBadged != null && pmBadged !== freshBase) {
            val candidate = pmBadged.toBitmap(width = sizePx, height = sizePx, config = Bitmap.Config.ARGB_8888)
            if (!candidate.sameAs(baseBitmap)) return candidate
        }
    }

    return drawFallbackUserBadge(baseBitmap)
}

private fun loadUnbadgedAppDrawable(
    pm: PackageManager,
    launcherApps: LauncherApps?,
    packageName: String,
    userHandle: UserHandle,
    isAccessibleProfile: Boolean,
): Drawable? {
    runCatching { pm.getApplicationInfo(packageName, 0).loadUnbadgedIcon(pm) }
        .getOrNull()
        ?.let {
            return it
        }
    if (isAccessibleProfile && launcherApps != null) {
        runCatching { launcherApps.getApplicationInfo(packageName, 0, userHandle)?.loadUnbadgedIcon(pm) }
            .getOrNull()
            ?.let {
                return it
            }
    }
    return runCatching {
        pm.getApplicationInfo(
                packageName,
                PackageManager.ApplicationInfoFlags.of(PackageManager.MATCH_UNINSTALLED_PACKAGES.toLong()),
            )
            .loadUnbadgedIcon(pm)
    }
        .getOrNull()
}

/**
 * Fallback bottom-right clone/multi-user badge for users whose `UserHandle` is outside the caller's profile group (or
 * on ROMs where `getUserBadgedIcon` returns the base icon untouched).
 */
private fun drawFallbackUserBadge(baseBitmap: Bitmap): Bitmap {
    val sizePx = baseBitmap.width
    val out = baseBitmap.copy(Bitmap.Config.ARGB_8888, true)
    val canvas = Canvas(out)
    val paint = Paint(Paint.ANTI_ALIAS_FLAG)

    val badgeSize = sizePx * 0.38f
    val inset = sizePx * 0.02f
    val right = sizePx - inset
    val bottom = sizePx - inset
    val left = right - badgeSize
    val top = bottom - badgeSize
    val outerCorner = badgeSize * 0.28f

    val shadowOffset = sizePx * 0.01f
    paint.color = 0x33000000
    canvas.drawRoundRect(
        RectF(left, top + shadowOffset, right, bottom + shadowOffset),
        outerCorner,
        outerCorner,
        paint,
    )

    paint.color = 0xFFFFFFFF.toInt()
    canvas.drawRoundRect(RectF(left, top, right, bottom), outerCorner, outerCorner, paint)

    val innerPad = badgeSize * 0.14f
    val contentSize = badgeSize - innerPad * 2f
    val squareSize = contentSize * 0.68f
    val squareCorner = squareSize * 0.24f

    val backRect =
        RectF(right - innerPad - squareSize, bottom - innerPad - squareSize, right - innerPad, bottom - innerPad)
    paint.color = 0xFF2979FF.toInt()
    canvas.drawRoundRect(backRect, squareCorner, squareCorner, paint)

    val frontRect = RectF(left + innerPad, top + innerPad, left + innerPad + squareSize, top + innerPad + squareSize)
    val gap = badgeSize * 0.05f
    paint.color = 0xFFFFFFFF.toInt()
    canvas.drawRoundRect(
        RectF(frontRect.left - gap, frontRect.top - gap, frontRect.right + gap, frontRect.bottom + gap),
        squareCorner + gap * 0.5f,
        squareCorner + gap * 0.5f,
        paint,
    )

    paint.color = 0xFF00C853.toInt()
    canvas.drawRoundRect(frontRect, squareCorner, squareCorner, paint)

    paint.color = 0xFFFFFFFF.toInt()
    paint.textAlign = Paint.Align.CENTER
    paint.typeface = Typeface.DEFAULT_BOLD
    paint.textSize = squareSize * 0.68f
    val metrics = paint.fontMetrics
    val centerX = (frontRect.left + frontRect.right) * 0.5f
    val baselineY = (frontRect.top + frontRect.bottom - metrics.ascent - metrics.descent) * 0.5f
    canvas.drawText("1", centerX, baselineY, paint)

    return out
}

private const val APP_ICON_CACHE_MAX_BYTES = 16 * 1024 * 1024

private val appIconCache =
    object : LruCache<String, ImageBitmap>(APP_ICON_CACHE_MAX_BYTES) {
        override fun sizeOf(key: String, value: ImageBitmap): Int = (value.width * value.height * 4).coerceAtLeast(1)
    }

/**
 * [resolveAppIconBitmap] as remembered state: decodes once per ([packageName], [sizePx]) pair off the main thread, so a
 * list row never re-reads the package manager while scrolling.
 */
@Composable
fun rememberAppIconBitmap(packageName: String?, sizePx: Int): ImageBitmap? {
    val context = LocalContext.current
    val cacheKey =
        remember(packageName, sizePx) {
            if (packageName.isNullOrBlank() || sizePx <= 0) null else "$packageName|$sizePx"
        }
    val initial = remember(cacheKey) { cacheKey?.let { appIconCache.get(it) } }
    val icon by
        produceState<ImageBitmap?>(initialValue = initial, key1 = cacheKey) {
            if (cacheKey == null) {
                value = null
                return@produceState
            }
            appIconCache.get(cacheKey)?.let { cached ->
                value = cached
                return@produceState
            }
            val decoded = withContext(Dispatchers.IO) { resolveAppIconBitmap(context, packageName, sizePx) }
            if (decoded != null) {
                appIconCache.put(cacheKey, decoded)
            }
            value = decoded
        }
    return icon
}
