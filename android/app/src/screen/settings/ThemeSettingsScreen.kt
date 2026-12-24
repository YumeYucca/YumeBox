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

package com.github.yumeyucca.yumebox.screen.settings

import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ThemeMode
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.AppScaffold
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsBehavior
import com.github.yumeyucca.yumebox.presentation.component.AppSettingsItem
import com.github.yumeyucca.yumebox.presentation.component.AppSlider
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.PreferenceEnumItem
import com.github.yumeyucca.yumebox.presentation.component.SectionSummary
import com.github.yumeyucca.yumebox.presentation.component.StandalonePageList
import com.github.yumeyucca.yumebox.presentation.component.Title
import com.github.yumeyucca.yumebox.presentation.component.TopBar
import com.github.yumeyucca.yumebox.presentation.component.rememberAppScrollBehavior
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.label
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.screen.settings.component.ThemeColorPickerItem
import org.koin.androidx.compose.koinViewModel

@Composable
fun ThemeSettingsScreen() {
    val scrollBehavior = rememberAppScrollBehavior()
    val viewModel = koinViewModel<AppSettingsViewModel>()
    val themeMode by viewModel.themeMode.state.collectAsState()
    val themeSeedColorArgb by viewModel.themeSeedColorArgb.state.collectAsState()
    val smoothCorners by viewModel.smoothCornerEnabled.state.collectAsState()
    val blurEnabled by viewModel.blurEnabled.state.collectAsState()
    val reduceTransparency by viewModel.reduceTransparency.state.collectAsState()
    val liquidGlass by viewModel.liquidGlassEnabled.state.collectAsState()
    val effectAvailable = blurEnabled && !reduceTransparency

    AppScaffold(
        topBar = {
            TopBar(
                title = YumeTxt.AppSettings.Interface.ThemeSettingsTitle,
                scrollBehavior = scrollBehavior,
            )
        }
    ) { innerPadding ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
        ) {
            item {
                Title(YumeTxt.AppSettings.Section.Theme, topPadding = UiDp.dp0)
                AppCard {
                    PreferenceEnumItem(
                        title = YumeTxt.AppSettings.Interface.ThemeModeTitle,
                        currentValue = themeMode,
                        values = ThemeMode.entries,
                        onValueChange = viewModel::onThemeModeChange,
                        label = { mode -> mode.label },
                    )
                    ThemeColorPickerItem(
                        themeSeedColorArgb = themeSeedColorArgb,
                        onThemeSeedColorChange = viewModel::onThemeSeedColorChange,
                    )
                }
                SectionSummary(YumeTxt.AppSettings.Appearance.ThemeSummary)
            }
            item {
                Title(YumeTxt.AppSettings.Interface.EffectsTitle)
                AppCard {
                    AppSettingsItem(
                        title = YumeTxt.AppSettings.Interface.SmoothCornerTitle,
                        behavior =
                            AppSettingsBehavior.Toggle(
                                checked = smoothCorners,
                                onCheckedChange = viewModel::onSmoothCornerEnabledChange,
                            ),
                    )
                    AppSettingsItem(
                        title = YumeTxt.AppSettings.Interface.BlurTitle,
                        behavior =
                            AppSettingsBehavior.Toggle(
                                checked = blurEnabled,
                                onCheckedChange = viewModel::onBlurEnabledChange,
                            ),
                    )
                    AppSettingsItem(
                        title = YumeTxt.AppSettings.Interface.ReduceTransparencyTitle,
                        behavior =
                            AppSettingsBehavior.Toggle(
                                checked = reduceTransparency,
                                onCheckedChange = viewModel::onReduceTransparencyChange,
                            ),
                    )
                    AppSettingsItem(
                        title = YumeTxt.AppSettings.Interface.LiquidGlassTitle,
                        behavior =
                            AppSettingsBehavior.Toggle(
                                checked = liquidGlass,
                                onCheckedChange = viewModel::onLiquidGlassEnabledChange,
                            ),
                        enabled = effectAvailable,
                    )
                }
                SectionSummary(YumeTxt.AppSettings.Interface.EffectsSummary)
            }
            item { AppNavigationSettingsSection(viewModel) }
        }
    }
}

@Composable
private fun AppNavigationSettingsSection(viewModel: AppSettingsViewModel) {
    val context = LocalContext.current
    val predictiveBackEnabled by viewModel.predictiveBackEnabled.state.collectAsState()
    val predictiveBackMaxProgress by viewModel.predictiveBackMaxProgress.state.collectAsState()

    Title(YumeTxt.AppSettings.Section.Navigation)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.AppSettings.Interface.PredictiveBackTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = predictiveBackEnabled,
                    onCheckedChange = { enabled ->
                        viewModel.onPredictiveBackEnabledChange(enabled)
                        context.toast(YumeTxt.AppSettings.Interface.PredictiveBackRestartSummary)
                    },
                ),
        )
        PredictiveBackProgressPreferenceItem(
            progress = predictiveBackMaxProgress,
            onApply = viewModel::onPredictiveBackMaxProgressChange,
        )
    }
    SectionSummary(YumeTxt.AppSettings.Appearance.NavigationSummary)
}

@Composable
private fun PredictiveBackProgressPreferenceItem(
    progress: Float,
    onApply: (Float) -> Unit,
) {
    var localProgress by remember(progress) { mutableFloatStateOf(progress) }

    AppSettingsItem(
        title = YumeTxt.AppSettings.Interface.PredictiveBackProgressTitle,
        endActions = {
            AppText(
                text = "${localProgress.toInt()}%",
                color = AppTheme.scheme.tertiaryContent,
            )
        },
        bottomAction = {
            AppSlider(
                value = localProgress,
                onValueChange = { localProgress = it },
                onValueChangeFinished = { onApply(localProgress) },
                valueRange = 1f..100f,
                magnetThreshold = 0.01f,
                hapticFeedback = true,
            )
        },
    )
}
