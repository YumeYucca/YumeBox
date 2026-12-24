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
import androidx.compose.ui.graphics.FilterQuality
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.core.net.toUri
import com.github.panpf.sketch.cache.CachePolicy
import com.github.panpf.sketch.fetch.newResourceUri
import com.github.panpf.sketch.rememberAsyncImagePainter
import com.github.panpf.sketch.request.ImageRequest
import com.github.panpf.sketch.resize.Precision
import com.github.panpf.sketch.util.Size as SketchSize
import com.github.yumeyucca.yumebox.R
import com.github.yumeyucca.yumebox.presentation.component.calculateWallpaperViewportLayout
import com.github.yumeyucca.yumebox.presentation.theme.isDarkSurface
import java.io.File
import kotlin.math.ceil
import kotlin.math.roundToInt
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal val LocalUseSystemWallpaper = compositionLocalOf { false }

@Immutable
internal data class ResolvedWallpaperSource(
    val model: String,
    val signature: String,
    val bounds: Pair<Int, Int>?,
)

private val bundledWallpaper = ResolvedWallpaperSource(newResourceUri(R.raw.wallpaper), "bundled-butterfly", null)
private val wallpaperAccentCache = LruCache<String, Color>(16)

@Composable
internal fun rememberMoeWallpaperSource(wallpaperUri: String, refreshKey: Int): ResolvedWallpaperSource? {
    val context = LocalContext.current
    val useSystemWallpaper = LocalUseSystemWallpaper.current
    if (!useSystemWallpaper && wallpaperUri.isBlank()) return bundledWallpaper

    // Resolve once for the hero, sidebar and greeting. Never show the bundled image while a custom one loads.
    val source by
        produceState<ResolvedWallpaperSource?>(null, wallpaperUri, useSystemWallpaper, refreshKey) {
            value =
                withContext(Dispatchers.IO) {
                    val uri = if (useSystemWallpaper) copySystemWallpaper(context) else wallpaperUri
                    val bounds = if (uri.isBlank()) null else readImageBounds(context, uri)
                    if (bounds == null) bundledWallpaper
                    else ResolvedWallpaperSource(uri, wallpaperSignature(uri, refreshKey), bounds)
                }
        }
    return source
}

@Composable
internal fun MoeWallpaperBackground(
    resolved: ResolvedWallpaperSource?,
    modifier: Modifier = Modifier,
    wallpaperZoom: Float = 1f,
    wallpaperBiasX: Float = 0f,
    wallpaperBiasY: Float = 0f,
    qualityMode: MoeWallpaperQualityMode = MoeWallpaperQualityMode.Foreground,
) {
    val context = LocalContext.current
    val density = LocalDensity.current
    BoxWithConstraints(modifier = modifier) {
        if (resolved == null) return@BoxWithConstraints
        val width = with(density) { maxWidth.toPx() }.coerceAtLeast(1f)
        val height = with(density) { maxHeight.toPx() }.coerceAtLeast(1f)
        val painter =
            rememberWallpaperPainter(
                context = context,
                resolved = resolved,
                width = width,
                height = height,
                quality = qualityMode,
            )
        val intrinsic = painter.intrinsicSize
        val layout =
            calculateWallpaperViewportLayout(
                containerWidthPx = width,
                containerHeightPx = height,
                imageWidthPx = intrinsic.width.takeIf { it > 0f && it.isFinite() } ?: resolved.bounds?.first?.toFloat(),
                imageHeightPx =
                    intrinsic.height.takeIf { it > 0f && it.isFinite() } ?: resolved.bounds?.second?.toFloat(),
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

// LESS_PIXELS compares total area. Allow up to 64 MiB of ARGB_8888 pixels regardless of aspect ratio.
private val wallpaperPixelBudget = SketchSize(4096, 4096)

@Composable
private fun rememberWallpaperPainter(
    context: Context,
    resolved: ResolvedWallpaperSource,
    width: Float,
    height: Float,
    quality: MoeWallpaperQualityMode,
) = run {
    val blurred = quality == MoeWallpaperQualityMode.BackgroundBlur
    val pixels = resolved.bounds?.let { (w, h) -> w.toLong() * h }
    val target =
        when {
            blurred ->
                SketchSize(
                    ceil(width * 1.2f).toInt().coerceIn(256, 1600),
                    ceil(height * 1.2f).toInt().coerceIn(256, 1600),
                )
            pixels != null && pixels > wallpaperPixelBudget.width * wallpaperPixelBudget.height -> wallpaperPixelBudget
            else -> SketchSize.Origin
        }
    val request =
        remember(context, resolved.model, resolved.signature, target, blurred) {
            ImageRequest(context, resolved.model) {
                memoryCachePolicy(CachePolicy.ENABLED)
                downloadCachePolicy(CachePolicy.ENABLED)
                resultCachePolicy(if (blurred) CachePolicy.ENABLED else CachePolicy.DISABLED)
                size(target)
                if (target != SketchSize.Origin) precision(Precision.LESS_PIXELS)
                setExtra(
                    key = "wallpaper_sig",
                    value = resolved.signature,
                    cacheKey = resolved.signature,
                    requestKey = resolved.signature,
                )
            }
        }
    rememberAsyncImagePainter(
        request = request,
        filterQuality = if (blurred) FilterQuality.Low else FilterQuality.High,
    )
}

private fun wallpaperSignature(model: String, refreshKey: Int): String =
    if (model.startsWith("file://")) {
        val file = File(model.removePrefix("file://"))
        "${file.lastModified()}:${file.length()}"
    } else {
        "$model:$refreshKey"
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
                if (error is CancellationException) throw error
            }
            .getOrNull()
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
    resolved: ResolvedWallpaperSource?,
    surface: Color,
    fallback: Color,
): Color {
    val context = LocalContext.current
    val dark = isDarkSurface(surface)
    val cacheKey = resolved?.let { "${it.model}|${it.signature}|$dark" }
    val cached = remember(cacheKey) { cacheKey?.let(wallpaperAccentCache::get) }
    val accent by
        produceState(cached ?: surface.copy(alpha = 0f), resolved, dark, fallback) {
            if (resolved == null || cacheKey == null) return@produceState
            value =
                cached
                    ?: withContext(Dispatchers.IO) {
                        readWallpaperAccent(context, resolved.model, dark)?.also {
                            wallpaperAccentCache.put(cacheKey, it)
                        }
                    }
                    ?: fallback
        }
    return accent
}

private fun readWallpaperAccent(context: Context, model: String, dark: Boolean): Color? {
    val bitmap = decodeWallpaperAccentSample(context, model) ?: return null
    return try {
        vibrantWallpaperAccent(bitmap, dark)
    } finally {
        bitmap.recycle()
    }
}

private fun decodeWallpaperAccentSample(context: Context, model: String): Bitmap? = runCatching {
    val stream =
        when {
            model == bundledWallpaper.model -> context.resources.openRawResource(R.raw.wallpaper)
            model.startsWith("file://") -> File(model.removePrefix("file://")).inputStream()
            else -> context.contentResolver.openInputStream(model.toUri())
        }
    stream?.use { input ->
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
    .onFailure { if (it is CancellationException) throw it }
    .getOrNull()

/**
 * Picks a vibrant seed the way a palette extractor would: hue buckets that cover many saturated pixels outrank a single
 * neon speck. Clamp the winning colour for the greeting's actual surface.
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
