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

package com.github.yumeyucca.yumebox.presentation.search

import androidx.activity.compose.BackHandler
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.Easing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.snap
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.updateTransition
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.setTextAndPlaceCursorAtEnd
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.BlurEffect
import androidx.compose.ui.graphics.LayerOutsets
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.TileMode
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.layout
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.zIndex
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppIconButton
import com.github.yumeyucca.yumebox.presentation.component.AppIconButtonStyle
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.exp
import kotlin.math.sin
import kotlin.math.sqrt
import kotlinx.coroutines.delay
import top.yukonga.miuix.kmp.glass.GlassTopAppBarDefaults
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Close1
import top.yukonga.miuix.kmp.icon.symbol.Search
import top.yukonga.miuix.kmp.icon.symbol.SearchBoxClear
import top.yukonga.miuix.kmp.symbol.rememberSymbolPainter
import top.yukonga.miuix.kmp.symbol.toImageVector

private const val SEARCH_TOP_BAR_BLUR_RADIUS = 50f
private const val SEARCH_TRANSITION_MILLIS = 400L
private val SEARCH_SHADOW_OUTSET = UiDp.dp48

// Same curve as the Miuix glass demo: a lightly damped spring evaluated across the 400ms animator.
private val SearchModeEasing: Easing = run {
    val omega = 2.0 * PI / 0.75f
    val stiffness = (omega * omega).toFloat()
    val damping = (0.98f * 2.0 * omega).toFloat()
    val decay = -damping / 2f
    val frequency = sqrt(-(damping.toDouble() * damping - stiffness.toDouble() * 4)).toFloat() / 2f
    val sineCoefficient = decay / frequency
    Easing { fraction ->
        (1.0 +
                exp((decay * fraction).toDouble()) *
                    (-cos((frequency * fraction).toDouble()) +
                        sineCoefficient * sin((frequency * fraction).toDouble())))
            .toFloat()
    }
}

/**
 * Presentation state of one screen's glass search mode (the Miuix glass demo's behaviour).
 *
 * Search is opened from a glass button in the route's top bar ([TopBar]'s `search` parameter). The top bar fades,
 * shrinks and blurs away while a pill input and a round cancel button spring in over it ([SearchPager] /
 * [SearchBarOverlay]).
 *
 * The query is *controlled*: it stays where the screen already keeps it (a `ViewModel` or a `rememberSaveable`); this
 * class only owns the expand/collapse phase.
 */
@Stable
class SearchPagerState internal constructor() {
    internal var phase by mutableStateOf(SearchPagerPhase.Collapsed)
        private set

    /** Whether the page content belongs in composition: always, except once the overlay has fully settled open. */
    val keepsPageMounted: Boolean
        get() = phase != SearchPagerPhase.Expanded

    val isCollapsed: Boolean
        get() = phase == SearchPagerPhase.Collapsed

    /** Whether the overlay is on screen at all — expanding, expanded or collapsing. */
    val showsOverlay: Boolean
        get() = phase != SearchPagerPhase.Collapsed

    /** Whether the overlay is expanded or on its way there, i.e. the results are actionable. */
    val wantsOverlay: Boolean
        get() = phase == SearchPagerPhase.Expanded || phase == SearchPagerPhase.Expanding

    /** Opens search mode from the top bar's search button. */
    fun expand() {
        if (isCollapsed || phase == SearchPagerPhase.Collapsing) phase = SearchPagerPhase.Expanding
    }

    /** Starts closing search mode, from the cancel button, a Back press or a navigation request. */
    fun collapse() {
        if (wantsOverlay) phase = SearchPagerPhase.Collapsing
    }

    /** Settles the running transition; returns true when the overlay has finished collapsing. */
    internal fun settle(): Boolean =
        when (phase) {
            SearchPagerPhase.Expanding -> {
                phase = SearchPagerPhase.Expanded
                false
            }

            SearchPagerPhase.Collapsing -> {
                phase = SearchPagerPhase.Collapsed
                true
            }

            else -> false
        }
}

internal enum class SearchPagerPhase {
    Expanded,
    Expanding,
    Collapsed,
    Collapsing,
}

@Composable fun rememberSearchPagerState(): SearchPagerState = remember { SearchPagerState() }

/** The top bar's glass search button; opens [SearchPagerState]'s overlay. */
@Composable
fun SearchPagerState.SearchActionButton() {
    AppIconButton(onClick = ::expand, style = AppIconButtonStyle.Glass) {
        AppIcon(
            imageVector = remember { MiuixIcons.Symbol.Search.toImageVector() },
            contentDescription = YumeTxt.Component.Editor.Action.Search,
            tint = AppTheme.scheme.content,
        )
    }
}

/** Bar opacity while search is open; shared with any independently drawn background of the bar. */
@Composable
internal fun rememberSearchBarAlpha(expanded: Boolean): State<Float> {
    val transition = updateTransition(expanded, label = "searchTopBarOpacity")
    return transition.animateFloat(
        transitionSpec = {
            tween(
                150,
                easing =
                    if (targetState) CubicBezierEasing(0f, 0f, 0.67f, 1f) else CubicBezierEasing(0.26f, 0f, 0.6f, 0.2f),
            )
        },
        label = "searchTopBarAlpha",
    ) {
        if (it) 0f else 1f
    }
}

/** The top bar fades, shrinks to 0.9 and blurs while search mode is entered. */
@Composable
internal fun Modifier.searchBarTransition(expanded: Boolean, barAlpha: () -> Float): Modifier {
    val density = LocalDensity.current
    val layerOutsets =
        remember(density) {
            // Fixed halo so the glass shadows and the maximum blur are never clipped during the offscreen fade.
            val outset = SEARCH_SHADOW_OUTSET + with(density) { (SEARCH_TOP_BAR_BLUR_RADIUS * 3f).toDp() }
            LayerOutsets(left = outset, top = outset, right = outset, bottom = outset)
        }
    val transition = updateTransition(expanded, label = "searchTopBar")
    val scale =
        transition.animateFloat(
            transitionSpec = { tween(SEARCH_TRANSITION_MILLIS.toInt(), easing = SearchModeEasing) },
            label = "searchTopBarScale",
        ) {
            if (it) 0.9f else 1f
        }
    val blur =
        transition.animateFloat(
            transitionSpec = { tween(if (targetState) 150 else 120, easing = LinearEasing) },
            label = "searchTopBarBlur",
        ) {
            if (it) SEARCH_TOP_BAR_BLUR_RADIUS else 0f
        }
    return graphicsLayer {
        outsets = layerOutsets
        scaleX = scale.value
        scaleY = scale.value
        alpha = barAlpha()
        renderEffect = if (blur.value > 0.5f) BlurEffect(blur.value, blur.value, TileMode.Decal) else null
    }
}

/** The title containers are revealed again once the exit progress crosses 0.8. */
@Composable
internal fun rememberSearchTitleAlpha(expanded: Boolean, collapsed: Boolean): () -> Float {
    val transition = updateTransition(expanded, label = "searchTitlePhase")
    val progress =
        transition.animateFloat(
            transitionSpec = { tween(SEARCH_TRANSITION_MILLIS.toInt(), easing = SearchModeEasing) },
            label = "searchTitleExitProgress",
        ) {
            if (it) 0f else 1f
        }
    val reveal by remember(expanded, progress) { derivedStateOf { expanded || progress.value > 0.8f } }
    val response = if (collapsed) 0.15f else 0.6f
    val titleAlpha =
        animateFloatAsState(
            targetValue = if (reveal) 1f else 0f,
            animationSpec =
                if (reveal && !expanded) {
                    spring(
                        dampingRatio = 1f,
                        stiffness = (2 * PI / response).let { (it * it).toFloat() },
                        visibilityThreshold = 0.001f,
                    )
                } else {
                    snap()
                },
            label = "searchTitleAlpha",
        )
    return remember(titleAlpha) { { titleAlpha.value } }
}

/**
 * The list an overlay shows, with the two rules every result list needs:
 *
 * - a new query starts the list over — a filtered list whose first match is scrolled out of sight reads as empty, and
 *   the overlay just opened on top of it;
 * - the last row stays clear of the keyboard, on top of whatever the page already reserves.
 *
 * [app/src/screen/log/LogScreen.kt] keeps its own list on purpose: live entries arrive at the head and that screen
 * re-anchors on the newest one instead of jumping to the top.
 */
@Composable
fun SearchPagerState.SearchResults(
    query: String,
    start: Dp,
    end: Dp,
    bottom: Dp,
    modifier: Modifier = Modifier,
    state: LazyListState = rememberLazyListState(),
    content: LazyListScope.() -> Unit,
) {
    val spacing = AppTheme.spacing
    val imeBottomPadding = WindowInsets.ime.asPaddingValues().calculateBottomPadding()

    LaunchedEffect(query) { if (query.isNotBlank()) state.scrollToItem(0) }

    LazyColumn(
        state = state,
        modifier = modifier.fillMaxSize(),
        contentPadding =
            PaddingValues(start = start, end = end, top = spacing.space6, bottom = maxOf(bottom, imeBottomPadding)),
        content = content,
    )
}

/**
 * Search mode that replaces the page with its own results. Callers must keep this composed always (do not `if
 * (!isCollapsed)`) so the enter/exit transition keeps its state.
 *
 * Place this as a **full-window sibling** of the page `Scaffold`. The caller owns the query and filtered results; the
 * field owns selection and IME composition. The overlay chooses the empty state from [query] and [hasResults].
 */
@Composable
fun SearchPagerState.SearchPager(
    label: String,
    query: String,
    onQueryChange: (String) -> Unit,
    hasResults: Boolean,
    defaultResult: @Composable () -> Unit = {},
    emptyResult: @Composable () -> Unit = {},
    result: @Composable () -> Unit,
) {
    SearchOverlay(label = label, query = query, onQueryChange = onQueryChange, coversPage = true) {
        when {
            query.isBlank() -> defaultResult()
            !hasResults -> emptyResult()
            else -> result()
        }
    }
}

/**
 * Search mode for pages that filter their own list in place: only the pill and the cancel button are drawn, the page
 * underneath stays visible and interactive.
 */
@Composable
fun SearchPagerState.SearchBarOverlay(
    label: String,
    query: String,
    onQueryChange: (String) -> Unit,
) {
    SearchOverlay(label = label, query = query, onQueryChange = onQueryChange, coversPage = false) {}
}

@Composable
private fun SearchPagerState.SearchOverlay(
    label: String,
    query: String,
    onQueryChange: (String) -> Unit,
    coversPage: Boolean,
    content: @Composable BoxScope.() -> Unit,
) {
    val expanded = wantsOverlay
    val transition = updateTransition(expanded, label = "searchPager")
    val progress =
        transition.animateFloat(
            transitionSpec = { tween(SEARCH_TRANSITION_MILLIS.toInt(), easing = SearchModeEasing) },
            label = "searchPagerGeometry",
        ) {
            if (it) 1f else 0f
        }
    val cancelAlpha =
        transition.animateFloat(
            transitionSpec = { tween(150, delayMillis = if (targetState) 100 else 0, easing = LinearEasing) },
            label = "searchPagerCancelMaterial",
        ) {
            if (it) 1f else 0f
        }
    val focusRequester = remember { FocusRequester() }
    val focusManager = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current
    val direction = LocalLayoutDirection.current
    val statusBarHeight = WindowInsets.statusBars.getTop(LocalDensity.current)
    val currentOnQueryChange by rememberUpdatedState(onQueryChange)

    fun dismiss() {
        focusManager.clearFocus(force = true)
        keyboard?.hide()
        collapse()
    }

    LaunchedEffect(phase) {
        if (phase == SearchPagerPhase.Expanding || phase == SearchPagerPhase.Collapsing) {
            delay(SEARCH_TRANSITION_MILLIS)
            if (settle()) currentOnQueryChange("")
        }
    }
    LaunchedEffect(expanded) {
        if (expanded) {
            runCatching { focusRequester.requestFocus() }
            keyboard?.show()
        } else if (showsOverlay) {
            focusManager.clearFocus()
            keyboard?.hide()
        }
    }

    BackHandler(enabled = wantsOverlay) { dismiss() }

    // Never early-return before the transition above: remounting would drop its state and the bar "flies".
    if (!showsOverlay) return

    val colors = AppTheme.scheme
    Box(modifier = Modifier.fillMaxSize().zIndex(5f)) {
        if (coversPage) {
            // Swallow every touch around the controls until the exit has finished, scrim included.
            Box(
                modifier =
                    Modifier.matchParentSize()
                        .drawBehind { drawRect(colors.surface, alpha = progress.value) }
                        .clickable(interactionSource = null, indication = null) { keyboard?.hide() }
            )
        }
        Column(modifier = Modifier.fillMaxSize()) {
            Box(
                modifier =
                    Modifier.fillMaxWidth()
                        .graphicsLayer { alpha = progress.value }
                        .background(colors.surface)
                        .windowInsetsPadding(WindowInsets.statusBars)
            ) {
                Box(
                    modifier =
                        Modifier.fillMaxWidth()
                            .padding(horizontal = GlassTopAppBarDefaults.HorizontalPadding, vertical = UiDp.dp4)
                            // The bar's own inset slides in from above the status bar.
                            .graphicsLayer { translationY = -statusBarHeight * (1f - progress.value) }
                ) {
                    SearchField(
                        label = label,
                        query = query,
                        onQueryChange = onQueryChange,
                        enabled = expanded,
                        focusRequester = focusRequester,
                        onDone = { keyboard?.hide() },
                        endSpace = { UiDp.dp54.toPx() * progress.value },
                    )
                    Box(
                        modifier =
                            Modifier.align(Alignment.CenterEnd).graphicsLayer {
                                val fraction = progress.value
                                translationX =
                                    UiDp.dp66.toPx() *
                                        (1f - fraction) *
                                        if (direction == LayoutDirection.Ltr) 1f else -1f
                                scaleX = fraction
                                scaleY = fraction
                                alpha = cancelAlpha.value
                                val blur = SEARCH_TOP_BAR_BLUR_RADIUS * (1f - cancelAlpha.value)
                                renderEffect = if (blur > 0.5f) BlurEffect(blur, blur, TileMode.Decal) else null
                            }
                    ) {
                        AppIconButton(
                            onClick = ::dismiss,
                            enabled = expanded,
                            modifier = Modifier.size(UiDp.dp44).background(colors.raisedSurface, CircleShape),
                        ) {
                            AppIcon(
                                painter = rememberSymbolPainter(MiuixIcons.Symbol.Close1),
                                contentDescription = YumeTxt.Component.Button.Cancel,
                                tint = colors.content,
                                modifier = Modifier.size(UiDp.dp24),
                            )
                        }
                    }
                }
            }
            Box(
                modifier = Modifier.weight(1f).fillMaxWidth().graphicsLayer { alpha = progress.value },
                content = content,
            )
        }
    }
}

@Composable
private fun SearchField(
    label: String,
    query: String,
    onQueryChange: (String) -> Unit,
    enabled: Boolean,
    focusRequester: FocusRequester,
    onDone: () -> Unit,
    endSpace: Density.() -> Float,
) {
    val colors = AppTheme.scheme
    // The caller restores the query. Keep selection and IME composition local to this open search session.
    val fieldState = remember { TextFieldState(initialText = query) }
    val currentQuery by rememberUpdatedState(query)
    val currentOnQueryChange by rememberUpdatedState(onQueryChange)
    LaunchedEffect(query) {
        if (fieldState.text.toString() != query) fieldState.setTextAndPlaceCursorAtEnd(query)
    }
    LaunchedEffect(fieldState) {
        snapshotFlow { fieldState.text.toString() }
            .collect { text ->
                if (text != currentQuery) currentOnQueryChange(text)
            }
    }
    BasicTextField(
        state = fieldState,
        enabled = enabled,
        lineLimits = TextFieldLineLimits.SingleLine,
        textStyle = AppTheme.type.body1.copy(color = colors.content),
        cursorBrush = SolidColor(colors.accent),
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
        onKeyboardAction = { onDone() },
        modifier =
            Modifier.fillMaxWidth()
                .layout { measurable, constraints ->
                    // The pill leaves room for the cancel button as it grows in.
                    val width = (constraints.maxWidth - endSpace().toInt()).coerceAtLeast(0)
                    val placeable = measurable.measure(constraints.copy(minWidth = width, maxWidth = width))
                    layout(constraints.maxWidth, placeable.height) { placeable.placeRelative(0, 0) }
                }
                .height(UiDp.dp44)
                .focusRequester(focusRequester),
        decorator = { field ->
            Row(
                modifier =
                    Modifier.fillMaxSize()
                        .background(colors.raisedSurface, CircleShape)
                        .padding(horizontal = UiDp.dp16),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(UiDp.dp8),
            ) {
                AppIcon(
                    painter = rememberSymbolPainter(MiuixIcons.Symbol.Search),
                    contentDescription = null,
                    modifier = Modifier.size(UiDp.dp24),
                    tint = colors.disabledContent,
                )
                Box(Modifier.weight(1f)) {
                    if (fieldState.text.isEmpty()) {
                        AppText(text = label, color = colors.disabledContent, style = AppTheme.type.body1)
                    }
                    field()
                }
                if (fieldState.text.isNotEmpty()) {
                    AppIconButton(
                        onClick = {
                            fieldState.setTextAndPlaceCursorAtEnd("")
                            focusRequester.requestFocus()
                        },
                        enabled = enabled,
                        modifier = Modifier.size(UiDp.dp24),
                    ) {
                        AppIcon(
                            painter = rememberSymbolPainter(MiuixIcons.Symbol.SearchBoxClear),
                            contentDescription = YumeTxt.Component.Button.Clear,
                            modifier = Modifier.size(UiDp.dp16),
                            tint = colors.disabledContent,
                        )
                    }
                }
            }
        },
    )
}
