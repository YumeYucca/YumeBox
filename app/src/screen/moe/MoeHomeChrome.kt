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
 */

@file:Suppress("FunctionName", "ConvertLongToDuration", "KotlinConstantConditions")

package com.github.yumeyucca.yumebox.screen.moe

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandHorizontally
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkHorizontally
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.*
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AnimationSpecs
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.YumeBlur.glassSurface
import com.github.yumeyucca.yumebox.presentation.theme.isDarkTheme
import com.github.yumeyucca.yumebox.screen.home.HomeProxyControlState
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.PencilSparkles
import io.github.yumeyucca.lucide.Rss

@Composable
internal fun MoeSidebarDecoration(
    backdrop: AppLayerBackdrop?,
    blurEnabled: Boolean,
    blurProgress: Float,
    modifier: Modifier = Modifier,
    content: @Composable BoxScope.() -> Unit,
) {
    val spacing = AppTheme.spacing
    val darkSurface = isDarkTheme()
    val glassGradientStart =
        if (darkSurface) {
            Color.Black.copy(alpha = 0.36f)
        } else {
            AppTheme.scheme.surface.copy(alpha = 0.23f)
        }
    val glassGradientEnd =
        if (darkSurface) {
            AppTheme.scheme.surface.copy(alpha = 0.18f)
        } else {
            AppTheme.scheme.surface.copy(alpha = 0.16f)
        }
    val glassGradientBrush =
        remember(glassGradientStart, glassGradientEnd) {
            Brush.horizontalGradient(colors = listOf(glassGradientStart, glassGradientEnd))
        }
    val clampedBlurProgress = blurProgress.coerceIn(0f, 1f)
    val blurRadius = lerpDp(30.dp, 52.dp, clampedBlurProgress)
    val blurModifier =
        if (blurEnabled) {
            Modifier.glassSurface(
                backdrop = backdrop,
                shape = RectangleShape,
                fallbackColor = AppTheme.scheme.surface.copy(alpha = if (darkSurface) 0.78f else 0.88f),
                blurRadius = blurRadius.value,
                tint =
                    if (darkSurface) {
                        Color.Black.copy(alpha = 0.24f)
                    } else {
                        AppTheme.scheme.surface.copy(alpha = 0.13f)
                    },
            )
        } else {
            Modifier
        }

    Box(
        modifier =
            modifier
                .then(blurModifier)
                .background(
                    brush = glassGradientBrush,
                    shape = RectangleShape,
                )
                .padding(
                    horizontal = 0.dp,
                    vertical = spacing.space24,
                ),
        content = content,
    )
}

@Composable
internal fun MoeSidebarContent(
    topValue: String,
    bottomValue: String,
    batteryPercent: Int?,
    icons: List<MoeSidebarIconItem>,
    visibleWidth: Dp,
) {
    // Keep the rail inside the visible sidebar width; the content panel starts immediately after
    // this width, so adding horizontal decoration padding would push digits under the panel.
    val laneWidth = visibleWidth.coerceAtLeast(0.dp)
    Box(
        modifier = Modifier.fillMaxHeight().width(laneWidth),
        contentAlignment = Alignment.TopCenter,
    ) {
        MoeSidebarRail(
            topValue = topValue,
            bottomValue = bottomValue,
            batteryPercent = batteryPercent,
            icons = icons,
            modifier = Modifier.fillMaxSize(),
        )
    }
}

private const val MOE_LAUNCH_TEXT_SLIDE_DURATION = 280
private const val MOE_UPDATE_BUTTON_ENTER_DURATION = 320
private const val MOE_UPDATE_BUTTON_EXIT_DURATION = 220

private data class MoeLaunchLabel(val text: String, val order: Int)

@Composable
internal fun MoeLaunchControls(
    controlState: HomeProxyControlState,
    enabled: Boolean,
    isRemoteController: Boolean,
    surfaceColor: Color,
    modifier: Modifier = Modifier,
    onSettingsClick: () -> Unit,
    onLaunchClick: () -> Unit,
    hasUpdate: Boolean,
    onUpdateClick: () -> Unit,
) {
    Row(
        modifier = modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(MoeUi.Button.controlGap),
    ) {
        MoeCircleActionButton(
            surfaceColor = surfaceColor,
            icon = Lucide.PencilSparkles,
            contentDescription = YumeTxt.Home.Settings.Title,
            onClick = onSettingsClick,
        )
        MoeLaunchButton(
            controlState = controlState,
            enabled = enabled,
            isRemoteController = isRemoteController,
            surfaceColor = surfaceColor,
            modifier = Modifier.weight(1f),
            onClick = onLaunchClick,
        )
        // The slot follows update availability only. Keying it on the runtime phase too made the
        // weighted launch button resize on Idle -> Connecting (then back on Running), so its centred
        // label jerked sideways the moment a launch began whenever an update was waiting.
        AnimatedVisibility(
            visible = hasUpdate,
            enter =
                fadeIn(
                    animationSpec =
                        tween(
                            MOE_UPDATE_BUTTON_ENTER_DURATION,
                            easing = AnimationSpecs.EmphasizedDecelerate,
                        )
                ) +
                    expandHorizontally(
                        expandFrom = Alignment.End,
                        animationSpec =
                            tween(
                                MOE_UPDATE_BUTTON_ENTER_DURATION,
                                easing = AnimationSpecs.EmphasizedDecelerate,
                            ),
                    ),
            exit =
                fadeOut(
                    animationSpec =
                        tween(
                            MOE_UPDATE_BUTTON_EXIT_DURATION,
                            easing = AnimationSpecs.EmphasizedAccelerate,
                        )
                ) +
                    shrinkHorizontally(
                        shrinkTowards = Alignment.End,
                        animationSpec =
                            tween(
                                MOE_UPDATE_BUTTON_EXIT_DURATION,
                                easing = AnimationSpecs.EmphasizedAccelerate,
                            ),
                    ),
            label = "moe_update_button_visibility",
        ) {
            MoeCircleActionButton(
                surfaceColor = surfaceColor,
                icon = Lucide.Rss,
                contentDescription = YumeTxt.Home.Update.IconDescription,
                onClick = onUpdateClick,
            )
        }
    }
}

@Composable
private fun moeLaunchButtonBorderColor(): Color {
    val isDark = isDarkTheme()
    return AppTheme.scheme.onBackground.copy(alpha = if (isDark) 0.22f else 0.08f)
}

@Composable
private fun MoeCircleActionButton(
    surfaceColor: Color,
    icon: ImageVector,
    contentDescription: String,
    onClick: () -> Unit,
) {
    val interactionSource = remember { MutableInteractionSource() }
    val isPressed by interactionSource.collectIsPressedAsState()
    val pressScale by
        animateFloatAsState(
            targetValue = if (isPressed) MoeUi.Button.pressedScale else 1f,
            animationSpec = spring(dampingRatio = 1f, stiffness = 600f),
            label = "moe_launch_config_button_press_scale",
        )
    val contentColor = AppTheme.scheme.onBackground.copy(alpha = 0.62f)
    val borderColor = moeLaunchButtonBorderColor()

    Box(
        modifier =
            Modifier.graphicsLayer {
                    scaleX = pressScale
                    scaleY = pressScale
                }
                .size(MoeUi.Button.circleSize)
                .shadow(
                    elevation = MoeUi.Button.shadowElevation,
                    shape = MoeUi.Shape.launchButton,
                    clip = false,
                    ambientColor = Color.Black.copy(alpha = 0.04f),
                    spotColor = Color.Black.copy(alpha = 0.08f),
                )
                .appSquircleBackground(surfaceColor, MoeUi.Shape.launchButtonRadius)
                .appSquircleBorder(
                    width = MoeUi.Button.borderWidth,
                    color = borderColor,
                    cornerRadius = MoeUi.Shape.launchButtonRadius,
                )
                .clickable(
                    interactionSource = interactionSource,
                    indication = null,
                    onClick = onClick,
                ),
        contentAlignment = Alignment.Center,
    ) {
        AppIcon(
            imageVector = icon,
            contentDescription = contentDescription,
            tint = contentColor,
            modifier = Modifier.size(MoeUi.Button.iconSize),
        )
    }
}

@Composable
internal fun MoeLaunchButton(
    controlState: HomeProxyControlState,
    enabled: Boolean,
    isRemoteController: Boolean,
    surfaceColor: Color,
    modifier: Modifier = Modifier,
    onClick: () -> Unit,
) {
    val interactionSource = remember { MutableInteractionSource() }
    val isPressed by interactionSource.collectIsPressedAsState()
    val isRunning = controlState == HomeProxyControlState.Running
    val contentColor = AppTheme.scheme.onBackground.copy(alpha = if (enabled) 0.72f else 0.34f)
    val borderColor = moeLaunchButtonBorderColor()
    val pressScale by
        animateFloatAsState(
            targetValue = if (isPressed && enabled) MoeUi.Button.pressedScale else 1f,
            animationSpec = spring(dampingRatio = 1f, stiffness = 600f),
            label = "moe_launch_button_press_scale",
        )
    val targetLabel =
        when {
            isRemoteController && isRunning -> MoeLaunchLabel(YumeTxt.Home.Status.Running, order = 2)
            !enabled && controlState == HomeProxyControlState.Idle ->
                MoeLaunchLabel(YumeTxt.Home.Traffic.NoProfile, order = 0)

            else ->
                when (controlState) {
                    HomeProxyControlState.Idle -> MoeLaunchLabel(YumeTxt.Home.Control.Start, order = 0)
                    HomeProxyControlState.Connecting -> MoeLaunchLabel(YumeTxt.Home.Status.Connecting, order = 1)

                    HomeProxyControlState.Running ->
                        MoeLaunchLabel(
                            if (isRemoteController) YumeTxt.Home.Status.Running else YumeTxt.Home.Control.Stop,
                            order = 2,
                        )

                    HomeProxyControlState.Lost -> MoeLaunchLabel(YumeTxt.Home.Status.Lost, order = 0)
                    HomeProxyControlState.Disconnecting -> MoeLaunchLabel(YumeTxt.Home.Status.Disconnecting, order = 1)
                }
        }

    Box(
        modifier =
            modifier
                .graphicsLayer {
                    scaleX = pressScale
                    scaleY = pressScale
                }
                .fillMaxWidth()
                .shadow(
                    elevation = MoeUi.Button.shadowElevation,
                    shape = MoeUi.Shape.launchButton,
                    clip = false,
                    ambientColor = Color.Black.copy(alpha = 0.04f),
                    spotColor = Color.Black.copy(alpha = 0.08f),
                )
                .height(MoeUi.Button.height)
                .appSquircleBackground(surfaceColor, MoeUi.Shape.launchButtonRadius)
                .appSquircleBorder(
                    width = MoeUi.Button.borderWidth,
                    color = borderColor,
                    cornerRadius = MoeUi.Shape.launchButtonRadius,
                )
                .appSquircleClip(MoeUi.Shape.launchButtonRadius)
                .clickable(
                    enabled = enabled,
                    interactionSource = interactionSource,
                    indication = null,
                    onClick = onClick,
                )
                .padding(
                    horizontal = MoeUi.Button.horizontalPadding,
                    vertical = MoeUi.Button.verticalPadding,
                )
    ) {
        Box(
            modifier = Modifier.align(Alignment.Center).heightIn(min = 28.dp).fillMaxWidth(),
            contentAlignment = Alignment.Center,
        ) {
            AnimatedContent(
                targetState = targetLabel,
                modifier = Modifier.fillMaxWidth(),
                transitionSpec = {
                    val forward = targetState.order >= initialState.order
                    val slideSpec =
                        tween<IntOffset>(
                            durationMillis = MOE_LAUNCH_TEXT_SLIDE_DURATION,
                            easing = AnimationSpecs.StandardEasing,
                        )
                    val fadeSpec =
                        tween<Float>(
                            durationMillis = MOE_LAUNCH_TEXT_SLIDE_DURATION,
                            easing = AnimationSpecs.StandardEasing,
                        )
                    (slideInVertically(
                            initialOffsetY = { if (forward) it else -it },
                            animationSpec = slideSpec,
                        ) + fadeIn(animationSpec = fadeSpec))
                        .togetherWith(
                            slideOutVertically(
                                targetOffsetY = { if (forward) -it else it },
                                animationSpec = slideSpec,
                            ) + fadeOut(animationSpec = fadeSpec)
                        )
                },
                label = "moe_launch_button_text",
            ) { label ->
                AppText(
                    text = label.text,
                    color = contentColor,
                    style = AppTheme.type.body1,
                    fontWeight = FontWeight.SemiBold,
                    fontSize = 16.sp,
                    softWrap = false,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        }
    }
}
