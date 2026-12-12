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

@file:Suppress("ConstPropertyName", "FunctionName")

package com.github.yumeyucca.yumebox.presentation.theme

import androidx.compose.foundation.background
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import com.github.yumeyucca.yumebox.presentation.component.AppLayerBackdrop
import top.yukonga.miuix.kmp.blur.BlendColorEntry
import top.yukonga.miuix.kmp.blur.BlurColors
import top.yukonga.miuix.kmp.blur.textureBlur
import top.yukonga.miuix.kmp.material.isRuntimeShaderSupported

/**
 * Captured page backdrop feeding every glass surface (bottom bar, Moe sidebar). Hosts attach
 * [top.yukonga.miuix.kmp.blur.layerBackdrop] with this instance and provide it; `null` disables glass and every
 * consumer falls back to a solid surface.
 *
 * Glass consumers must live OUTSIDE the subtree the backdrop captures (the main pager): a blur node sampling a backdrop
 * recorded over its own ancestors makes HyperOS hwui corrupt the RenderNode tree during prepareTree (SIGSEGV,
 * RenderThread). The floating delay-test FAB on the node page therefore uses solid chrome instead of sampling
 * [LocalGlassBackdrop].
 */
val LocalGlassBackdrop = compositionLocalOf<AppLayerBackdrop?> { null }

/** Whether Glasmio liquid refraction is enabled; backdrop blur and sampling remain active when disabled. */
val LocalLiquidGlassEnabled = compositionLocalOf { true }

/**
 * Per-route backdrop captured by `AppScaffold` over the scaffold body; the top bar samples it for progressive blur. The
 * top bar composes in the Scaffold's topBar slot, OUTSIDE the captured body subtree, so the HyperOS same-subtree
 * corruption constraint is respected. `null` (screens not hosted in AppScaffold, e.g. the Moe home chrome) keeps the
 * scrim-only top bar.
 */
val LocalTopBarBackdrop = compositionLocalOf<AppLayerBackdrop?> { null }

/**
 * Backdrop captured by a root pane [top.yukonga.miuix.kmp.basic.Scaffold] (such as `MainContentHost`'s single-pane or
 * dual-pane shells) over the full pane body including floating bars, strictly outside the root Scaffold's popup host.
 * Overlays with `renderInRootScaffold = true` sample this so sheets covering the bottom bar stay aligned with the host
 * that actually renders them.
 */
val LocalRootOverlayBackdrop = compositionLocalOf<AppLayerBackdrop?> { null }

/**
 * Backdrop for glass overlays (bottom sheets, dropdown popups, anchored menus). Prefer the active overlay backdrop
 * (e.g. a page-root capture outside `AppScaffold`, a sheet's inner content capture, or the root pane capture) before
 * falling back to route or main-pager captures.
 */
val LocalOverlayBackdrop = compositionLocalOf<AppLayerBackdrop?> { null }

/**
 * The backdrop an anchored glass surface or overlay should sample: prefer the dedicated overlay capture, then the
 * route's body capture, and finally the shared main-page capture.
 */
@Composable
fun glassSurfaceBackdrop(): AppLayerBackdrop? =
    LocalOverlayBackdrop.current ?: LocalTopBarBackdrop.current ?: LocalGlassBackdrop.current

/** Backdrop for app-owned glass surfaces. Liquid glass controls refraction, not backdrop sampling. */
@Composable fun appGlassSurfaceBackdrop(): AppLayerBackdrop? = glassSurfaceBackdrop()

/**
 * Blur & glass plumbing on top of `miuix-blur`. Device without RuntimeShader (Android < 33) render every glass surface
 * as its solid fallback — never raw see-through.
 */
object YumeBlur {
    /** Default glass blur radius (dp-as-float, miuix-blur convention, clamped to 150). */
    const val GlassBlurRadius = 26f

    /**
     * Frosted-glass surface blurring the page behind [backdrop]; solid [fallbackColor] when the backdrop is absent or
     * the device has no RuntimeShader support. [tint] is blended over the blur (NexioSchedule-style translucent surface
     * tint).
     */
    fun Modifier.glassSurface(
        backdrop: AppLayerBackdrop?,
        shape: Shape,
        fallbackColor: Color,
        blurRadius: Float = GlassBlurRadius,
        tint: Color? = null,
    ): Modifier =
        if (backdrop != null && isRuntimeShaderSupported()) {
            textureBlur(
                backdrop = backdrop.delegate,
                shape = shape,
                blurRadius = blurRadius,
                colors =
                    if (tint != null) {
                        BlurColors(blendColors = listOf(BlendColorEntry(color = tint)))
                    } else {
                        BlurColors()
                    },
            )
        } else {
            background(fallbackColor, shape)
        }
}
