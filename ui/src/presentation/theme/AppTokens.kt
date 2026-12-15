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

package com.github.yumeyucca.yumebox.presentation.theme

import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import top.yukonga.miuix.kmp.theme.Colors
import top.yukonga.miuix.kmp.theme.MiuixTheme
import top.yukonga.miuix.kmp.theme.TextStyles

/**
 * The palette every screen reads. Roles are the ones the UI actually uses; each maps onto exactly one Miuix colour so
 * migrating a call site never changes a pixel.
 */
@Immutable
data class AppScheme(
    val background: Color,
    val surface: Color,
    val surfaceVariant: Color,
    val surfaceContainer: Color,
    val raisedSurface: Color,
    val onSurfaceContainer: Color,
    val inputSurface: Color,
    val inputLabel: Color,
    val disabledContent: Color,
    val content: Color,
    val onBackground: Color,
    val secondaryContent: Color,
    val tertiaryContent: Color,
    val accent: Color,
    val onAccent: Color,
    val destructive: Color,
    val outline: Color,
    val divider: Color,
) {
    companion object {
        fun from(colors: Colors): AppScheme =
            AppScheme(
                background = colors.background,
                surface = colors.surface,
                surfaceVariant = colors.surfaceVariant,
                surfaceContainer = colors.surfaceContainer,
                raisedSurface = colors.surfaceContainerHigh,
                onSurfaceContainer = colors.onSurfaceContainer,
                inputSurface = colors.secondaryContainer,
                inputLabel = colors.onSecondaryContainer,
                disabledContent = colors.disabledOnSurface,
                content = colors.onSurface,
                onBackground = colors.onBackground,
                secondaryContent = colors.onSurfaceVariantSummary,
                tertiaryContent = colors.onSurfaceVariantActions,
                accent = colors.primary,
                onAccent = colors.onPrimary,
                destructive = colors.error,
                outline = colors.outline,
                divider = colors.dividerLine,
            )
    }
}

/** Typography roles, one per Miuix text style the UI uses. */
@Immutable
data class AppType(
    val main: TextStyle,
    val paragraph: TextStyle,
    val body1: TextStyle,
    val body2: TextStyle,
    val button: TextStyle,
    val footnote1: TextStyle,
    val footnote2: TextStyle,
    val chip: TextStyle,
    val headline1: TextStyle,
    val headline2: TextStyle,
    val subtitle: TextStyle,
    val title1: TextStyle,
    val title2: TextStyle,
    val title3: TextStyle,
    val title4: TextStyle,
) {
    companion object {
        fun from(styles: TextStyles): AppType =
            AppType(
                main = styles.main,
                paragraph = styles.paragraph,
                body1 = styles.body1,
                body2 = styles.body2,
                button = styles.button,
                footnote1 = styles.footnote1,
                footnote2 = styles.footnote2,
                chip = styles.footnote1.copy(fontSize = UiSp.sp11, fontWeight = FontWeight.Medium),
                headline1 = styles.headline1,
                headline2 = styles.headline2,
                subtitle = styles.subtitle,
                title1 = styles.title1,
                title2 = styles.title2,
                title3 = styles.title3,
                title4 = styles.title4,
            )
    }
}

internal val LocalAppScheme = staticCompositionLocalOf<AppScheme> { error("AppTheme.scheme read outside YumeTheme") }

internal val LocalAppType = staticCompositionLocalOf<AppType> { error("AppTheme.type read outside YumeTheme") }

/** Publishes the resolved Miuix palette as [AppScheme] and [AppType]; [YumeTheme] is the only caller. */
@Composable
internal fun ProvideAppTokens(content: @Composable () -> Unit) {
    val colors = MiuixTheme.colorScheme
    val styles = MiuixTheme.textStyles
    CompositionLocalProvider(
        LocalAppScheme provides AppScheme.from(colors),
        LocalAppType provides AppType.from(styles),
        content = content,
    )
}
