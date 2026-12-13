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

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppProgress
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.FormSheetEntry
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.input.AppTextFieldRowIcon
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.ProfileImportType
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioTextField
import io.github.yumeyucca.lucide.Eye
import io.github.yumeyucca.lucide.EyeOff
import io.github.yumeyucca.lucide.Images
import io.github.yumeyucca.lucide.KeyRound
import io.github.yumeyucca.lucide.Lucide

/** The mask is a [VisualTransformation] because [GlasmioTextField] takes no other masking hook. */
@Composable
@Suppress("DEPRECATION")
internal fun ProfileFormContent(
    selectedImportType: ProfileImportType,
    form: ProfileAddFormState,
    hasCameraPermission: Boolean,
    showCameraPreview: Boolean,
    onShowKey: () -> Unit,
    actions: ProfileAddSheetActions,
) {
    val input = YumeTxt.ProfilesPage.Input
    val types = YumeTxt.ProfilesPage.Type
    val local = selectedImportType == ProfileImportType.LocalFile
    var showKey by remember { mutableStateOf(form.ageSecretKey.value.text.isNotEmpty()) }
    Column(
        modifier = Modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(UiDp.dp12),
    ) {
        ImportTypeRow(types.Title, selectedImportType, ProfileImportType.entries, actions.selectType) {
            when (it) {
                ProfileImportType.Url -> types.Subscription
                ProfileImportType.LocalFile -> types.LocalFile
                ProfileImportType.Qr -> types.QrScan
            }
        }
        if (selectedImportType == ProfileImportType.Qr) {
            FormSheetSection(types.QrScan) {
                QrScannerContent(
                    hasCameraPermission = hasCameraPermission,
                    showCameraPreview = showCameraPreview,
                    onSelectQrImage = actions.selectQrImage,
                    onQrScanned = actions.qrScanned,
                )
            }
            return@Column
        }

        FormSheetSection(input.ProfileName) {
            GlasmioTextField(
                value = form.name.value,
                onValueChange = actions.changeName,
                placeholder = input.Optional,
                keyboardOptions = KeyboardOptions(imeAction = if (local) ImeAction.Done else ImeAction.Next),
                trailing = {
                    AppTextFieldRowIcon(
                        icon = Lucide.KeyRound,
                        contentDescription = input.AgeSecretKey,
                        tint =
                            if (showKey || form.ageSecretKey.value.text.isNotEmpty()) GlasmioTheme.colors.accent
                            else GlasmioTheme.colors.secondaryContent,
                        onClick = {
                            showKey = !showKey
                            if (showKey) onShowKey()
                        },
                    )
                },
            )
        }
        if (local) {
            FormSheetSection(types.LocalFile) {
                GlasmioListRow(
                    title = input.SelectFile,
                    detail = profileFileSizeText(form.fileSize.value).takeIf { it.isNotBlank() },
                    onClick = actions.pickFile,
                )
            }
        } else {
            FormSheetSection(input.SubscriptionUrl) {
                GlasmioTextField(
                    value = form.url.value,
                    onValueChange = actions.changeUrl,
                    placeholder = input.Required,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Done),
                )
            }
        }
        AnimatedVisibility(
            visible = showKey,
            enter = expandVertically(tween(300), expandFrom = Alignment.Top) + fadeIn(tween(220)),
            exit = shrinkVertically(tween(260), shrinkTowards = Alignment.Top) + fadeOut(tween(180)),
        ) {
            var visible by remember { mutableStateOf(false) }
            val mask = remember { PasswordVisualTransformation() }
            FormSheetSection(input.AgeSecretKey) {
                GlasmioTextField(
                    value = form.ageSecretKey.value,
                    onValueChange = actions.changeAgeSecretKey,
                    placeholder = input.Optional,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                    visualTransformation = if (visible) VisualTransformation.None else mask,
                    trailing = {
                        AppTextFieldRowIcon(
                            icon = if (visible) Lucide.EyeOff else Lucide.Eye,
                            contentDescription = input.AgeSecretKey,
                            onClick = { visible = !visible },
                        )
                    },
                )
            }
        }
    }
}

@Composable
private fun QrScannerContent(
    hasCameraPermission: Boolean,
    showCameraPreview: Boolean,
    onSelectQrImage: () -> Unit,
    onQrScanned: (String) -> Unit,
) {
    Column(
        modifier = Modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(UiDp.dp16),
    ) {
        Column(
            modifier =
                Modifier.fillMaxWidth()
                    .height(UiDp.dp200)
                    .clip(RoundedCornerShape(UiDp.dp12))
                    .background(AppTheme.scheme.surfaceVariant),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center,
        ) {
            if (showCameraPreview) {
                key("qr_scanner_stable") { StableQrScanner(onScanned = onQrScanned) }
            } else if (!hasCameraPermission) {
                AppText(YumeTxt.ProfilesPage.QrScanner.NeedPermission)
            } else {
                AppProgress(color = AppTheme.scheme.content)
            }
        }

        FormSheetEntry(YumeTxt.ProfilesPage.QrScanner.SelectFromAlbum, Lucide.Images, onSelectQrImage)
    }
}
