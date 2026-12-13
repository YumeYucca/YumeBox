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

package com.github.yumeyucca.yumebox.feature.editor.component

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.union
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.currentYumeStrings
import com.github.yumeyucca.yumebox.feature.editor.engine.LocalEditorContentInsets
import com.github.yumeyucca.yumebox.feature.editor.engine.TextSelectionHost
import com.github.yumeyucca.yumebox.presentation.component.AppBarIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.EditorTopBar
import com.github.yumeyucca.yumebox.presentation.navigation.LocalRouteExiting
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.glass.render.backdrops.layerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.trackBackdropPosition
import io.github.yumeyucca.lucide.ChevronLeft
import io.github.yumeyucca.lucide.Lucide

private val EditorBarHeight = 54.dp

/** Only the opaque document feeds the glass. Both bars float above it, outside the recording. */
@Composable
internal fun EditorViewport(
    title: String,
    hasUnsavedChanges: Boolean,
    onNavigateUp: () -> Unit,
    onDiscard: () -> Unit,
    locked: Boolean,
    dismissSearch: (() -> Unit)?,
    bottomInset: Dp,
    actions: @Composable (Modifier) -> Unit,
    overlay: @Composable BoxScope.() -> Unit,
    content: @Composable () -> Unit,
) {
    val backdrop = rememberLayerBackdrop()
    AppGlassContent(backdrop = backdrop) {
        val colors = GlasmioTheme.colors
        val statusHeight = WindowInsets.statusBars.asPaddingValues().calculateTopPadding()
        val blurTail = if (GlasmioTheme.appearance.usesBackdrop) 34.dp else 0.dp
        val topInset = statusHeight + EditorBarHeight + blurTail
        val insets = remember(topInset, bottomInset) { PaddingValues(top = topInset, bottom = bottomInset) }
        val density = LocalDensity.current
        var navigationWidth by remember { mutableIntStateOf(0) }
        var actionsWidth by remember { mutableIntStateOf(0) }
        val titlePadding = with(density) { maxOf(104.dp, maxOf(navigationWidth, actionsWidth).toDp()) } + 24.dp
        val currentExiting by rememberUpdatedState(LocalRouteExiting.current)
        val liveInsets = WindowInsets.ime.union(WindowInsets.navigationBars)
        var frozenBottomPx by remember { mutableIntStateOf(0) }
        val containerInsets =
            remember(liveInsets) {
                object : WindowInsets {
                    override fun getLeft(density: Density, layoutDirection: LayoutDirection): Int =
                        liveInsets.getLeft(density, layoutDirection)

                    override fun getTop(density: Density): Int = liveInsets.getTop(density)

                    override fun getRight(density: Density, layoutDirection: LayoutDirection): Int =
                        liveInsets.getRight(density, layoutDirection)

                    override fun getBottom(density: Density): Int =
                        if (currentExiting) {
                            frozenBottomPx
                        } else {
                            liveInsets.getBottom(density).also { frozenBottomPx = it }
                        }
                }
            }

        EditorExitGuard(hasUnsavedChanges, onNavigateUp, onDiscard, locked, dismissSearch) { onBack ->
            Box(
                Modifier.fillMaxSize()
                    .background(colors.elevatedBackground)
                    .windowInsetsPadding(containerInsets),
            ) {
                // Keep selection handles, magnifier and menu outside the layer they sample.
                TextSelectionHost {
                    CompositionLocalProvider(LocalEditorContentInsets provides insets) {
                        Box(
                            Modifier.fillMaxSize()
                                .layerBackdrop(backdrop, reuseContent = true)
                                .trackBackdropPosition(backdrop)
                                .background(colors.elevatedBackground),
                        ) {
                            content()
                        }
                    }
                }
                overlay()
                EditorTopBar(
                    title = "",
                    backgroundColor = colors.elevatedBackground,
                    backdrop = backdrop,
                    navigation = {
                        AppBarIconButton(
                            onClick = onBack,
                            enabled = !locked,
                            modifier = Modifier.onSizeChanged { navigationWidth = it.width },
                        ) {
                            AppIcon(
                                Lucide.ChevronLeft,
                                contentDescription = currentYumeStrings.Component.Navigation.Back,
                                tint = colors.content,
                            )
                        }
                    },
                    actions = {
                        actions(Modifier.onSizeChanged { actionsWidth = it.width })
                    },
                    modifier = Modifier.fillMaxWidth(),
                )
                Box(
                    Modifier.fillMaxWidth()
                        .statusBarsPadding()
                        .height(EditorBarHeight)
                        .padding(horizontal = titlePadding),
                    contentAlignment = Alignment.Center,
                ) {
                    EditorFileTitle(title = title, enabled = !locked)
                }
            }
        }
    }
}
