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

package com.github.yumeyucca.yumebox.screen.profiles

import androidx.compose.animation.core.EaseInOut
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.scrollable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.boundsInWindow
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.unit.Dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.feature.override.presentation.screen.OverrideListMenu
import com.github.yumeyucca.yumebox.feature.override.presentation.screen.OverrideListMenuState
import com.github.yumeyucca.yumebox.feature.override.presentation.viewmodel.OverrideConfigViewModel
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.LocalMainRouteArgs
import com.github.yumeyucca.yumebox.presentation.navigation.LocalNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.profile.ProfileAction
import com.github.yumeyucca.yumebox.presentation.profile.ProfileActionsMenu
import com.github.yumeyucca.yumebox.presentation.profile.ProfileCard
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.runtime.api.Profile
import com.github.yumeyucca.yumebox.screen.home.HomeViewModel
import com.github.yumeyucca.yumebox.screen.navigation.ProfileOverrides
import io.github.neoruaa.glasmio.glass.GlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.glassBackdropSource
import io.github.neoruaa.glasmio.glass.rememberGlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.trackBackdropPosition
import io.github.yumeyucca.lucide.BadgePlus
import io.github.yumeyucca.lucide.Lucide
import kotlin.math.roundToInt
import kotlinx.coroutines.launch
import org.koin.androidx.compose.koinViewModel
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.rememberReorderableLazyListState

internal enum class ConfigTab { Subscription, Overrides }

private const val ConfigTabsKey = "__config_tabs_slot__"

/** Height of the tab row, including the surface band's vertical padding. */
internal val ConfigTabRowHeight: Dp = UiDp.dp40 + AppTheme.spacing.space12 + UiDp.dp4

/**
 * Only the space for the tab row travels with each pager page. The row itself lives outside the pager, like the proxy
 * page's category row, so a tab switch slides the content alone instead of dragging a second copy of the row in.
 */
internal fun LazyListScope.configTabsSlot() {
    item(key = ConfigTabsKey) { Spacer(Modifier.height(ConfigTabRowHeight)) }
}

@Composable
private fun ConfigTabRow(
    selected: ConfigTab,
    onSelect: (ConfigTab) -> Unit,
    listState: LazyListState?,
    scrollBehavior: AppScrollBehavior,
    padding: PaddingValues,
) {
    val direction = LocalLayoutDirection.current
    val scroll =
        if (listState == null) Modifier
        else Modifier.appPageScroll(scrollBehavior, listState)
            .scrollable(state = listState, orientation = Orientation.Vertical, reverseDirection = true)
    Layout(
        modifier = Modifier.padding(
            start = padding.calculateStartPadding(direction),
            end = padding.calculateEndPadding(direction),
        ),
        content = {
            SegmentedTabRow(
                tabs = listOf(YumeTxt.ProfilesPage.SettingsDialog.SectionSubscription, YumeTxt.Override.Title),
                selectedTabIndex = selected.ordinal,
                onTabSelected = { onSelect(ConfigTab.entries[it]) },
                tabHeight = UiDp.dp40,
                modifier = Modifier.background(AppTheme.scheme.surface)
                    .then(scroll)
                    .padding(horizontal = AppTheme.spacing.screenHorizontal)
                    .padding(top = AppTheme.spacing.space12, bottom = UiDp.dp4),
            )
        },
    ) { measurables, constraints ->
        val row = measurables.single().measure(constraints.copy(minHeight = 0))
        layout(row.width, constraints.maxHeight) {
            if (listState == null) {
                row.placeRelative(0, padding.calculateTopPadding().roundToPx())
            } else {
                val info = listState.layoutInfo
                val slot = info.visibleItemsInfo.firstOrNull()
                if (slot?.key == ConfigTabsKey) {
                    val y = slot.offset - info.viewportStartOffset + scrollBehavior.overscrollOffset.roundToInt()
                    row.placeRelative(0, y)
                }
            }
        }
    }
}

/** Which card's actions menu is on screen, and the badge it morphs out of. */
private class ProfileActionsTarget(
    val profile: Profile,
    val anchor: GlasmioMenuAnchorState,
    val cardBounds: Rect,
)

@Composable
internal fun ProfilesPageContent(
    mainInnerPadding: PaddingValues,
    isActive: Boolean,
    profiles: List<Profile>,
    state: ProfilesDialogState,
    profilesViewModel: ProfilesViewModel,
    homeViewModel: HomeViewModel,
    isRunning: Boolean,
) {
    val scope = rememberCoroutineScope()
    val navigator = LocalNavigator.current
    var tab by LocalMainRouteArgs.current.configTab
    val subscriptionsList = rememberLazyListState()
    val overridesList = rememberLazyListState()
    val subscriptionsScroll = rememberAppScrollBehavior()
    val overridesScroll = rememberAppScrollBehavior()
    val scrollBehavior = if (tab == ConfigTab.Subscription) subscriptionsScroll else overridesScroll
    val pager = rememberPagerState(initialPage = tab.ordinal) { ConfigTab.entries.size }
    val overrides = koinViewModel<OverrideConfigViewModel>()
    val overrideMenu = remember(tab, isActive) { OverrideListMenuState() }
    LaunchedEffect(tab) {
        pager.animateScrollToPage(tab.ordinal, animationSpec = tween(300, easing = EaseInOut))
    }
    val downloadProgress by profilesViewModel.downloadProgress.collectAsState()
    val isBusy = downloadProgress != null
    val addProfile: () -> Unit = {
        if (!state.showAdd && profilesViewModel.downloadProgress.value == null) {
            state.openAdd(section = tab)
        }
    }
    // List actions are ignored while an import or update is in flight. Read live at click time, not
    // captured, so a click that lands after the download finished still goes through.
    val ifIdle: (() -> Unit) -> Unit = { action -> if (profilesViewModel.downloadProgress.value == null) action() }
    // The menu lives at the page root: its layers are page-sized and the card sits in a clipping
    // list.
    var actionsTarget by remember { mutableStateOf<ProfileActionsTarget?>(null) }

    fun onProfileAction(profile: Profile, action: ProfileAction) {
        ifIdle {
            when (action) {
                ProfileAction.Toggle -> {
                    scope.launch {
                        if (profile.active && isRunning) homeViewModel.stopProxy()
                        profilesViewModel.setProfileActive(profile.uuid, !profile.active)
                    }
                }

                // Editing is a sheet on this page; the full 编辑配置 page and its options dialog are both gone.
                ProfileAction.Edit -> {
                    state.openEdit(profile)
                }

                ProfileAction.OverrideSettings -> {
                    navigator.push(Route.ProfileOverride(profile.uuid.toString()))
                }

                // The view model owns the in-flight window: it raises download
                // progress before its first IPC and clears it when the import ends.
                ProfileAction.Update -> {
                    profilesViewModel.updateProfile(profile.uuid)
                }

                ProfileAction.Delete -> {
                    state.deleteTarget = profile
                    state.showDelete = true
                }
            }
        }
    }

    val openProfileActions: (ProfileActionsTarget) -> Unit = { target ->
        ifIdle {
            if (isActive && actionsTarget == null) actionsTarget = target
        }
    }

    // Adding a profile is the page's own command, so it lives in the navigation bar's trailing slot
    // instead of the top bar's action area. Sorting is drag-and-drop on the list itself.
    val activeList = when (tab) {
        ConfigTab.Subscription -> subscriptionsList.takeIf { profiles.isNotEmpty() }
        ConfigTab.Overrides -> overridesList
    }
    BottomBarTrailingAction(
        isActive = isActive,
        scrollSurface = activeList,
        onClick = addProfile,
        icon = Lucide.BadgePlus,
        contentDescription = YumeTxt.ProfilesPage.Action.AddProfile,
    )
    val target = actionsTarget
    val targetProfile = target?.let { current -> profiles.firstOrNull { it.uuid == current.profile.uuid } }
    val showMenu = isActive && tab == ConfigTab.Subscription && targetProfile != null
    LaunchedEffect(target, showMenu) {
        if (!showMenu && actionsTarget === target) actionsTarget = null
    }
    // Record only while the popup needs the page, and never include the popup in its own sample.
    val menuBackdrop = if (showMenu) rememberLayerBackdrop() else null
    val menuOverlay: (@Composable BoxScope.() -> Unit)? =
        if (tab == ConfigTab.Overrides && isActive) {
            { OverrideListMenu(overrideMenu) }
        } else null

    Box(Modifier.fillMaxSize()) {
        AppScaffold(
            modifier =
                if (menuBackdrop != null) {
                    Modifier.glassBackdropSource(menuBackdrop).trackBackdropPosition(menuBackdrop)
                } else Modifier,
            topBar = {
                TopBar(
                    title = YumeTxt.ProfilesPage.Title,
                    scrollBehavior = scrollBehavior,
                )
            },
            pageOverlay = menuOverlay,
        ) { innerPadding ->
            val padding = combinePaddingValues(innerPadding, mainInnerPadding)
            Box(Modifier.fillMaxSize()) {
                HorizontalPager(
                    state = pager,
                    modifier = Modifier.fillMaxSize(),
                    userScrollEnabled = false,
                ) { page ->
                    if (page == ConfigTab.Overrides.ordinal) {
                        ProfileOverrides(
                            listState = overridesList,
                            navigator = navigator,
                            innerPadding = padding,
                            scrollBehavior = overridesScroll,
                            menu = overrideMenu,
                            overrideConfigViewModel = overrides,
                            header = { configTabsSlot() },
                        )
                    } else if (profiles.isEmpty()) {
                        EmptyState(
                            scene = EmptyScene.Inbox,
                            title = YumeTxt.ProfilesPage.Empty.NoProfiles,
                            description = YumeTxt.ProfilesPage.Empty.Hint,
                            modifier = Modifier.fillMaxSize().padding(padding).padding(top = ConfigTabRowHeight),
                            playIllustration = isActive && tab == ConfigTab.Subscription,
                        )
                    } else {
                        ProfilesList(
                            listState = subscriptionsList,
                            profiles = profiles,
                            innerPadding = padding,
                            scrollBehavior = subscriptionsScroll,
                            isDownloading = isBusy,
                            onReorderProfiles = profilesViewModel::reorderProfiles,
                            onActionsOpen = openProfileActions,
                        )
                    }
                }
                ConfigTabRow(
                    selected = tab,
                    onSelect = { tab = it },
                    listState = activeList,
                    scrollBehavior = scrollBehavior,
                    padding = padding,
                )
            }
            ProfilesDialogHost(
                state = state,
                profiles = profiles,
                profilesViewModel = profilesViewModel,
                homeViewModel = homeViewModel,
                overrides = overrides,
                onAdded = { tab = it },
            )
        }
        if (target != null && targetProfile != null && menuBackdrop != null) {
            key(target) {
                ProfileActionsMenu(
                    anchor = target.anchor,
                    cardBounds = target.cardBounds,
                    backdrop = menuBackdrop,
                    profile = targetProfile,
                    isDownloading = isBusy,
                    onClosed = { action ->
                        if (actionsTarget === target) {
                            actionsTarget = null
                            if (action != null) onProfileAction(targetProfile, action)
                        }
                    },
                )
            }
        }
    }
}

@Composable
private fun ProfilesList(
    listState: LazyListState,
    profiles: List<Profile>,
    innerPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
    isDownloading: Boolean,
    onReorderProfiles: (Int, Int) -> Unit,
    onActionsOpen: (ProfileActionsTarget) -> Unit,
) {
    val reorderState =
        rememberReorderableLazyListState(listState) { from, to -> onReorderProfiles(from.index, to.index) }
    ScreenLazyColumn(
        lazyListState = listState,
        scrollBehavior = scrollBehavior,
        innerPadding = innerPadding,
        contentPadding = innerPadding,
    ) {
        configTabsSlot()
        items(items = profiles, key = { it.uuid.toString() }) { profile ->
            val actionsAnchor = rememberGlasmioMenuAnchorState()
            var card by remember { mutableStateOf<LayoutCoordinates?>(null) }
            ReorderableItem(reorderState, key = profile.uuid.toString()) { _ ->
                ProfileCard(
                    profile = profile,
                    isDownloading = isDownloading,
                    actionsAnchor = actionsAnchor,
                    onActionsClick = {
                        val bounds = card?.takeIf { it.isAttached }?.boundsInWindow()
                        if (bounds != null && !bounds.isEmpty) {
                            onActionsOpen(ProfileActionsTarget(profile, actionsAnchor, bounds))
                        }
                    },
                    modifier = Modifier.longPressDraggableHandle().onGloballyPositioned { card = it },
                )
            }
        }
    }
}
