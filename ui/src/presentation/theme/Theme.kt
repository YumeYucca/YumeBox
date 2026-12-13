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

import androidx.compose.foundation.background
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.ProvideYumeStrings
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.ThemeMode
import io.github.neoruaa.glasmio.core.GlassAppearance
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.core.LocalGlasmioDisplayCutoutFixEnabled
import io.github.neoruaa.glasmio.core.glasmioColorScheme
import io.github.neoruaa.glasmio.glass.GlasmioBackdropHost
import io.github.neoruaa.glasmio.glass.GlasmioBackdropProvider
import io.github.neoruaa.glasmio.glass.render.Backdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberCanvasBackdrop
import top.yukonga.miuix.kmp.theme.MiuixTheme

internal val LocalPlatformSystemUiEffect = compositionLocalOf<@Composable (isDark: Boolean) -> Unit> { {} }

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
    liquidGlass: Boolean = false,
    content: @Composable () -> Unit,
) = ProvideYumeStrings {
    val isDark = (themeMode ?: ThemeMode.Auto).isDark()
    LocalPlatformSystemUiEffect.current(isDark)
    val colorScheme = remember(isDark) { seedColorScheme(isDark) }

    val accent = colorScheme.primary
    val glassScheme = remember(isDark, accent) { glasmioColorScheme(isDark, accent) }
    // The activity owns window insets. Liquid glass only changes the material, never the page recording.
    CompositionLocalProvider(LocalGlasmioDisplayCutoutFixEnabled provides false) {
        GlasmioTheme(
            isDark = isDark,
            colorScheme = glassScheme,
            appearance = GlassAppearance(liquidGlassEnabled = liquidGlass),
        ) {
            MiuixTheme(colors = colorScheme) {
                ProvideAppTokens {
                    // The root records just the window background; every page then records its own body into the
                    // layer its route owns, so glass overlays sample the page instead of the shell.
                    GlasmioBackdropHost(
                        modifier = Modifier.fillMaxSize(),
                        sampledContent = {
                            Box(Modifier.fillMaxSize().background(AppTheme.scheme.surface))
                        },
                        overlayContent = { content() },
                    )
                }
            }
        }
    }
}

/** Scope a control's own glass source without installing another theme. */
@Composable
fun AppGlassContent(
    backdrop: Backdrop = rememberCanvasBackdrop(AppTheme.scheme.surface),
    content: @Composable () -> Unit,
) {
    GlasmioBackdropProvider(backdrop, content)
}
