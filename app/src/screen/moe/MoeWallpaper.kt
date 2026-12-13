/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * Copyright (c) YumeYucca 2025 - Present
 */

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.screen.moe

import android.annotation.SuppressLint
import android.app.WallpaperManager
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Color as AndroidColor
import android.os.ParcelFileDescriptor
import android.util.LruCache
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.BiasAlignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.core.net.toUri
import com.github.panpf.sketch.cache.CachePolicy
import com.github.panpf.sketch.fetch.newResourceUri
import com.github.panpf.sketch.rememberAsyncImagePainter
import com.github.panpf.sketch.request.ImageRequest
import com.github.panpf.sketch.resize.Precision
import com.github.panpf.sketch.resize.Scale
import com.github.yumeyucca.yumebox.R
import com.github.yumeyucca.yumebox.presentation.component.calculateWallpaperViewportLayout
import com.github.yumeyucca.yumebox.presentation.theme.isDarkSurface
import java.io.File
import java.io.InputStream
import kotlin.math.roundToInt
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal val LocalUseSystemWallpaper = compositionLocalOf { false }
internal val LocalWallpaperRefreshKey = compositionLocalOf { 0 }

@Immutable
private data class ResolvedWallpaperSource(
    val model: String,
    val signature: String,
    val bounds: Pair<Int, Int>?,
)

private val wallpaperAccentCache = LruCache<String, Color>(16)

@Composable
internal fun MoeWallpaperBackground(
    wallpaperUri: String,
    modifier: Modifier = Modifier,
    wallpaperZoom: Float = 1f,
    wallpaperBiasX: Float = 0f,
    wallpaperBiasY: Float = 0f,
    qualityMode: MoeWallpaperQualityMode = MoeWallpaperQualityMode.Foreground,
) {
    val context = LocalContext.current
    val density = LocalDensity.current
    val bundledWallpaper = newResourceUri(R.raw.wallpaper)
    val useSystemWallpaper = LocalUseSystemWallpaper.current
    val wallpaperRefreshKey = LocalWallpaperRefreshKey.current
    val resolved by
        produceState(
            initialValue = ResolvedWallpaperSource(bundledWallpaper, "bundled", null),
            wallpaperUri,
            useSystemWallpaper,
            wallpaperRefreshKey,
        ) {
            value =
                withContext(Dispatchers.IO) {
                    val sourceUri =
                        if (useSystemWallpaper) {
                            copySystemWallpaper(context)
                        } else {
                            wallpaperUri
                        }
                    resolveWallpaperWithBounds(context, sourceUri, bundledWallpaper, wallpaperRefreshKey)
                }
        }

    BoxWithConstraints(modifier = modifier) {
        val width = with(density) { maxWidth.toPx() }.coerceAtLeast(1f)
        val height = with(density) { maxHeight.toPx() }.coerceAtLeast(1f)
        val painter =
            rememberWallpaperPainter(
                context = context,
                resolved = resolved,
                width = width,
                height = height,
                zoom = wallpaperZoom,
                quality = qualityMode,
            )
        val intrinsic = painter.intrinsicSize
        val layout =
            calculateWallpaperViewportLayout(
                containerWidthPx = width,
                containerHeightPx = height,
                imageWidthPx =
                    intrinsic.width.takeIf { it > 0f && it.isFinite() }
                        ?: resolved.bounds?.first?.toFloat(),
                imageHeightPx =
                    intrinsic.height.takeIf { it > 0f && it.isFinite() }
                        ?: resolved.bounds?.second?.toFloat(),
                zoom = wallpaperZoom.coerceIn(1f, 5f),
                biasX = wallpaperBiasX,
                biasY = wallpaperBiasY,
            )
        Image(
            painter = painter,
            contentDescription = null,
            contentScale = ContentScale.Crop,
            alignment = BiasAlignment(layout.biasX, layout.biasY),
            modifier = Modifier.align(Alignment.Center).fillMaxSize(),
        )
    }
}

@Composable
private fun rememberWallpaperPainter(
    context: Context,
    resolved: ResolvedWallpaperSource,
    width: Float,
    height: Float,
    zoom: Float,
    quality: MoeWallpaperQualityMode,
) =
    run {
        val targetW: Int
        val targetH: Int
        if (quality == MoeWallpaperQualityMode.BackgroundBlur) {
            targetW = kotlin.math.ceil(width * 1.2f).toInt().coerceIn(256, 1600)
            targetH = kotlin.math.ceil(height * 1.2f).toInt().coerceIn(256, 1600)
        } else {
            val safeZoom = zoom.coerceIn(1f, 3f)
            targetW = kotlin.math.ceil(width * safeZoom).toInt().coerceIn(512, 2560)
            targetH = kotlin.math.ceil(height * safeZoom).toInt().coerceIn(512, 2560)
        }
        val request =
            remember(context, resolved.model, resolved.signature, targetW, targetH) {
                ImageRequest(context, resolved.model) {
                    scale(Scale.CENTER_CROP)
                    memoryCachePolicy(CachePolicy.ENABLED)
                    downloadCachePolicy(CachePolicy.ENABLED)
                    resultCachePolicy(CachePolicy.ENABLED)
                    size(targetW, targetH)
                    precision(Precision.LESS_PIXELS)
                    setExtra(
                        key = "wallpaper_sig",
                        value = resolved.signature,
                        cacheKey = resolved.signature,
                        requestKey = resolved.signature,
                    )
                }
            }
        rememberAsyncImagePainter(request = request)
    }

private fun wallpaperSignature(model: String, refreshKey: Int): String =
    if (model.startsWith("file://")) {
        val file = File(model.removePrefix("file://"))
        "${file.lastModified()}:${file.length()}"
    } else {
        "$model:$refreshKey"
    }

private suspend fun resolveWallpaperWithBounds(
    context: Context,
    uri: String,
    bundledWallpaper: String,
    refreshKey: Int,
): ResolvedWallpaperSource {
    if (uri.isBlank()) {
        return ResolvedWallpaperSource(bundledWallpaper, "bundled", null)
    }
    val bounds = readImageBounds(context, uri)
    return if (bounds != null) {
        ResolvedWallpaperSource(uri, wallpaperSignature(uri, refreshKey), bounds)
    } else {
        ResolvedWallpaperSource(bundledWallpaper, "bundled", null)
    }
}

private suspend fun readImageBounds(context: Context, model: String): Pair<Int, Int>? =
    withContext(Dispatchers.IO) {
        runCatching {
            val input =
                if (model.startsWith("file://")) {
                    File(model.removePrefix("file://")).inputStream()
                } else {
                    context.contentResolver.openInputStream(model.toUri())
                }
            input?.use {
                BitmapFactory.Options()
                    .apply { inJustDecodeBounds = true }
                    .also { options -> BitmapFactory.decodeStream(it, null, options) }
                    .takeIf { it.outWidth > 0 && it.outHeight > 0 }
                    ?.let { it.outWidth to it.outHeight }
            }
        }
            .onFailure { error ->
                // A cancelled draw is not an unreadable image: propagating keeps the caller's
                // coroutine cancelled instead of handing it a "no intrinsic size" fallback.
                if (error is CancellationException) throw error
            }
            .getOrNull()
    }

private suspend fun resolveWallpaperModel(context: Context, uri: String): String {
    val bundledWallpaper = newResourceUri(R.raw.wallpaper)
    if (uri.isBlank()) return bundledWallpaper
    return if (readImageBounds(context, uri) != null) uri else bundledWallpaper
}

private val systemWallpaperCopyLock = Any()

@SuppressLint("NewApi")
private fun copySystemWallpaper(context: Context): String {
    if (!SystemWallpaperAccess.isGranted()) return ""
    val wallpaperManager = WallpaperManager.getInstance(context)
    val wallpaperId = wallpaperManager.getWallpaperId(WallpaperManager.FLAG_SYSTEM)
    val target = File(context.cacheDir, "system-wallpaper-$wallpaperId.jpg")
    return synchronized(systemWallpaperCopyLock) {
        runCatching {
                if (!target.isFile || target.length() == 0L) {
                    val temporary = File(context.cacheDir, "system-wallpaper-$wallpaperId.tmp")
                    wallpaperManager.getWallpaperFile(WallpaperManager.FLAG_SYSTEM)?.let { file ->
                        file.use {
                            ParcelFileDescriptor.AutoCloseInputStream(it).use { input ->
                                temporary.outputStream().use { output -> input.copyTo(output) }
                            }
                        }
                        check(temporary.renameTo(target)) {
                            "Failed to publish system wallpaper snapshot"
                        }
                    } ?: return@runCatching ""
                }
                "file://${target.absolutePath}"
            }
            .onFailure { File(context.cacheDir, "system-wallpaper-$wallpaperId.tmp").delete() }
            .getOrDefault("")
    }
}

/** Wallpaper colour belongs to the greeting, not the application palette. */
@Composable
internal fun rememberMoeWallpaperAccentColor(
    wallpaperUri: String,
    surface: Color,
    fallback: Color,
): Color {
    val context = LocalContext.current
    val useSystemWallpaper = LocalUseSystemWallpaper.current
    val refresh = LocalWallpaperRefreshKey.current
    val accent by
        produceState(fallback, wallpaperUri, useSystemWallpaper, refresh, surface, fallback) {
            value =
                withContext(Dispatchers.IO) {
                    readWallpaperAccent(
                        context,
                        wallpaperUri,
                        useSystemWallpaper,
                        refresh,
                        isDarkSurface(surface),
                        fallback,
                    )
                }
        }
    return accent
}

private suspend fun readWallpaperAccent(
    context: Context,
    wallpaperUri: String,
    useSystemWallpaper: Boolean,
    refreshKey: Int,
    surfaceIsDark: Boolean,
    fallback: Color,
): Color =
    withContext(Dispatchers.IO) {
        runCatching {
                val sourceUri =
                    if (useSystemWallpaper) copySystemWallpaper(context) else wallpaperUri
                val model = resolveWallpaperModel(context, sourceUri)
                val cacheKey = "$model|${wallpaperSignature(model, refreshKey)}|$surfaceIsDark"
                wallpaperAccentCache.get(cacheKey)?.let { return@runCatching it }
                val computed =
                    decodeWallpaperAccentSample(context, model)?.let { bitmap ->
                        try {
                            vibrantWallpaperAccent(bitmap, surfaceIsDark)
                        } finally {
                            bitmap.recycle()
                        }
                    } ?: fallback
                wallpaperAccentCache.put(cacheKey, computed)
                computed
            }
            .getOrDefault(fallback)
    }

private fun decodeWallpaperAccentSample(context: Context, model: String): Bitmap? = runCatching {
    openWallpaperStream(context, model)?.use { input ->
        BitmapFactory.decodeStream(
            input,
            null,
            BitmapFactory.Options().apply {
                inSampleSize = 8
                inPreferredConfig = Bitmap.Config.RGB_565
            },
        )
    }
}
    .getOrNull()

private fun openWallpaperStream(context: Context, model: String): InputStream? {
    fun bundled(): InputStream? = runCatching {
        context.resources.openRawResource(R.raw.wallpaper)
    }
        .getOrNull()

    if (model.isBlank()) return bundled()
    val direct =
        if (model.startsWith("file://")) {
            runCatching { File(model.removePrefix("file://")).inputStream() }.getOrNull()
        } else {
            runCatching { context.contentResolver.openInputStream(model.toUri()) }.getOrNull()
        }
    return direct ?: bundled()
}

/**
 * Picks a vibrant seed the way a palette extractor would: hue buckets that cover many saturated
 * pixels outrank a single neon speck. Clamp the winning colour for the greeting's actual surface.
 */
private fun vibrantWallpaperAccent(bitmap: Bitmap, surfaceIsDark: Boolean): Color? {
    val pixels = IntArray(bitmap.width * bitmap.height)
    bitmap.getPixels(pixels, 0, bitmap.width, 0, 0, bitmap.width, bitmap.height)
    val bucketCount = 24
    val counts = IntArray(bucketCount)
    val score = DoubleArray(bucketCount)
    val weightedR = DoubleArray(bucketCount)
    val weightedG = DoubleArray(bucketCount)
    val weightedB = DoubleArray(bucketCount)
    val hsv = FloatArray(3)
    for (argb in pixels) {
        if ((argb ushr 24) < 96) continue
        val red = (argb shr 16) and 0xFF
        val green = (argb shr 8) and 0xFF
        val blue = argb and 0xFF
        val max = maxOf(red, green, blue)
        val min = minOf(red, green, blue)
        val value = max / 255f
        if (value < 0.06f || value > 0.97f) continue
        val saturation = if (max == 0) 0f else (max - min).toFloat() / max
        if (saturation < 0.10f) continue
        AndroidColor.RGBToHSV(red, green, blue, hsv)
        val bucket = ((hsv[0] / 360f) * bucketCount).toInt().coerceIn(0, bucketCount - 1)
        val weight = saturation * saturation * (0.4f + 0.6f * value)
        counts[bucket]++
        score[bucket] += weight
        weightedR[bucket] += red * weight
        weightedG[bucket] += green * weight
        weightedB[bucket] += blue * weight
    }
    var best = -1
    for (index in counts.indices) {
        if (counts[index] == 0) continue
        if (best == -1 || score[index] > score[best]) best = index
    }
    if (best == -1) return null
    val total = score[best]
    if (total <= 0.0) return null
    AndroidColor.RGBToHSV(
        (weightedR[best] / total).roundToInt().coerceIn(0, 255),
        (weightedG[best] / total).roundToInt().coerceIn(0, 255),
        (weightedB[best] / total).roundToInt().coerceIn(0, 255),
        hsv,
    )
    if (hsv[1] < 0.10f) return null
    hsv[1] = hsv[1].coerceIn(0.42f, 0.88f)
    hsv[2] = if (surfaceIsDark) hsv[2].coerceIn(0.66f, 0.94f) else hsv[2].coerceIn(0.32f, 0.58f)
    return Color(AndroidColor.HSVToColor(hsv))
}
