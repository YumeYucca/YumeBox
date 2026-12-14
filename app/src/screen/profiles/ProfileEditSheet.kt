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

import android.content.Context
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.core.model.LanguageScope
import com.github.yumeyucca.yumebox.core.util.formatDateTime
import com.github.yumeyucca.yumebox.core.util.writeTextAtomically
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import com.github.yumeyucca.yumebox.presentation.input.AppTextFieldRowIcon
import com.github.yumeyucca.yumebox.presentation.navigation.ConfigPreviewRequest
import com.github.yumeyucca.yumebox.presentation.navigation.ConfigPreviewSlot
import com.github.yumeyucca.yumebox.presentation.navigation.LocalConfigPreviewSlot
import com.github.yumeyucca.yumebox.presentation.navigation.LocalNavigator
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.presentation.navigation.Route
import com.github.yumeyucca.yumebox.presentation.util.readDisplaySize
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.runtime.api.Profile
import com.github.yumeyucca.yumebox.runtime.service.util.sendProfileChanged
import com.github.yumeyucca.yumebox.screen.home.HomeViewModel
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioSwitch
import io.github.neoruaa.glasmio.ui.GlasmioTextField
import io.github.yumeyucca.lucide.Eye
import io.github.yumeyucca.lucide.EyeOff
import io.github.yumeyucca.lucide.Lucide
import io.github.yumeyucca.lucide.SquarePen
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * "编辑配置" as a bottom sheet: the same captured-field rows the add-subscription sheet uses, over the profile's
 * config-file facts.
 *
 * [session] is the open counter owned by [ProfilesDialogState]: every open hands the draft a new key so reopening a
 * profile cannot resurrect edits from the previous visit.
 */
@Composable
internal fun ProfileEditSheet(
    show: Boolean,
    profile: Profile?,
    session: Int,
    profilesViewModel: ProfilesViewModel,
    homeViewModel: HomeViewModel,
    onDismiss: () -> Unit,
    onDismissFinished: () -> Unit = {},
) {
    if (profile == null) return

    val context = LocalContext.current
    val navigator = LocalNavigator.current
    val configPreviewSlot = LocalConfigPreviewSlot.current
    val scope = rememberCoroutineScope()
    val homeState = homeViewModel.uiState.collectAsState()
    val isRunning by remember(homeState) { derivedStateOf { homeState.value.isRunning } }
    val draft = rememberProfileEditDraft(profileId = profile.uuid.toString(), profile = profile, session = session)
    val pickConfigFile = rememberProfileEditFilePicker(context = context, draft = draft)
    val updatedAtText = remember(profile.updatedAt) { formatUpdatedAt(profile.updatedAt) }

    val setProfileActive: (Boolean) -> Unit = { active ->
        scope.launch {
            if (!active && profile.active && isRunning) homeViewModel.stopProxy()
            profilesViewModel.setProfileActive(profile.uuid, active)
        }
    }
    val save: () -> Unit = {
        saveProfileEdits(draft, profile, profilesViewModel)
        onDismiss()
    }
    val openConfig: () -> Unit = {
        onDismiss()
        openProfileConfigInEditor(profile, context, scope, configPreviewSlot, navigator)
    }

    PagerFormSheet(
        show = show,
        title = YumeTxt.ProfilesPage.SettingsDialog.EditProfile,
        onDismiss = onDismiss,
        onConfirm = save,
        onDismissFinished = onDismissFinished,
        busy = draft.isSaving,
        partiallyExpanded = true,
        endActions = {
            GlasmioIconButton(onClick = openConfig, enabled = !draft.isSaving) {
                AppIcon(
                    Lucide.SquarePen,
                    YumeTxt.ProfilesPage.SettingsDialog.OpenConfig,
                    tint = GlasmioTheme.colors.content,
                )
            }
        },
    ) {
        FormSheetSection(YumeTxt.ProfilesPage.SettingsDialog.ProfileStatus) {
            GlasmioListRow(
                title = YumeTxt.ProfilesPage.SettingsDialog.ProfileEnabled,
                trailing = {
                    GlasmioSwitch(
                        checked = profile.active,
                        onCheckedChange = setProfileActive,
                    )
                },
                showDisclosure = false,
            )
        }
        FormSheetSection(YumeTxt.ProfilesPage.Input.ProfileName) {
            GlasmioTextField(
                value = draft.name,
                onValueChange = draft::onNameChange,
            )
        }
        when (profile.type) {
            Profile.Type.Url -> {
                FormSheetSection(YumeTxt.ProfilesPage.Input.SubscriptionUrl) {
                    GlasmioTextField(
                        value = draft.source,
                        onValueChange = draft::onSourceChange,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                    )
                }
            }

            Profile.Type.File -> {
                FormSheetSection(YumeTxt.ProfilesPage.Type.LocalFile) {
                    GlasmioListRow(
                        title = YumeTxt.ProfilesPage.Input.SelectFile,
                        detail = draft.fileRowSizeText.takeIf { it.isNotBlank() },
                        onClick = pickConfigFile,
                    )
                }
            }

            // External profiles carry their own source: no URL row, no file picker.
            Profile.Type.External -> Unit
        }
        FormSheetSection(YumeTxt.ProfilesPage.SettingsDialog.AgeSection) {
            ProfileAgeSecretField(draft)
        }
        FormSheetSection(YumeTxt.ProfilesPage.SettingsDialog.ConfigFile) {
            GlasmioListRow(
                title = YumeTxt.ProfilesPage.SettingsDialog.UpdatedAt,
                detail = updatedAtText,
            )
            GlasmioListRow(
                title = YumeTxt.ProfilesPage.SettingsDialog.ConfigFileSize,
                detail = draft.configFileSizeText,
            )
        }
    }
}

/**
 * The age-secret row; [draft] holds the key and whether it is revealed. The mask is a [VisualTransformation] because
 * [GlasmioTextField] takes no other masking hook.
 */
@Composable
@Suppress("DEPRECATION")
private fun ProfileAgeSecretField(draft: ProfileEditDraft) {
    var visible by remember { mutableStateOf(false) }
    val mask = remember { PasswordVisualTransformation() }
    GlasmioTextField(
        value = draft.ageSecretKey,
        onValueChange = draft::onAgeSecretKeyChange,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
        visualTransformation = if (visible) VisualTransformation.None else mask,
        trailing = {
            AppTextFieldRowIcon(
                icon = if (visible) Lucide.EyeOff else Lucide.Eye,
                contentDescription = YumeTxt.ProfilesPage.Input.AgeSecretKey,
                tint = if (visible) GlasmioTheme.colors.accent else GlasmioTheme.colors.secondaryContent,
                onClick = { visible = !visible },
            )
        },
    )
}

/**
 * The edit sheet's config-file picker: a picked YAML becomes [draft]'s replacement source, an unsupported file is
 * toasted instead.
 */
@Composable
private fun rememberProfileEditFilePicker(
    context: Context,
    draft: ProfileEditDraft,
): () -> Unit =
    rememberProfileConfigFilePicker(
        context = context,
        onFileSelected = { uri, _ -> draft.setReplacementFile(uri, readDisplaySize(context, uri)) },
        onUnsupportedFile = { context.toast(YumeTxt.ProfilesPage.Validation.YamlOnly) },
    )

/** Opens the profile's config file in the editor. */
private fun openProfileConfigInEditor(
    profile: Profile,
    context: Context,
    scope: CoroutineScope,
    configPreviewSlot: ConfigPreviewSlot,
    navigator: Navigator,
) {
    // The config file lives on disk: read it off the main thread, then hand it to the editor.
    val configFile = importedConfigFile(profile)
    scope.launch {
        val content =
            withContext(Dispatchers.IO) {
                    readProfileConfigFile(
                        targetFile = configFile,
                        missingMessage =
                            YumeTxt.ProfilesPage.SettingsDialog.ConfigMissing.format(configFile.absolutePath),
                    )
                }
                .getOrElse { error ->
                    context.toast(error.message.orEmpty())
                    return@launch
                }
        val previewId =
            configPreviewSlot.put(
                ConfigPreviewRequest(
                    title = profile.name,
                    content = content,
                    language = LanguageScope.Yaml,
                    onSave = { updatedContent ->
                        try {
                            withContext(Dispatchers.IO) { configFile.writeTextAtomically(updatedContent) }
                            context.sendProfileChanged(profile.uuid, affectsRuntime = profile.active)
                        } catch (error: CancellationException) {
                            throw error
                        } catch (error: Exception) {
                            throw IllegalStateException(
                                error.message ?: YumeTxt.ProfilesPage.SettingsDialog.SaveFailed,
                                error,
                            )
                        }
                    },
                )
            )
        navigator.push(Route.OverrideConfigPreview(previewId))
    }
}

/**
 * Hands [draft]'s edits for [profile] to [profilesViewModel].
 *
 * The view model owns the write order (picked file, then row patch, then re-import) and its own error reporting, so
 * this only decides what changed: a picked file always re-imports, because re-picking the same document still has to
 * replace `config.yaml` with its current bytes.
 */
private fun saveProfileEdits(
    draft: ProfileEditDraft,
    profile: Profile,
    profilesViewModel: ProfilesViewModel,
) {
    if (draft.isSaving) return
    draft.beginSave()
    val replacement = draft.replacementFile
    val patch = draft.patchFor(profile)
    if (patch != null || replacement != null) {
        profilesViewModel.applyProfileEdits(
            uuid = profile.uuid,
            patch = patch,
            pickedConfigFile = replacement?.uri,
            reimport = replacement != null || (patch != null && patch.source != profile.source),
        )
    }
    draft.endSave()
}

private fun formatUpdatedAt(timestamp: Long): String =
    if (timestamp <= 0L) "—" else formatDateTime(timestamp, "yyyy-MM-dd HH:mm")
