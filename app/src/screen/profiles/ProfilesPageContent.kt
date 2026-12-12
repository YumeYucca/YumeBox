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
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.boundsInWindow
import androidx.compose.ui.layout.onGloballyPositioned
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.LocalNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.profile.ProfileAction
import com.github.yumeyucca.yumebox.presentation.profile.ProfileActionsMenu
import com.github.yumeyucca.yumebox.presentation.profile.ProfileCard
import com.github.yumeyucca.yumebox.presentation.shell.BottomBarTrailingAction
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.runtime.api.Profile
import com.github.yumeyucca.yumebox.screen.home.HomeViewModel
import io.github.neoruaa.glasmio.glass.GlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.glassBackdropSource
import io.github.neoruaa.glasmio.glass.rememberGlasmioMenuAnchorState
import io.github.neoruaa.glasmio.glass.render.backdrops.rememberLayerBackdrop
import io.github.neoruaa.glasmio.glass.trackBackdropPosition
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.Plus
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.rememberReorderableLazyListState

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
    val scrollBehavior = rememberAppScrollBehavior()
    val downloadProgress by profilesViewModel.downloadProgress.collectAsState()
    val isBusy = downloadProgress != null
    val addProfile = {
        scope.launch {
            // Let the navigation button finish its pressed interaction before the sheet enters and
            // takes input focus.
            delay(100)
            state.addRequest = AddProfileRequest()
        }
        Unit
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

                // Editing goes straight to the full 编辑配置 page; the old options dialog is gone.
                ProfileAction.Edit -> {
                    navigator.push(Route.ProfileEdit(profile.uuid.toString()))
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
    BottomBarTrailingAction(isActive = isActive, onClick = addProfile) {
        AppIcon(
            imageVector = Lucide.Plus,
            contentDescription = YumeTxt.ProfilesPage.Action.AddProfile,
            modifier = Modifier.size(UiDp.dp24),
        )
    }
    val target = actionsTarget
    val targetProfile = target?.let { current -> profiles.firstOrNull { it.uuid == current.profile.uuid } }
    val showMenu = isActive && targetProfile != null
    LaunchedEffect(target, showMenu) {
        if (!showMenu && actionsTarget === target) actionsTarget = null
    }
    // Record only while the popup needs the page, and never include the popup in its own sample.
    val menuBackdrop = if (showMenu) rememberLayerBackdrop() else null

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
        ) { innerPadding ->
            Box(Modifier.fillMaxSize()) {
                if (profiles.isEmpty()) {
                    EmptyState(
                        scene = EmptyScene.Inbox,
                        title = YumeTxt.ProfilesPage.Empty.NoProfiles,
                        description = YumeTxt.ProfilesPage.Empty.Hint,
                        modifier = Modifier.fillMaxSize(),
                        playIllustration = isActive,
                    )
                } else {
                    ProfilesList(
                        profiles = profiles,
                        mainInnerPadding = mainInnerPadding,
                        innerPadding = innerPadding,
                        scrollBehavior = scrollBehavior,
                        isDownloading = isBusy,
                        onReorderProfiles = profilesViewModel::reorderProfiles,
                        onActionsOpen = openProfileActions,
                    )
                }
                // Sheet composition is hosted here; dual-pane renders overlays in the left-pane
                // root
                // Scaffold.
                ProfilesDialogHost(
                    state = state,
                    profiles = profiles,
                    profilesViewModel = profilesViewModel,
                )
            }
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
    profiles: List<Profile>,
    mainInnerPadding: PaddingValues,
    innerPadding: PaddingValues,
    scrollBehavior: AppScrollBehavior,
    isDownloading: Boolean,
    onReorderProfiles: (Int, Int) -> Unit,
    onActionsOpen: (ProfileActionsTarget) -> Unit,
) {
    val listState = rememberLazyListState()
    val reorderState =
        rememberReorderableLazyListState(listState) { from, to -> onReorderProfiles(from.index, to.index) }
    ScreenLazyColumn(
        lazyListState = listState,
        scrollBehavior = scrollBehavior,
        innerPadding = combinePaddingValues(innerPadding, mainInnerPadding),
        topPadding = UiDp.dp20,
    ) {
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
