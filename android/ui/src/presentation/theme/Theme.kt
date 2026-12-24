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

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.presentation.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.ProvideYumeStrings
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ThemeMode
import io.github.neoruaa.glasmio.core.GlasmioShapes
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.core.GlassAppearance
import io.github.neoruaa.glasmio.core.LocalGlasmioDisplayCutoutFixEnabled
import io.github.neoruaa.glasmio.core.glasmioColorScheme
import io.github.neoruaa.glasmio.glass.GlasmioBackdropHost
import io.github.neoruaa.glasmio.glass.GlasmioBackdropProvider
import io.github.neoruaa.glasmio.glass.render.Backdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberCanvasBackdrop
import io.github.neoruaa.glasmio.icons.GlasmioIconProvider
import io.github.neoruaa.glasmio.icons.GlasmioIconResolver
import io.github.neoruaa.glasmio.icons.MaterialGlasmioIconResolver
import top.yukonga.miuix.kmp.squircle.LocalSquircleEnabled
import top.yukonga.miuix.kmp.theme.MiuixTheme

internal val LocalPlatformSystemUiEffect = compositionLocalOf<@Composable (isDark: Boolean) -> Unit> { {} }

/** Global blur switch read by every surface that samples a backdrop. */
val LocalAppBlurEnabled = staticCompositionLocalOf { true }

private val FallbackGlasmioShapes =
    GlasmioShapes(
        extraSmall = RoundedCornerShape(8.dp),
        small = RoundedCornerShape(16.dp),
        medium = RoundedCornerShape(26.dp),
        large = RoundedCornerShape(38.dp),
        extraLarge = RoundedCornerShape(44.dp),
    )

/**
 * Whether this mode resolves to a dark colour scheme.
 *
 * [ThemeMode.Auto] follows the system; the explicit modes pin the answer so a user who picked "Light" keeps a light UI
 * even when the system is dark. Every surface that needs to know (theme, moe home, system UI) asks this one question
 * instead of re-deriving the mapping.
 */
@Composable
fun ThemeMode.isDark(): Boolean =
    when (this) {
        ThemeMode.Auto -> isSystemInDarkTheme()
        ThemeMode.Light -> false
        ThemeMode.Dark -> true
    }

/** Display label of the mode, resolved against the current locale on every read. */
val ThemeMode.label: String
    get() =
        when (this) {
            ThemeMode.Auto -> YumeTxt.AppSettings.Interface.ThemeModeSystem
            ThemeMode.Light -> YumeTxt.AppSettings.Interface.ThemeModeLight
            ThemeMode.Dark -> YumeTxt.AppSettings.Interface.ThemeModeDark
        }

@Composable
fun YumeTheme(
    themeMode: ThemeMode? = null,
    themeSeedColorArgb: Long = DEFAULT_THEME_SEED_ARGB,
    liquidGlass: Boolean = false,
    smoothCorners: Boolean = true,
    blurEnabled: Boolean = true,
    reduceTransparency: Boolean = false,
    content: @Composable () -> Unit,
) = ProvideYumeStrings {
    val isDark = (themeMode ?: ThemeMode.Auto).isDark()
    LocalPlatformSystemUiEffect.current(isDark)
    val colorScheme = remember(isDark, themeSeedColorArgb) { seedColorScheme(isDark, themeSeedColorArgb) }

    val accent = colorScheme.primary
    val glassScheme = remember(isDark, accent) { glasmioColorScheme(isDark, accent) }
    val effectiveBlur = blurEnabled && !reduceTransparency
    val appearance =
        remember(liquidGlass, reduceTransparency, blurEnabled) {
            GlassAppearance(
                liquidGlassEnabled = liquidGlass,
                reduceTransparency = reduceTransparency || !blurEnabled,
            )
        }
    val shapes = remember(smoothCorners) { if (smoothCorners) GlasmioShapes() else FallbackGlasmioShapes }
    CompositionLocalProvider(
        LocalGlasmioDisplayCutoutFixEnabled provides false,
        LocalSquircleEnabled provides smoothCorners,
        LocalAppBlurEnabled provides effectiveBlur,
    ) {
        GlasmioIconProvider(resolver = AppGlasmioIconResolver) {
            GlasmioTheme(
                isDark = isDark,
                colorScheme = glassScheme,
                appearance = appearance,
                shapes = shapes,
            ) {
                MiuixTheme(colors = colorScheme) {
                    ProvideAppTokens {
                        GlasmioBackdropHost(
                            sampledColor = AppTheme.scheme.surface,
                            modifier = Modifier.fillMaxSize(),
                            overlayContent = { content() },
                        )
                    }
                }
            }
        }
    }
}

/**
 * The fork draws its chrome with Apple symbol names but ships Apache-2.0 Material fallbacks, since the Apple symbol
 * font is not redistributable and this build installs no symbol typeface. Material's arrow is the wrong fallback for a
 * disclosure, so `chevron.forward`/`chevron.backward` keep the thin chevron shape the controls intend, while
 * `arrow.forward`/`arrow.backward` stay arrows.
 */
private object AppGlasmioIconResolver : GlasmioIconResolver {
    override fun resolve(systemName: String): ImageVector =
        MaterialGlasmioIconResolver.resolve(
            when {
                systemName.startsWith("chevron.forward") -> systemName.replaceFirst("chevron.forward", "chevron.right")
                systemName.startsWith("chevron.backward") -> systemName.replaceFirst("chevron.backward", "chevron.left")
                else -> systemName
            }
        )
}

/** Scope a control's own glass source without installing another theme. */
@Composable
fun AppGlassContent(
    backdrop: Backdrop = rememberCanvasBackdrop(AppTheme.scheme.surface),
    content: @Composable () -> Unit,
) {
    GlasmioBackdropProvider(backdrop, content)
}
