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

package com.github.yumeyucca.yumebox.feature.meta.presentation.screen

import android.widget.Toast
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.feature.meta.presentation.util.*
import com.github.yumeyucca.yumebox.feature.meta.presentation.viewmodel.CustomRoutingViewModel
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.Edit
import com.github.yumeyucca.yumebox.presentation.util.toast
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch
import org.koin.androidx.compose.koinViewModel

@Composable
fun CustomRoutingScreen(
    onNavigateBack: () -> Unit,
    onOpenYamlEditor: (title: String, content: String, onSave: suspend (String) -> Unit) -> Unit,
) {
    val viewModel: CustomRoutingViewModel = koinViewModel()
    val uiState by viewModel.uiState.collectAsState()
    val presetSelection = uiState.presetSelection
    val templateRoundTripSafe = uiState.roundTripSafe
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    // One edited draft instead of four parallel lists: each card slices its own set from it.
    val selectionState = remember { mutableStateOf(defaultOverridePresetTemplateSelection()) }
    var selection by selectionState
    // Derived, so no toggle path can forget to raise it and none can leave it stuck raised.
    val isDirty by remember(presetSelection) { derivedStateOf { selection != presetSelection } }
    var isSaving by remember { mutableStateOf(false) }
    val scrollBehavior = rememberAppScrollBehavior()

    fun persistSelection(onSaved: () -> Unit) {
        if (isSaving) return
        scope.launch {
            isSaving = true
            viewModel
                .savePresetSelection(selection)
                .onSuccess { onSaved() }
                .onFailure { error ->
                    // Leaving the screen cancels the save; that is not a save failure.
                    if (error is CancellationException) throw error
                    context.toast(error.message ?: YumeTxt.Override.Save.Failed, Toast.LENGTH_LONG)
                }
            isSaving = false
        }
    }

    // The saved preset is the baseline: a new one (save, external reload) resets the draft.
    LaunchedEffect(presetSelection) { selection = presetSelection }

    /**
     * The single "leave with the right draft" policy: run [then] as is when clean, drop edits the YAML cannot carry
     * when a manual edit made the preset unrepresentable, otherwise persist first.
     */
    fun saveThen(then: () -> Unit) {
        if (isSaving) return
        when {
            !isDirty -> then()
            !templateRoundTripSafe -> {
                selection = presetSelection
                context.toast(YumeTxt.MetaFeature.CustomRouting.ManualYamlPresetDiscarded)
                then()
            }
            else -> persistSelection(then)
        }
    }

    BackHandler(enabled = !isSaving) { saveThen(onNavigateBack) }

    AppScaffold(
        topBar = {
            TopBar(
                title = YumeTxt.MetaFeature.CustomRouting.Title,
                scrollBehavior = scrollBehavior,
                actions = {
                    AppIconButton(
                        enabled = !isSaving,
                        onClick = {
                            saveThen {
                                onOpenYamlEditor(
                                    YumeTxt.MetaFeature.CustomRouting.EditYaml,
                                    uiState.content,
                                ) { updatedContent ->
                                    viewModel.saveCustomRoutingYaml(updatedContent).getOrThrow()
                                }
                            }
                        },
                    ) {
                        AppIcon(
                            imageVector = Yume.Edit,
                            contentDescription = YumeTxt.MetaFeature.CustomRouting.EditYaml,
                        )
                    }
                },
            )
        }
    ) { paddingValues ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = paddingValues,
        ) {
            items(switchCardSpecs, key = { spec -> spec.key }) { spec ->
                val checkedSet by remember(spec) { derivedStateOf { spec.checkedSet(selectionState.value) } }
                SwitchCard(
                    spec = spec,
                    checkedSet = checkedSet,
                    onToggle = { item, checked ->
                        selectionState.value = spec.toggleUnchecked(selectionState.value, item, checked)
                    },
                )
            }
        }
    }
}

/**
 * One card of the routing editor: its title, its items, and the slice of the edited preset those items toggle.
 *
 * The toggle is a pure `(draft, item, checked) -> draft` function, so all five cards are one list and one loop instead
 * of five near-identical [RoutingSwitchCard] call sites.
 */
@Immutable
private class SwitchCardSpec<T>(
    val key: String,
    val title: () -> String,
    val items: List<T>,
    val iconUrl: (T) -> String?,
    val label: (T) -> String,
    val checkedSet: (OverridePresetTemplateSelection) -> Set<T>,
    val toggle: (OverridePresetTemplateSelection, T, Boolean) -> OverridePresetTemplateSelection,
) {
    @Suppress("UNCHECKED_CAST")
    fun toggleUnchecked(
        draft: OverridePresetTemplateSelection,
        item: Any?,
        checked: Boolean,
    ): OverridePresetTemplateSelection = toggle(draft, item as T, checked)
}

/**
 * The cards in display order.
 *
 * Titles and labels are lambdas: [YumeTxt] values are getters over the active locale, so reading them while building
 * this list would freeze whichever language happened to be active then.
 */
private val switchCardSpecs: List<SwitchCardSpec<*>> =
    listOf(
        SwitchCardSpec(
            key = "group-type",
            title = { YumeTxt.MetaFeature.CustomRouting.GroupTypeTitle },
            items = OfficialMrsHealthCheckGroupType.entries,
            iconUrl = OfficialMrsHealthCheckGroupType::icon,
            label = { type -> type.label() },
            checkedSet = { draft -> draft.healthCheckGroups },
            toggle = { draft, type, checked ->
                draft.copy(healthCheckGroups = draft.healthCheckGroups.withToggled(type, checked))
            },
        ),
        SwitchCardSpec(
            key = "urltest-regions",
            title = { YumeTxt.MetaFeature.CustomRouting.UrlTestRegionGroupTitle },
            items = orderedRegions,
            iconUrl = OverridePresetRegion::icon,
            label = { region -> region.label() },
            checkedSet = { draft -> draft.urlTestRegions },
            toggle = { draft, region, checked ->
                draft.copy(urlTestRegions = draft.urlTestRegions.withToggled(region, checked))
            },
        ),
        SwitchCardSpec(
            key = "fallback-regions",
            title = { YumeTxt.MetaFeature.CustomRouting.FallbackRegionGroupTitle },
            items = orderedRegions,
            iconUrl = OverridePresetRegion::icon,
            label = { region -> region.label() },
            checkedSet = { draft -> draft.fallbackRegions },
            toggle = { draft, region, checked ->
                draft.copy(fallbackRegions = draft.fallbackRegions.withToggled(region, checked))
            },
        ),
        // Base and service routing split the item list, not the selection: both cards edit the same
        // `enabledItems` set, so the partition stays disjoint and complete.
        SwitchCardSpec(
            key = "base-items",
            title = { YumeTxt.Override.Draft.BasicRouting },
            items = orderedBaseItems,
            iconUrl = OverridePresetItem::icon,
            label = { item -> item.label() },
            checkedSet = { draft -> draft.enabledItems },
            toggle = { draft, item, checked ->
                draft.copy(enabledItems = draft.enabledItems.withToggled(item, checked))
            },
        ),
        SwitchCardSpec(
            key = "service-items",
            title = { YumeTxt.Override.Draft.ServiceRouting },
            items = orderedServiceItems,
            iconUrl = OverridePresetItem::icon,
            label = { item -> item.label() },
            checkedSet = { draft -> draft.enabledItems },
            toggle = { draft, item, checked ->
                draft.copy(enabledItems = draft.enabledItems.withToggled(item, checked))
            },
        ),
    )

@Composable
private fun <T> SwitchCard(
    spec: SwitchCardSpec<T>,
    checkedSet: Set<*>,
    onToggle: (T, Boolean) -> Unit,
) {
    RoutingSwitchCard(
        title = spec.title(),
        items = spec.items,
        iconUrl = spec.iconUrl,
        itemTitle = spec.label,
        isChecked = { item -> item in checkedSet },
        onCheckedChange = onToggle,
    )
}

private fun <T> Set<T>.withToggled(item: T, checked: Boolean): Set<T> = if (checked) this + item else this - item
