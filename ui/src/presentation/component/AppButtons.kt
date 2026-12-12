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

package com.github.yumeyucca.yumebox.presentation.component

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.disabled
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.LocalGlassBackdrop
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import top.yukonga.miuix.kmp.basic.Button
import top.yukonga.miuix.kmp.basic.ButtonDefaults
import top.yukonga.miuix.kmp.glass.GlassDialogButton
import top.yukonga.miuix.kmp.glass.GlassDialogButtonRole
import top.yukonga.miuix.kmp.glass.GlassIconButton
import top.yukonga.miuix.kmp.glass.GlassNavigationBarDefaults
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.material.GlassShadows
import top.yukonga.miuix.kmp.theme.LocalContentColor

enum class AppButtonEmphasis {
    Standard,

    /** A filled accent surface with its matching foreground. */
    Primary,

    /** Accent text on the same quiet surface as the adjacent dismiss action. */
    DialogConfirm,
    Destructive,
}

enum class AppButtonStyle {
    Standard,
    GlassDialog,
}

@Composable
fun AppButton(
    onClick: () -> Unit,
    text: String,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    emphasis: AppButtonEmphasis = AppButtonEmphasis.Standard,
    style: AppButtonStyle = AppButtonStyle.Standard,
) {
    AppButton(onClick = onClick, modifier = modifier, enabled = enabled, emphasis = emphasis, style = style) {
        AppText(text = text, style = AppTheme.type.button)
    }
}

@Composable
fun AppButton(
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    emphasis: AppButtonEmphasis = AppButtonEmphasis.Standard,
    style: AppButtonStyle = AppButtonStyle.Standard,
    content: @Composable RowScope.() -> Unit,
) {
    if (style == AppButtonStyle.GlassDialog) {
        GlassDialogButton(
            onClick = onClick,
            modifier = modifier,
            enabled = enabled,
            role =
                when (emphasis) {
                    AppButtonEmphasis.Standard,
                    AppButtonEmphasis.DialogConfirm -> GlassDialogButtonRole.Normal
                    AppButtonEmphasis.Primary -> GlassDialogButtonRole.Primary
                    AppButtonEmphasis.Destructive -> GlassDialogButtonRole.Destructive
                },
            content = content,
        )
        return
    }
    Button(
        onClick = onClick,
        modifier = modifier,
        enabled = enabled,
        colors =
            when (emphasis) {
                AppButtonEmphasis.Standard -> ButtonDefaults.buttonColors()
                AppButtonEmphasis.Primary ->
                    ButtonDefaults.buttonColorsPrimary(
                        color = AppTheme.scheme.accent,
                        contentColor = AppTheme.scheme.onAccent,
                    )
                AppButtonEmphasis.DialogConfirm -> ButtonDefaults.buttonColors(contentColor = AppTheme.scheme.accent)
                AppButtonEmphasis.Destructive -> ButtonDefaults.buttonColors(contentColor = AppTheme.scheme.destructive)
            },
        content = content,
    )
}

enum class AppIconButtonStyle {
    Plain,
    Rounded,
    SoftAccent,

    /** Inherits the glass material from the enclosing toolbar or sheet header. */
    Glass,

    /** Uses the navigation bar's backdrop and floating shadow. */
    NavigationGlass,
}

/** An icon action whose size or minimum size can be overridden with [modifier]. */
@Composable
fun AppIconButton(
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    style: AppIconButtonStyle = AppIconButtonStyle.Plain,
    content: @Composable () -> Unit,
) {
    if (LocalBarActions.current && (style == AppIconButtonStyle.Glass || style == AppIconButtonStyle.Plain)) {
        AppBarIconButton(onClick = onClick, modifier = modifier, enabled = enabled, content = content)
        return
    }
    val scheme = AppTheme.scheme
    val opacity = AppTheme.opacity
    val accent = style == AppIconButtonStyle.SoftAccent
    val contentColor = if (accent) scheme.accent else scheme.content
    CompositionLocalProvider(LocalContentColor provides contentColor) {
        when {
            enabled && style == AppIconButtonStyle.Glass ->
                GlassIconButton(
                    onClick = onClick,
                    modifier = modifier.semantics { role = Role.Button },
                    content = content,
                )
            enabled && style == AppIconButtonStyle.NavigationGlass ->
                GlassIconButton(
                    onClick = onClick,
                    modifier = modifier.semantics { role = Role.Button },
                    backdrop = LocalGlassBackdrop.current?.delegate,
                    size = GlassNavigationBarDefaults.Height,
                    shadow = GlassShadows.Float,
                    content = content,
                )
            else -> {
                val glass = style == AppIconButtonStyle.Glass || style == AppIconButtonStyle.NavigationGlass
                val size =
                    when (style) {
                        AppIconButtonStyle.Glass -> Modifier.size(AppGlassDefaults.ButtonSize)
                        AppIconButtonStyle.NavigationGlass -> Modifier.size(GlassNavigationBarDefaults.Height)
                        else -> Modifier.defaultMinSize(minWidth = UiDp.dp40, minHeight = UiDp.dp40)
                    }
                val surface =
                    when {
                        // The glass renderer always installs a clickable. Use its quiet solid treatment when disabled.
                        glass -> Modifier.background(GlassTopAppBarDefaults.buttonFill().copy(alpha = opacity.disabled))
                        accent -> Modifier.background(scheme.accent.copy(alpha = opacity.subtle))
                        else -> Modifier
                    }
                val shape =
                    if (style == AppIconButtonStyle.Rounded) {
                        Modifier.appSquircleClip(UiDp.dp12)
                    } else {
                        Modifier.clip(CircleShape)
                    }
                val interaction =
                    if (enabled) {
                        Modifier.clickable(role = Role.Button, onClick = onClick)
                    } else {
                        Modifier.semantics(mergeDescendants = true) {
                            role = Role.Button
                            disabled()
                        }
                    }
                Box(
                    modifier = modifier.then(size).then(shape).then(surface).then(interaction),
                    contentAlignment = Alignment.Center,
                ) {
                    if (enabled) {
                        content()
                    } else {
                        // Dim explicitly tinted icons too, without suppressing their accessibility labels.
                        Box(modifier = Modifier.alpha(opacity.disabled)) { content() }
                    }
                }
            }
        }
    }
}
