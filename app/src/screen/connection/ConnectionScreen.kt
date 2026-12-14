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

@file:Suppress("DuplicatedCode", "FunctionName")

package com.github.yumeyucca.yumebox.screen.connection

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ConnectionInfo
import com.github.yumeyucca.yumebox.feature.meta.presentation.component.ConnectionCard
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.ConnectionState
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.ConnectionTab
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.ConnectionViewModel
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.buildFilteredConnections
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.search.PageSearchLayout
import com.github.yumeyucca.yumebox.presentation.search.PageSearchState
import com.github.yumeyucca.yumebox.presentation.search.SearchAction
import com.github.yumeyucca.yumebox.presentation.search.SearchClearance
import com.github.yumeyucca.yumebox.presentation.search.pageSearchClearance
import com.github.yumeyucca.yumebox.presentation.search.rememberPageSearchState
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.koin.androidx.compose.koinViewModel

/** Tab label, listed in [ConnectionTab] order; the segmented row indexes tabs by ordinal. */
private val ConnectionTab.label: String
    get() =
        when (this) {
            ConnectionTab.ACTIVE -> YumeTxt.Connection.Tab.Active
            ConnectionTab.CLOSED -> YumeTxt.Connection.Tab.Closed
        }

@OptIn(ExperimentalFoundationApi::class)
@Composable
fun ConnectionScreen(navigator: Navigator) {
    val viewModel = koinViewModel<ConnectionViewModel>()
    val screen by viewModel.uiState.collectAsState()
    // Filtering and sorting a long connection list is off-main work; the state flow that used to do this in the view
    // model is gone, so keep the projection off the composition thread here.
    val filteredConnections by
        produceState(
            initialValue = emptyList<ConnectionInfo>(),
            screen.snapshot,
            screen.searchQuery,
            screen.sortBy,
            screen.selectedTab,
        ) {
            value = withContext(Dispatchers.Default) { buildFilteredConnections(screen) }
        }
    val search = rememberPageSearchState()
    val scrollBehavior = rememberAppScrollBehavior()
    val mainListState = rememberLazyListState()

    // Polling runs in the view model scope, so it has to stop with the screen: pushing the detail
    // page disposes this
    // composition while the view model survives, and the loop would otherwise keep querying the
    // core unseen.
    DisposableEffect(viewModel) {
        viewModel.startPolling()
        onDispose {
            viewModel.stopPolling()
            // The query outlives this composition in the activity-scoped view model; clear it so a
            // restored page cannot
            // stay filtered with no visible search UI.
            viewModel.setSearchQuery("")
        }
    }

    fun openConnectionDetail(connection: ConnectionInfo) {
        // Leave search mode before the detail push so its keyboard never races the page transition.
        search.close()
        viewModel.setSearchQuery("")
        ConnectionDetailHolder.setup(info = connection)
        navigator.push(
            Route.ConnectionDetail(
                connectionId = connection.id,
                canInterrupt = screen.selectedTab == ConnectionTab.ACTIVE,
            )
        )
    }

    /*
     * Layering:
     *
     *   Box (full window)
     *   ├─ Scaffold
     *   │    topBar: TopBar with the search action
     *   │    content: connection list, filtered by the page's query
     *   └─ PageSearchLayout                ← docked Glasmio pill while search is open
     *
     * Detail is a real navigation page, so it never competes with the local search state.
     */
    Box(modifier = Modifier.fillMaxSize()) {
        ConnectionListScaffold(
            screen = screen,
            filteredConnections = filteredConnections,
            search = search,
            scrollBehavior = scrollBehavior,
            listState = mainListState,
            onTabSelected = { viewModel.setTab(it) },
            onOpenConnection = { openConnectionDetail(it) },
        )

        search.PageSearchLayout(
            query = screen.searchQuery,
            onQueryChange = viewModel::setSearchQuery,
            placeholder = YumeTxt.Connection.SearchHint,
        )
    }
}

/** The page chrome plus the connection list itself; the query filters the list in place. */
@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun ConnectionListScaffold(
    screen: ConnectionState,
    filteredConnections: List<ConnectionInfo>,
    search: PageSearchState,
    scrollBehavior: AppScrollBehavior,
    listState: LazyListState,
    onTabSelected: (ConnectionTab) -> Unit,
    onOpenConnection: (ConnectionInfo) -> Unit,
) {
    val spacing = AppTheme.spacing
    val tabs = ConnectionTab.entries.map { it.label }
    val selectTab: (Int) -> Unit = { onTabSelected(ConnectionTab.entries[it]) }
    val emptyScene = if (screen.searchQuery.isNotEmpty()) EmptyScene.Search else EmptyScene.Inbox
    val emptyTitle =
        when {
            screen.isLoading -> YumeTxt.Connection.Loading
            screen.searchQuery.isNotEmpty() -> YumeTxt.Connection.NoResults
            else -> YumeTxt.Connection.Empty
        }

    AppScaffold(
        topBar = {
            TopBar(
                title = YumeTxt.Connection.Title,
                scrollBehavior = scrollBehavior,
                actions = { search.SearchAction(YumeTxt.Component.Editor.Action.Search) },
            )
        }
    ) { innerPadding ->
        // The docked search pill follows the keyboard; without the same inset the list's last rows
        // stay behind it.
        val imeBottom = if (search.isActive) WindowInsets.ime.asPaddingValues().calculateBottomPadding() else 0.dp
        if (filteredConnections.isEmpty()) {
            // A lazy item wraps its content. Give the illustration the space left after measuring
            // the tabs instead.
            val systemBottom = rememberStandalonePageMainPadding().calculateBottomPadding()
            val bottom = maxOf(innerPadding.calculateBottomPadding(), systemBottom, imeBottom)
            Column(
                Modifier.fillMaxSize()
                    .padding(horizontal = spacing.screenHorizontal)
                    .padding(
                        top = innerPadding.calculateTopPadding(),
                        bottom = bottom + if (search.isActive) SearchClearance else 0.dp,
                    )
            ) {
                SegmentedTabRow(
                    tabs = tabs,
                    selectedTabIndex = screen.selectedTab.ordinal,
                    onTabSelected = selectTab,
                    modifier = Modifier.padding(vertical = UiDp.dp4),
                )
                EmptyState(
                    scene = emptyScene,
                    title = emptyTitle,
                    modifier = Modifier.weight(1f).wrapContentHeight().verticalScroll(rememberScrollState()),
                    verticalBias = 0f,
                )
            }
            return@AppScaffold
        }
        val combinedInnerPadding = standalonePageInnerPadding(innerPadding)
        ScreenLazyColumn(
            scrollBehavior = scrollBehavior,
            innerPadding = combinedInnerPadding,
            lazyListState = listState,
            contentPadding =
                PaddingValues(
                    start = spacing.screenHorizontal,
                    end = spacing.screenHorizontal,
                    top = combinedInnerPadding.calculateTopPadding(),
                    bottom = combinedInnerPadding.calculateBottomPadding() + spacing.space12 + imeBottom,
                ),
        ) {
            stickySegmentedTabs(
                key = "__connection_tabs__",
                tabs = tabs,
                selectedTabIndex = screen.selectedTab.ordinal,
                onTabSelected = selectTab,
                tabRowPadding = UiDp.dp0,
            )

            connectionItems(filteredConnections, onOpenConnection)

            pageSearchClearance(search.isActive)
        }
    }
}

/** One definition of a connection row's list identity and spacing. */
private fun LazyListScope.connectionItems(
    connections: List<ConnectionInfo>,
    onConnectionClick: (ConnectionInfo) -> Unit,
) {
    items(
        items = connections,
        key = { it.id },
        contentType = { "connection" },
    ) { connection ->
        ConnectionCard(
            connectionInfo = connection,
            onClick = { onConnectionClick(connection) },
            modifier = Modifier.padding(vertical = AppTheme.spacing.space6),
        )
    }
}
