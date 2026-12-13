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

package com.github.yumeyucca.yumebox.presentation.shell

import androidx.compose.animation.core.SpringSpec
import androidx.compose.animation.core.animate
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.gestures.detectVerticalDragGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyLayoutScrollScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.MotionDurationScale
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.layout
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.lerp
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppProgress
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.kyant.shapes.Capsule
import io.github.neoruaa.glasmio.core.LocalGlassColors
import io.github.neoruaa.glasmio.glass.GlassSurface
import io.github.neoruaa.glasmio.glass.GlassSurfaceStyle
import io.github.neoruaa.glasmio.scaffold.GlasmioNavigationScrollState
import io.github.neoruaa.glasmio.ui.CompactBottomControlSize
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.NavigationBarSurfaceHeight
import io.github.yumeyucca.lucide.LocateFixed
import io.github.yumeyucca.lucide.Lucide
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.pow
import kotlin.math.roundToInt
import kotlin.math.roundToLong
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.launch

private val controlEdge = (NavigationBarSurfaceHeight + CompactBottomControlSize) / 2
private val inlineInset = controlEdge + UiDp.dp14
private val travel =
    NavigationBarSurfaceHeight + MainBottomBarDefaults.AccessoryReservation - controlEdge

private fun accessorySpring(damping: Float, response: Double) =
    spring<Float>(
        dampingRatio = damping,
        stiffness = (2 * PI / response).pow(2).toFloat(),
        visibilityThreshold = .0001f,
    )

// MeiloX MiniPlayerChromeMotion: narrow before descending, lift before widening.
private val narrow = accessorySpring(.72f, .36)
private val descend = accessorySpring(.76f, .42)
private val lift = accessorySpring(.72f, .30)

private class AccessoryAxis(initial: Float) {
    val progress = mutableFloatStateOf(initial)
    private var velocity = 0f

    // Keep the last frame's velocity across both the 50 ms handoff and a direction reversal.
    suspend fun move(target: Float, spec: SpringSpec<Float>) {
        if (progress.floatValue == target && velocity == 0f) return
        animate(progress.floatValue, target, initialVelocity = velocity, animationSpec = spec) {
            position,
            speed ->
            progress.floatValue = position
            velocity = speed
        }
        velocity = 0f
    }
}

@Composable
internal fun BottomAccessorySurface(
    slot: BottomBarAccessorySlot,
    navigation: GlasmioNavigationScrollState,
    tabWidth: Dp,
    inline: Boolean,
) {
    // Switching groups scrolls programmatically, outside the nested-scroll gesture driver.
    // Preserve the restored bar position on attach and only expand on a live switch.
    LaunchedEffect(slot, navigation) {
        snapshotFlow { slot.contentKey() }.drop(1).collect { navigation.expand() }
    }
    val compact = navigation.isCompact
    val target = if (compact) 1f else 0f
    val x = remember(inline) { AccessoryAxis(target) }
    val y = remember(inline) { AccessoryAxis(target) }
    if (!inline) {
        LaunchedEffect(compact, x) {
            val first = if (compact) x else y
            val second = if (compact) y else x
            val scale = coroutineContext[MotionDurationScale]?.scaleFactor ?: 1f
            if (scale > 0f && first.progress.floatValue != target) {
                val lead = launch { first.move(target, if (compact) narrow else lift) }
                delay((50 * scale).roundToLong())
                lead.cancelAndJoin()
            }
            val settle = if (compact) descend else narrow
            launch { first.move(target, settle) }
            second.move(target, settle)
        }
    }
    val morph: State<Float> =
        if (inline) navigation.compactProgress
        else
            remember(x, y) {
                derivedStateOf { (x.progress.floatValue + y.progress.floatValue) / 2f }
            }
    val active = LocalBottomBarTrailingAction.current?.accessory === slot
    val contentKey = slot.contentKey()
    Box(contentAlignment = Alignment.TopEnd) {
        // Reserve the hit area above the capsule even while idle. The locator follows the capsule's
        // vertical spring but aligns to the moving outer edge of the separate trailing control.
        key(slot, contentKey) {
            slot.locator(
                active,
                Modifier.offset {
                    val inset =
                        (NavigationBarSurfaceHeight - CompactBottomControlSize) / 2 *
                            navigation.compactProgress.value
                    IntOffset(
                        -inset.roundToPx(),
                        (if (inline) inset else travel * y.progress.floatValue).roundToPx(),
                    )
                },
            )
        }
        GlassSurface(
            shape = Capsule(),
            enabled = active,
            style = GlassSurfaceStyle.Navigation,
            morphProgress = morph,
            morphVerticalTravel = if (inline) UiDp.dp0 else travel,
            onClick = slot.onClick,
            modifier =
                Modifier.padding(top = CompactBottomControlSize + UiDp.dp8)
                    .layout { measurable, constraints ->
                        // The outer allocation stays fixed so the navigation never moves with the
                        // accessory.
                        val width = constraints.maxWidth
                        val start: Dp
                        val end: Dp
                        val height: Dp
                        val top: Dp
                        if (inline) {
                            val progress = navigation.compactProgress.value
                            start = lerp(tabWidth + UiDp.dp14, inlineInset, progress)
                            end =
                                lerp(NavigationBarSurfaceHeight + UiDp.dp14, inlineInset, progress)
                            height = NavigationBarSurfaceHeight
                            top = (height - CompactBottomControlSize) / 2
                        } else {
                            start = inlineInset * x.progress.floatValue
                            end = start
                            height =
                                NavigationBarSurfaceHeight +
                                    MainBottomBarDefaults.AccessoryReservation
                            top = travel * y.progress.floatValue
                        }
                        val left = start.roundToPx()
                        val childWidth = (width - left - end.roundToPx()).coerceAtLeast(0)
                        val capsule =
                            measurable.measure(
                                Constraints.fixed(childWidth, CompactBottomControlSize.roundToPx())
                            )
                        layout(width, height.roundToPx().coerceAtMost(constraints.maxHeight)) {
                            capsule.placeRelative(left, top.roundToPx())
                        }
                    }
                    .pointerInput(slot, active) {
                        if (!active) return@pointerInput
                        val threshold = UiDp.dp24.toPx()
                        var drag = 0f
                        detectVerticalDragGestures(
                            onDragStart = { drag = 0f },
                            onVerticalDrag = { _, delta -> drag += delta },
                            onDragEnd = { if (drag <= -threshold) slot.onClick() },
                        )
                    },
        ) {
            // Keep the glass and its springs, never the previous item's image or delay subscription.
            key(slot, contentKey) { slot.content(morph) }
        }
    }
}

/**
 * Programmatic scroll bypasses gesture overscroll. Only the list, not its floating controls,
 * recoils.
 */
class BottomBarListLocator(val list: LazyListState) {
    private var translation by mutableFloatStateOf(0f)
    val modifier = Modifier.offset { IntOffset(0, translation.roundToInt()) }

    suspend fun scrollToTop() = locate(0)

    internal suspend fun locate(index: Int) {
        val layout = list.layoutInfo
        val viewport = layout.viewportEndOffset - layout.afterContentPadding
        if (index !in 0 until layout.totalItemsCount || viewport <= 0) return
        if (currentCoroutineContext()[MotionDurationScale]?.scaleFactor == 0f) {
            list.scrollToItem(index, if (index == 0) 0 else -viewport / 3)
            return
        }
        list.scroll {
            val scope = LazyLayoutScrollScope(list, this)
            fun remaining(): Float {
                val info = list.layoutInfo
                val rows = info.visibleItemsInfo
                // A group refresh can remove the target before the locator leaves composition.
                if (index >= info.totalItemsCount || rows.isEmpty()) return 0f
                val height = info.viewportEndOffset - info.afterContentPadding
                val target = rows.firstOrNull { it.index == index }
                val inset = if (index == 0) 0 else height / 3
                var distance = (target?.offset ?: scope.calculateDistanceTo(index)) - inset
                // The first and last rows cannot always reach the one-third line.
                val first = rows.first()
                val last = rows.last()
                if (first.index == 0) distance = maxOf(distance, first.offset)
                if (last.index == info.totalItemsCount - 1)
                    distance = minOf(distance, last.offset + last.size - height)
                return distance.toFloat()
            }

            val distance = remaining()
            if (distance == 0f) return@scroll
            val screens = abs(distance) / viewport
            val duration = 320 + (screens.coerceAtMost(10f) * 60).roundToInt()
            val recoil = -distance.coerceIn(-viewport.toFloat(), viewport.toFloat()) * .04f
            var previous = 0f
            try {
                // Re-estimate each frame until the actual row is measured, without
                // animateScrollToItem's
                // long-distance teleport. Keep the entire motion interruptible by a user drag.
                animate(0f, 1f, animationSpec = tween(duration)) { progress, _ ->
                    if (previous < 1f)
                        scrollBy(remaining() * ((progress - previous) / (1f - previous)))
                    previous = progress
                    val lead = ((progress - .9f) * 10f).coerceIn(0f, 1f)
                    translation = recoil * lead * lead
                }
                animate(
                    recoil,
                    0f,
                    animationSpec = spring(dampingRatio = .72f, stiffness = 320f),
                ) { offset, _ ->
                    translation = offset
                }
            } finally {
                translation = 0f
            }
        }
    }
}

@Composable
internal fun BottomBarLocator(
    locator: BottomBarListLocator,
    selectedIndex: Int,
    selectedKey: String,
    description: String,
    modifier: Modifier,
) {
    val list = locator.list
    // Lazy layout includes rows under both glass bars. Its origin is after beforeContentPadding.
    val offscreen by
        remember(list, selectedKey, selectedIndex) {
            derivedStateOf {
                val layout = list.layoutInfo
                val bottom = layout.viewportEndOffset - layout.afterContentPadding
                selectedIndex in 0 until layout.totalItemsCount &&
                    bottom > 0 &&
                    layout.visibleItemsInfo.none { row ->
                        row.key == selectedKey && row.offset >= 0 && row.offset + row.size <= bottom
                    }
            }
        }
    val scrolling = list.isScrollInProgress
    var idle by remember(list, selectedKey) { mutableStateOf(false) }
    var locating by remember(list, selectedKey, selectedIndex) { mutableStateOf(false) }
    LaunchedEffect(list, selectedKey, scrolling, offscreen) {
        idle = false
        if (offscreen && !scrolling) {
            delay(3_000L)
            idle = true
        }
    }
    val visible = offscreen && !idle
    LaunchedEffect(list, selectedKey, selectedIndex, locating) {
        if (!locating) return@LaunchedEffect
        try {
            locator.locate(selectedIndex)
        } finally {
            locating = false
        }
    }
    BottomControlTransition(if (visible || locating) Unit else null, modifier) { _ ->
        GlasmioIconButton(
            onClick = { locating = true },
            enabled = visible && !locating,
            style = GlassSurfaceStyle.Navigation,
            nativeNavigationFlex = true,
            size = CompactBottomControlSize,
        ) {
            if (locating) AppProgress()
            else
                AppIcon(
                    imageVector = Lucide.LocateFixed,
                    contentDescription = description,
                    modifier = Modifier.size(UiDp.dp22),
                    tint = LocalGlassColors.current.content,
                )
        }
    }
}
