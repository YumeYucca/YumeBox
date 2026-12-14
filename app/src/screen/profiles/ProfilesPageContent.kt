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

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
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
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.lifecycle.compose.LifecycleResumeEffect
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
import com.github.yumeyucca.yumebox.runtime.api.Profile
import com.github.yumeyucca.yumebox.screen.home.HomeViewModel
import com.github.yumeyucca.yumebox.screen.navigation.ProfileOverrides
import io.github.neoruaa.glasmio.glass.GlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.render.backdrops.layerBackdrop
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.trackBackdropPosition
import io.github.yumeyucca.lucide.BadgePlus
import io.github.yumeyucca.lucide.Lucide
import java.util.UUID
import kotlinx.coroutines.launch
import org.koin.androidx.compose.koinViewModel
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.rememberReorderableLazyListState

internal enum class ConfigTab {
    Subscription,
    Overrides,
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
    val uiState by profilesViewModel.uiState.collectAsState()
    val navigator = LocalNavigator.current
    var tab by LocalMainRouteArgs.current.configTab
    val subscriptionsList = rememberLazyListState()
    val overridesList = rememberLazyListState()
    val activeList = if (tab == ConfigTab.Subscription) subscriptionsList else overridesList
    val scrollBehavior = rememberListHeaderScrollBehavior(activeList)
    val overrides = koinViewModel<OverrideConfigViewModel>()
    // Refresh on return from another screen, independently of pager composition and sheet
    // dismissal.
    LifecycleResumeEffect(overrides) {
        overrides.refresh()
        onPauseOrDispose {}
    }
    val overrideMenu = remember(tab, isActive) { OverrideListMenuState() }
    val updatingProfiles = uiState.updatingProfiles
    val addProfile: () -> Unit = {
        if (!state.showAdd && uiState.downloadProgress == null) {
            state.openAdd(section = tab)
        }
    }
    // The menu lives at the page root: its layers are page-sized and the card sits in a clipping
    // list.
    var actionsTarget by remember { mutableStateOf<ProfileActionsTarget?>(null) }

    fun onProfileAction(profile: Profile, action: ProfileAction) {
        if (profile.uuid in updatingProfiles) return
        when (action) {
            ProfileAction.Toggle -> {
                scope.launch {
                    if (profile.active && isRunning) homeViewModel.stopProxy()
                    profilesViewModel.setProfileActive(profile.uuid, !profile.active)
                }
            }
            ProfileAction.Edit -> state.openEdit(profile)
            ProfileAction.OverrideSettings -> navigator.push(Route.ProfileOverride(profile.uuid.toString()))
            ProfileAction.Update -> profilesViewModel.updateProfile(profile.uuid)
            ProfileAction.Delete -> {
                state.deleteTarget = profile
                state.showDelete = true
            }
        }
    }

    val openProfileActions: (ProfileActionsTarget) -> Unit = { target ->
        if (isActive && actionsTarget == null && target.profile.uuid !in updatingProfiles) {
            actionsTarget = target
        }
    }

    // Adding a profile is the page's own command, so it lives in the navigation bar's trailing slot
    // instead of the top bar's action area. Sorting is drag-and-drop on the list itself.
    BottomBarTrailingAction(
        isActive = isActive,
        scrollSurface = activeList,
        onClick = addProfile,
        icon = Lucide.BadgePlus,
        contentDescription = YumeTxt.ProfilesPage.Action.AddProfile,
    )
    val target = actionsTarget
    val targetProfile = target?.let { current ->
        profiles.firstOrNull { it.uuid == current.profile.uuid }
    }
    val showMenu = isActive && tab == ConfigTab.Subscription && targetProfile != null
    LaunchedEffect(target, showMenu) {
        if (!showMenu && actionsTarget === target) actionsTarget = null
    }
    // Record only while the popup needs the page, and never include the popup in its own sample.
    val showOverrideMenu = isActive && tab == ConfigTab.Overrides && overrideMenu.isOpen
    val menuBackdrop = if (showMenu || showOverrideMenu) rememberLayerBackdrop() else null

    Box(Modifier.fillMaxSize()) {
        AppScaffold(
            modifier =
                if (menuBackdrop != null) {
                    Modifier.layerBackdrop(menuBackdrop, reuseContent = true).trackBackdropPosition(menuBackdrop)
                } else Modifier,
            topBar = {
                TopBar(
                    title = YumeTxt.ProfilesPage.Title,
                    scrollBehavior = scrollBehavior,
                )
            },
        ) { innerPadding ->
            val padding =
                combinePaddingValues(
                    scrollBehavior.expandedListPadding(innerPadding),
                    mainInnerPadding,
                )
            val direction = LocalLayoutDirection.current
            ScrollingTabPager(
                tabs =
                    listOf(
                        YumeTxt.ProfilesPage.SettingsDialog.SectionSubscription,
                        YumeTxt.Override.Title,
                    ),
                selected = tab.ordinal,
                onSelect = { tab = ConfigTab.entries[it] },
                scrollBehavior = scrollBehavior,
                contentPadding = padding,
                tabModifier =
                    Modifier.padding(
                        start = padding.calculateStartPadding(direction),
                        end = padding.calculateEndPadding(direction),
                    ),
            ) { page ->
                if (page == ConfigTab.Overrides.ordinal) {
                    ProfileOverrides(
                        listState = overridesList,
                        navigator = navigator,
                        innerPadding = padding,
                        scrollBehavior = scrollBehavior,
                        menu = overrideMenu,
                        overrideConfigViewModel = overrides,
                        header = { item(key = ConfigTab.Overrides) { ScrollingTabSlot() } },
                    )
                } else {
                    ProfilesList(
                        listState = subscriptionsList,
                        profiles = profiles,
                        innerPadding = padding,
                        scrollBehavior = scrollBehavior,
                        playIllustration = isActive && tab == ConfigTab.Subscription,
                        updatingProfiles = updatingProfiles,
                        onReorderProfiles = profilesViewModel::reorderProfiles,
                        onActionsOpen = openProfileActions,
                    )
                }
            }
            ProfilesDialogHost(
                state = state,
                profiles = profiles,
                profilesViewModel = profilesViewModel,
                homeViewModel = homeViewModel,
                overrides = overrides,
                onProfileAdded = { tab = ConfigTab.Subscription },
                onOverrideAdded = { id ->
                    val index = overrides.uiState.value.userConfigs.indexOfLast { it.id == id }
                    if (index >= 0) {
                        // The tab slot and section heading precede the imported cards.
                        val row = if (index == 0) 0 else index + 2
                        val layout = overridesList.layoutInfo
                        val bottom = layout.viewportEndOffset - layout.afterContentPadding
                        val visible =
                            layout.visibleItemsInfo.any {
                                it.key == id && it.offset >= 0 && it.offset + it.size <= bottom
                            }
                        if (tab != ConfigTab.Overrides) {
                            overridesList.requestScrollToItem(row)
                        } else if (!visible) {
                            scope.launch { overridesList.animateScrollToItem(row) }
                        }
                    }
                    tab = ConfigTab.Overrides
                },
            )
        }
        if (showOverrideMenu && menuBackdrop != null) {
            OverrideListMenu(overrideMenu, menuBackdrop)
        } else if (target != null && targetProfile != null && menuBackdrop != null) {
            key(target) {
                ProfileActionsMenu(
                    anchor = target.anchor,
                    cardBounds = target.cardBounds,
                    backdrop = menuBackdrop,
                    profile = targetProfile,
                    isDownloading = targetProfile.uuid in updatingProfiles,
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
    playIllustration: Boolean,
    updatingProfiles: Set<UUID>,
    onReorderProfiles: (UUID, UUID) -> Unit,
    onActionsOpen: (ProfileActionsTarget) -> Unit,
) {
    val reorderState =
        rememberReorderableLazyListState(listState) { from, to ->
            val source = (from.key as? String)?.let { runCatching { UUID.fromString(it) }.getOrNull() }
            val destination = (to.key as? String)?.let { runCatching { UUID.fromString(it) }.getOrNull() }
            if (source != null && destination != null) onReorderProfiles(source, destination)
        }
    ScreenLazyColumn(
        lazyListState = listState,
        scrollBehavior = scrollBehavior,
        innerPadding = innerPadding,
        contentPadding = innerPadding,
    ) {
        item(key = ConfigTab.Subscription) { ScrollingTabSlot() }
        if (profiles.isEmpty()) {
            item {
                EmptyState(
                    scene = EmptyScene.Inbox,
                    title = YumeTxt.ProfilesPage.Empty.NoProfiles,
                    description = YumeTxt.ProfilesPage.Empty.Hint,
                    modifier = Modifier.fillParentMaxHeight(.8f),
                    playIllustration = playIllustration,
                )
            }
        }
        items(items = profiles, key = { it.uuid.toString() }) { profile ->
            ReorderableItem(reorderState, key = profile.uuid.toString()) { _ ->
                ProfileCard(
                    profile = profile,
                    isDownloading = profile.uuid in updatingProfiles,
                    animateWave = playIllustration,
                    onActionsClick = { anchor, bounds ->
                        onActionsOpen(ProfileActionsTarget(profile, anchor, bounds))
                    },
                    modifier = Modifier.longPressDraggableHandle(),
                )
            }
        }
    }
}
