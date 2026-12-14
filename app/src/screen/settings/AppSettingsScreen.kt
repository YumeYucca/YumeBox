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

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.os.PowerManager
import android.provider.Settings
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.core.net.toUri
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.ThemeMode
import com.github.yumeyucca.yumebox.core.util.SubscriptionUserAgentDefaults
import com.github.yumeyucca.yumebox.data.model.AppLanguage
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.theme.label
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.runtime.api.startActivitySafely
import com.github.yumeyucca.yumebox.screen.settings.component.ThemeColorPickerItem
import com.github.yumeyucca.yumebox.update.AppUpdateChannel
import org.koin.androidx.compose.koinViewModel

@Composable
fun AppSettingsScreen(navigator: Navigator) {
    val scrollBehavior = rememberAppScrollBehavior()
    val viewModel = koinViewModel<AppSettingsViewModel>()

    AppScaffold(topBar = { TopBar(title = YumeTxt.AppSettings.Title, scrollBehavior = scrollBehavior) }) { innerPadding
        ->
        StandalonePageList(
            scrollBehavior = scrollBehavior,
            scaffoldPadding = innerPadding,
        ) {
            item { AppBehaviorSettingsSection(viewModel) }
            item { AppThemeModeSettingsSection(viewModel) }
            item {
                AppNotificationSettingsSection(
                    onOpenNotificationSettings = { navigator.push(Route.NotificationSettings) }
                )
            }
            item { AppInterfaceSettingsSection(viewModel) }
            item { AppNavigationSettingsSection(viewModel) }
            item { AppPrivacySettingsSection(viewModel) }
            item { AppServiceSettingsSection(viewModel) }
            item { AppNetworkSettingsSection(viewModel) }
        }
    }
}

@Composable
private fun AppBehaviorSettingsSection(viewModel: AppSettingsViewModel) {
    val uiState = viewModel.uiState.collectAsState()
    val section by remember(uiState) { derivedStateOf { uiState.value.behavior } }

    Title(YumeTxt.AppSettings.Section.Behavior)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.AppSettings.Behavior.AutoStartTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = section.automaticRestart,
                    onCheckedChange = viewModel::onAutomaticRestartChange,
                ),
        )
        AppSettingsItem(
            title = YumeTxt.AppSettings.Behavior.AutoUpdateOnStartTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = section.autoUpdateCurrentProfileOnStart,
                    onCheckedChange = viewModel::onAutoUpdateCurrentProfileOnStartChange,
                ),
        )
    }
    SectionSummary(YumeTxt.AppSettings.Appearance.BehaviorSummary)
}

@Composable
private fun AppThemeModeSettingsSection(viewModel: AppSettingsViewModel) {
    val uiState = viewModel.uiState.collectAsState()
    val section by remember(uiState) { derivedStateOf { uiState.value.interfaceSection } }

    Title(YumeTxt.AppSettings.Interface.ThemeModeTitle)
    AppCard {
        PreferenceEnumItem(
            title = YumeTxt.AppSettings.Interface.ThemeModeTitle,
            currentValue = section.themeMode,
            values = ThemeMode.entries,
            onValueChange = viewModel::onThemeModeChange,
            label = { mode -> mode.label },
        )
        ThemeColorPickerItem(
            themeSeedColorArgb = section.themeSeedColorArgb,
            onThemeSeedColorChange = viewModel::onThemeSeedColorChange,
        )
    }
    SectionSummary(YumeTxt.AppSettings.Appearance.ThemeSummary)
}

@Composable
private fun AppNotificationSettingsSection(onOpenNotificationSettings: () -> Unit) {
    Title(YumeTxt.AppSettings.Notification.Title)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.AppSettings.Notification.ContentSection,
            behavior = AppSettingsBehavior.Navigate(onOpenNotificationSettings),
        )
    }
}

@Composable
private fun AppInterfaceSettingsSection(viewModel: AppSettingsViewModel) {
    val uiState = viewModel.uiState.collectAsState()
    val section by remember(uiState) { derivedStateOf { uiState.value.interfaceSection } }

    Title(YumeTxt.AppSettings.Section.Interface)
    AppCard {
        PreferenceEnumItem(
            title = YumeTxt.AppSettings.Interface.LanguageTitle,
            currentValue = section.appLanguage,
            values = AppLanguage.entries,
            onValueChange = viewModel::onAppLanguageChange,
            label = { language ->
                when (language) {
                    AppLanguage.System -> YumeTxt.AppSettings.Interface.LanguageSystem
                    AppLanguage.Zh -> YumeTxt.AppSettings.Interface.LanguageChinese
                    AppLanguage.ZhHant -> YumeTxt.AppSettings.Interface.LanguageChineseTraditional
                    AppLanguage.En -> YumeTxt.AppSettings.Interface.LanguageEnglish
                    AppLanguage.Ja -> YumeTxt.AppSettings.Interface.LanguageJapanese
                    AppLanguage.Ru -> YumeTxt.AppSettings.Interface.LanguageRussian
                }
            },
        )
        AppSettingsItem(
            title = YumeTxt.AppSettings.Interface.LiquidGlassTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = section.liquidGlassEnabled,
                    onCheckedChange = viewModel::onLiquidGlassEnabledChange,
                ),
        )
        PageScalePreferenceItem(
            pageScale = section.pageScale,
            onApply = viewModel::onPageScaleChange,
        )
    }
    SectionSummary(YumeTxt.AppSettings.Appearance.InterfaceSummary)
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
private fun AppPrivacySettingsSection(viewModel: AppSettingsViewModel) {
    val uiState = viewModel.uiState.collectAsState()
    val section by remember(uiState) { derivedStateOf { uiState.value.privacy } }

    Title(YumeTxt.AppSettings.Section.Privacy)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.AppSettings.Privacy.HideFromRecentsTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = section.excludeFromRecents,
                    onCheckedChange = viewModel::onExcludeFromRecentsChange,
                ),
        )
    }
    SectionSummary(YumeTxt.AppSettings.Appearance.PrivacySummary)
}

@Composable
private fun AppServiceSettingsSection(viewModel: AppSettingsViewModel) {
    val context = LocalContext.current

    Title(YumeTxt.AppSettings.Section.Service)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.AppSettings.ServiceSection.BatteryOptimizationTitle,
            behavior =
                AppSettingsBehavior.Navigate {
                    if (isBatteryOptimizationIgnored(context)) {
                        context.toast(YumeTxt.AppSettings.ServiceSection.BatteryOptimizationAlreadyDisabled)
                    } else {
                        context.startActivitySafely(
                            Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS).apply {
                                data = "package:${context.packageName}".toUri()
                            }
                        )
                    }
                },
        )
    }
    SectionSummary(YumeTxt.AppSettings.Appearance.ServiceSummary)
}

@Composable
private fun AppNetworkSettingsSection(viewModel: AppSettingsViewModel) {
    val uiState = viewModel.uiState.collectAsState()
    val section by remember(uiState) { derivedStateOf { uiState.value.network } }

    Title(YumeTxt.AppSettings.Section.Network)
    AppCard {
        AppSettingsItem(
            title = YumeTxt.AppSettings.Network.AutoCheckUpdateTitle,
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = section.autoCheckUpdate,
                    onCheckedChange = viewModel::onAutoCheckUpdateChange,
                ),
        )
        PreferenceEnumItem(
            title = YumeTxt.AppSettings.Network.UpdateChannelTitle,
            currentValue = section.updateChannel,
            values = AppUpdateChannel.entries,
            onValueChange = viewModel::onUpdateChannelChange,
            label = { channel ->
                when (channel) {
                    AppUpdateChannel.Release -> YumeTxt.AppSettings.Network.UpdateChannelRelease
                    AppUpdateChannel.Nightly -> YumeTxt.AppSettings.Network.UpdateChannelNightly
                }
            },
        )
    }
    Spacer(Modifier.height(UiDp.dp12))
    AppCard {
        CustomUserAgentPreferenceItem(
            customUserAgent = section.customUserAgent,
            onConfirm = viewModel::applyCustomUserAgent,
        )
    }
    SectionSummary(YumeTxt.AppSettings.Appearance.NetworkSummary)
}

@SuppressLint("BatteryLife")
private fun isBatteryOptimizationIgnored(context: Context): Boolean {
    val powerManager = context.getSystemService(PowerManager::class.java) ?: return false
    return powerManager.isIgnoringBatteryOptimizations(context.packageName)
}

@Composable
private fun PageScalePreferenceItem(
    pageScale: Float,
    onApply: (Float) -> Unit,
) {
    var pageScaleLocal by remember(pageScale) { mutableFloatStateOf(pageScale) }
    var showPageScaleDialog by remember { mutableStateOf(false) }

    AppSettingsItem(
        title = YumeTxt.AppSettings.Interface.PageScaleTitle,
        endActions = {
            AppText(
                text = "${(pageScaleLocal * 100).toInt()}%",
                color = AppTheme.scheme.tertiaryContent,
            )
        },
        behavior = AppSettingsBehavior.Navigate { showPageScaleDialog = true },
        holdDownState = showPageScaleDialog,
        bottomAction = {
            AppSlider(
                value = pageScaleLocal,
                onValueChange = { pageScaleLocal = it },
                onValueChangeFinished = { onApply(pageScaleLocal) },
                valueRange = 0.8f..1.2f,
                magnetThreshold = 0.01f,
                hapticFeedback = true,
            )
        },
    )

    PageScaleDialog(
        show = showPageScaleDialog,
        pageScale = pageScaleLocal,
        onApply = { scale ->
            pageScaleLocal = scale
            onApply(scale)
        },
        onDismissRequest = { showPageScaleDialog = false },
    )
}

@Composable
private fun PageScaleDialog(
    show: Boolean,
    pageScale: Float,
    onApply: (Float) -> Unit,
    onDismissRequest: () -> Unit,
) {
    var scaleText by remember(show, pageScale) { mutableStateOf((pageScale * 100).toInt().toString()) }

    AppTextFieldDialog(
        show = show,
        title = YumeTxt.AppSettings.Interface.PageScaleTitle,
        value = scaleText,
        onValueChange = { value ->
            if (value.isEmpty() || value.all(Char::isDigit)) {
                scaleText = value
            }
        },
        onDismissRequest = onDismissRequest,
        onConfirm = {
            val percent = (scaleText.toFloatOrNull() ?: (pageScale * 100)).coerceIn(80f, 120f)
            onApply(percent / 100f)
            onDismissRequest()
        },
        summary = YumeTxt.AppSettings.Interface.PageScaleDialogSummary,
        singleLine = true,
        trailingIcon = {
            AppText(
                text = "%",
                modifier = Modifier.padding(horizontal = UiDp.dp16),
                color = AppTheme.scheme.tertiaryContent,
            )
        },
    )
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

@Composable
private fun CustomUserAgentPreferenceItem(
    customUserAgent: String,
    onConfirm: (String) -> Unit,
) {
    val focusManager = LocalFocusManager.current
    var showEditDialog by remember { mutableStateOf(false) }
    var draft by remember { mutableStateOf(customUserAgent) }
    val effectiveUserAgent = customUserAgent.ifBlank { SubscriptionUserAgentDefaults.DEFAULT }

    fun applyDraft() {
        onConfirm(draft)
        focusManager.clearFocus()
        showEditDialog = false
    }

    AppSettingsItem(
        title = YumeTxt.AppSettings.Network.UserAgentTitle,
        behavior =
            AppSettingsBehavior.Navigate {
                draft = effectiveUserAgent
                showEditDialog = true
            },
        holdDownState = showEditDialog,
    )

    AppTextFieldDialog(
        show = showEditDialog,
        title = YumeTxt.AppSettings.EditDialog.UserAgentTitle,
        value = draft,
        onValueChange = { draft = it },
        onDismissRequest = {
            showEditDialog = false
            focusManager.clearFocus()
        },
        onConfirm = ::applyDraft,
        singleLine = true,
        onImeAction = ::applyDraft,
    )
}
