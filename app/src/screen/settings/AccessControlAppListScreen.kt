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

@file:Suppress("FunctionName", "UsePropertyAccessSyntax")

package com.github.yumeyucca.yumebox.screen.settings

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AppGlassContent
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import io.github.neoruaa.glasmio.ui.GlasmioSearchToolbar
import io.github.yumeyucca.lucide.ListFilter
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.Search
import kotlinx.coroutines.delay
import org.koin.androidx.compose.koinViewModel

@Composable
fun AccessControlAppListScreen() {
    val viewModel = koinViewModel<AccessControlViewModel>()
    val uiState by viewModel.uiState.collectAsState()
    val result by viewModel.filteredApps.collectAsState()
    val criteria = uiState.listCriteria
    // Keep one continuous indicator while typing. A slow load counts toward the minimum.
    var refreshing by remember(criteria) { mutableStateOf(true) }
    LaunchedEffect(criteria) {
        delay(500L)
        refreshing = false
    }

    LaunchedEffect(viewModel) { viewModel.refreshSelection() }
    CollectAccessControlErrors(viewModel)

    var filtersVisible by remember { mutableStateOf(false) }
    var filtersSession by remember { mutableIntStateOf(0) }
    var searching by remember { mutableStateOf(false) }
    var searchInput by remember { mutableStateOf(TextFieldValue()) }
    val focus = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current
    val searchFocus = remember { FocusRequester() }
    val searchBarInset by
        animateDpAsState(
            targetValue = if (searching) SearchBarHeight else 0.dp,
            animationSpec = tween(180),
            label = "accessControlSearchBarInset",
        )
    val closeSearch: () -> Unit = {
        focus.clearFocus(force = true)
        keyboard?.hide()
        searching = false
    }
    // Clear the query only after the bar's exit and the inset settle: clearing it together with the
    // flag swaps the whole list back to the unfiltered set underneath the disappearing field.
    LaunchedEffect(searching) {
        // Skip the first composition: there is nothing to clear until a query was typed.
        if (searching || searchInput.text.isEmpty()) return@LaunchedEffect
        delay(SearchBarExitMillis)
        searchInput = TextFieldValue()
        viewModel.onSearchQueryChange("")
    }

    BackHandler(enabled = searching, onBack = closeSearch)

    InstalledAppsPermissionRequest(
        needsPermission = uiState.needsMiuiPermission,
        onGranted = viewModel::onPermissionResult,
    )

    Box(modifier = Modifier.fillMaxSize()) {
        AccessControlAppListScaffold(
            uiState = uiState,
            viewModel = viewModel,
            apps = result.apps,
            refreshing = refreshing || result.criteria != criteria || uiState.isLoading,
            searchBarInset = searchBarInset,
            onSearchClick = {
                if (searching) searchFocus.requestFocus() else searching = true
            },
            onFilterClick = {
                // Leave search first so the sheet never opens over a live query.
                if (searching) closeSearch()
                filtersSession++
                filtersVisible = true
            },
        )

        AnimatedVisibility(
            visible = searching,
            modifier =
                Modifier.align(Alignment.BottomCenter)
                    .imePadding()
                    .navigationBarsPadding()
                    .padding(horizontal = 8.dp, vertical = 12.dp),
            enter = fadeIn(tween(160)) + slideInVertically(tween(160)) { it / 2 },
            exit = fadeOut(tween(120)) + slideOutVertically(tween(120)) { it / 2 },
        ) {
            AccessControlAppListSearchBar(
                query = searchInput,
                onQueryChange = {
                    searchInput = it
                    viewModel.onSearchQueryChange(it.text)
                },
                onCancel = closeSearch,
                focusRequester = searchFocus,
            )
        }
    }

    AccessControlFilterSheet(
        show = filtersVisible,
        session = filtersSession,
        uiState = uiState,
        onDismiss = { filtersVisible = false },
        onSortSelected = viewModel::onSortModeChange,
        onShowSystemAppsChange = viewModel::onShowSystemAppsChange,
        onSelectedFirstChange = viewModel::onSelectedFirstChange,
        onSelectAll = viewModel::selectAll,
        onDeselectAll = viewModel::deselectAll,
        onInvertSelection = viewModel::invertSelection,
        onSelectChinaApps = viewModel::selectChinaAppsInCurrentList,
        onSelectNonChinaApps = viewModel::selectNonChinaAppsInCurrentList,
    )
}

/** The page scaffold: the animated top bar and the loading-or-list body beneath it. */
@Composable
private fun AccessControlAppListScaffold(
    uiState: AccessControlViewModel.UiState,
    viewModel: AccessControlViewModel,
    apps: List<AccessControlViewModel.AppInfo>,
    refreshing: Boolean,
    searchBarInset: Dp,
    onSearchClick: () -> Unit,
    onFilterClick: () -> Unit,
) {
    val scrollBehavior = key(refreshing) { rememberAppScrollBehavior() }
    val startPadding = AppTheme.spacing.screenHorizontal
    val endPadding = AppTheme.spacing.screenHorizontal

    AppScaffold(
        topBar = {
            AccessControlAppListTopBar(
                scrollBehavior = scrollBehavior,
                onSearchClick = onSearchClick,
                onFilterClick = onFilterClick,
            )
        }
    ) { innerPadding ->
        val combinedInnerPadding = standalonePageInnerPadding(innerPadding)

        AnimatedVisibility(
            visibleState = remember { MutableTransitionState(false) }.apply { targetState = refreshing },
            enter = fadeIn(tween(150)),
            exit = fadeOut(tween(200)),
        ) {
            AccessControlAppListLoading(
                topPadding = combinedInnerPadding.calculateTopPadding(),
                bottomPadding = combinedInnerPadding.calculateBottomPadding(),
                startPadding = startPadding,
                endPadding = endPadding,
            )
        }
        if (!refreshing) {
            AnimatedVisibility(
                visibleState = remember { MutableTransitionState(false).apply { targetState = true } },
                enter = fadeIn(ListEnterSpec),
            ) {
                AccessControlAppListContent(
                    scrollBehavior = scrollBehavior,
                    innerPadding = combinedInnerPadding,
                    startPadding = startPadding,
                    endPadding = endPadding,
                    apps = apps,
                    uiState = uiState,
                    viewModel = viewModel,
                    searchBarInset = searchBarInset,
                )
            }
        }
    }
}

/** The top bar: title, the search action and the filter action. */
@Composable
private fun AccessControlAppListTopBar(
    scrollBehavior: AppScrollBehavior,
    onSearchClick: () -> Unit,
    onFilterClick: () -> Unit,
) {
    TopBar(
        title = YumeTxt.AccessControl.AppList.ScreenTitle,
        scrollBehavior = scrollBehavior,
        actions = {
            AppBarIconButton(onClick = onSearchClick) {
                AppIcon(
                    imageVector = Lucide.Search,
                    contentDescription = YumeTxt.Component.Editor.Action.Search,
                )
            }
            AppBarIconButton(onClick = onFilterClick) {
                AppIcon(
                    imageVector = Lucide.ListFilter,
                    contentDescription = YumeTxt.AccessControl.Filter,
                )
            }
        },
    )
}

/** Centered progress indicator filling the page area while the app list is being read. */
@Composable
private fun AccessControlAppListLoading(
    topPadding: Dp,
    bottomPadding: Dp,
    startPadding: Dp,
    endPadding: Dp,
) {
    Column(
        modifier =
            Modifier.fillMaxSize()
                .padding(
                    top = topPadding,
                    start = startPadding,
                    end = endPadding,
                    bottom = bottomPadding,
                ),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        AppProgress(color = AppTheme.scheme.content)
    }
}

private val ListEnterSpec = tween<Float>(360, easing = CubicBezierEasing(0f, 0f, 0.58f, 1f))

@Composable
private fun AccessControlAppListContent(
    scrollBehavior: AppScrollBehavior,
    innerPadding: PaddingValues,
    startPadding: Dp,
    endPadding: Dp,
    apps: List<AccessControlViewModel.AppInfo>,
    uiState: AccessControlViewModel.UiState,
    viewModel: AccessControlViewModel,
    searchBarInset: Dp,
) {
    val spacing = AppTheme.spacing
    if (apps.isEmpty() && uiState.searchQuery.isNotBlank()) {
        val keyboard = WindowInsets.ime.asPaddingValues().calculateBottomPadding()
        EmptyState(
            scene = EmptyScene.Search,
            title = YumeTxt.AccessControl.Search.Empty,
            description = uiState.searchQuery,
            modifier =
                Modifier.fillMaxSize()
                    .padding(
                        top = innerPadding.calculateTopPadding(),
                        bottom = maxOf(innerPadding.calculateBottomPadding(), keyboard) + searchBarInset,
                        start = startPadding,
                        end = endPadding,
                    ),
            verticalBias = 0f,
        )
        return
    }

    ScreenLazyColumn(
        scrollBehavior = scrollBehavior,
        innerPadding = innerPadding,
        contentPadding =
            PaddingValues(
                top = innerPadding.calculateTopPadding() + spacing.space6,
                bottom = innerPadding.calculateBottomPadding() + searchBarInset,
                start = startPadding,
                end = endPadding,
            ),
    ) {
        accessControlAppItems(apps, uiState, viewModel)
    }
}

/** The Glasmio search pill docked above the navigation bar; the list underneath filters live. */
@Composable
private fun AccessControlAppListSearchBar(
    query: TextFieldValue,
    onQueryChange: (TextFieldValue) -> Unit,
    onCancel: () -> Unit,
    focusRequester: FocusRequester,
) {
    val focus = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current

    // The route body owns the only page backdrop; sampling it from inside would blur its own ancestors.
    AppGlassContent {
        GlasmioSearchToolbar(
            query = query,
            onQueryChange = onQueryChange,
            onSearch = {
                focus.clearFocus(force = true)
                keyboard?.hide()
            },
            onCancel = onCancel,
            cancelLabel = YumeTxt.Component.Button.Cancel,
            placeholder = YumeTxt.AccessControl.Search.Placeholder,
            focusRequester = focusRequester,
            modifier = Modifier.fillMaxWidth(),
        )
    }
}

/** The toolbar's 48dp pill plus the caller's vertical padding, reserved at the list's end. */
private val SearchBarHeight = 72.dp

/** Exit fade/slide (120 ms) outlasted by the inset (180 ms); the query clears after both settle. */
private const val SearchBarExitMillis = 180L
