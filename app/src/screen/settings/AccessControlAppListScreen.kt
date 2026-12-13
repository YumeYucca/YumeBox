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

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.search.PageSearchLayout
import com.github.yumeyucca.yumebox.presentation.search.PageSearchState
import com.github.yumeyucca.yumebox.presentation.search.SearchAction
import com.github.yumeyucca.yumebox.presentation.search.SearchClearance
import com.github.yumeyucca.yumebox.presentation.search.rememberPageSearchState
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import io.github.yumeyucca.lucide.ListFilter
import io.github.yumeyucca.lucide.Lucide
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
    val search = rememberPageSearchState()
    val searchClearance = if (search.isActive) SearchClearance else UiDp.dp0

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
            searchClearance = searchClearance,
            search = search,
            onFilterClick = {
                // Leave search first so the sheet never opens over a live query.
                if (search.isActive) {
                    search.close()
                    viewModel.onSearchQueryChange("")
                }
                filtersSession++
                filtersVisible = true
            },
        )

        search.PageSearchLayout(
            query = uiState.searchQuery,
            onQueryChange = viewModel::onSearchQueryChange,
            placeholder = YumeTxt.AccessControl.Search.Placeholder,
        )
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
    searchClearance: Dp,
    search: PageSearchState,
    onFilterClick: () -> Unit,
) {
    val scrollBehavior = key(refreshing) { rememberAppScrollBehavior() }
    val startPadding = AppTheme.spacing.screenHorizontal
    val endPadding = AppTheme.spacing.screenHorizontal

    AppScaffold(
        topBar = {
            AccessControlAppListTopBar(
                scrollBehavior = scrollBehavior,
                search = search,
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
                    searchClearance = searchClearance,
                )
            }
        }
    }
}

/** The top bar: title, the search action and the filter action. */
@Composable
private fun AccessControlAppListTopBar(
    scrollBehavior: AppScrollBehavior,
    search: PageSearchState,
    onFilterClick: () -> Unit,
) {
    TopBar(
        title = YumeTxt.AccessControl.AppList.ScreenTitle,
        scrollBehavior = scrollBehavior,
        actions = {
            search.SearchAction(YumeTxt.Component.Editor.Action.Search)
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
    searchClearance: Dp,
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
                        bottom = maxOf(innerPadding.calculateBottomPadding(), keyboard) + searchClearance,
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
                bottom = innerPadding.calculateBottomPadding() + searchClearance,
                start = startPadding,
                end = endPadding,
            ),
    ) {
        accessControlAppItems(apps, uiState, viewModel)
    }
}
