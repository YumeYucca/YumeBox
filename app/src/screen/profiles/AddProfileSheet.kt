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

import android.Manifest
import android.content.pm.PackageManager
import android.net.Uri
import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.core.content.ContextCompat
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.feature.override.presentation.viewmodel.OverrideConfigViewModel
import com.github.yumeyucca.yumebox.presentation.util.*
import com.github.yumeyucca.yumebox.presentation.util.toast
import com.github.yumeyucca.yumebox.runtime.api.Profile
import io.github.neoruaa.glasmio.ui.GlasmioSheetValue
import io.github.neoruaa.glasmio.ui.rememberGlasmioSheetState
import java.util.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

@Composable
internal fun AddProfileSheet(
    show: Boolean,
    section: ConfigTab,
    overrides: OverrideConfigViewModel,
    onOverrideAdded: (String) -> Unit,
    onDismissFinished: () -> Unit,
    form: ProfileAddFormState,
    onDismiss: () -> Unit,
    onAddProfile:
        (
            name: String,
            source: String,
            type: Profile.Type,
            interval: Long,
            fileUri: Uri?,
            ageSecretKey: String,
        ) -> Unit,
    downloadProgress: DownloadProgress?,
    onDownloadComplete: () -> Unit,
) {
    val pager = key(form.session) { rememberPagerState(initialPage = section.ordinal) { ConfigTab.entries.size } }
    val overrideForm = form.overrideForm
    val canHide by rememberUpdatedState(!show || (downloadProgress == null && !overrideForm.busy))
    val sheetState =
        rememberGlasmioSheetState(skipPartiallyExpanded = false) { value ->
            value != GlasmioSheetValue.Hidden || canHide
        }
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val keyboardController = LocalSoftwareKeyboardController.current
    var selectedImportType by form.importType
    var nameTextFieldValue by form.name
    var urlTextFieldValue by form.url
    var filePath by form.filePath
    var fileSize by form.fileSize
    var ageSecretKeyTextFieldValue by form.ageSecretKey

    // One in-flight signal: the view model raises download progress on submit and clears it when the
    // import fails or the sheet finishes, so the sheet never owns a second copy of that fact.
    val isDownloading = downloadProgress != null

    // A clipboard result can remeasure the URL field. Keep that work out of the entrance animation.
    LaunchedEffect(show, form.session) {
        if (!show || section != ConfigTab.Subscription || form.url.value.text.isNotBlank()) return@LaunchedEffect
        snapshotFlow { !sheetState.isAnimationRunning && sheetState.currentValue != GlasmioSheetValue.Hidden }
            .first { it }
        val prefill = withContext(Dispatchers.IO) { readClipboardSubscriptionUrl(context) }
        if (prefill != null && form.url.value.text.isBlank() && pager.currentPage == ConfigTab.Subscription.ordinal) {
            form.url.value = textValueAtEnd(prefill)
        }
    }

    val phase =
        profileSheetPhase(
            isDownloading = isDownloading,
            downloadCompleted = downloadProgress?.isCompleted == true,
        )

    LaunchedEffect(phase, show) {
        if (phase == ProfileSheetPhase.Completed) {
            // Let the success icon finish fading in before the host clears the progress.
            if (show) delay(600)
            onDownloadComplete()
        }
    }

    val applyNameText: (String) -> Unit = { updatedText -> nameTextFieldValue = textValueAtEnd(updatedText) }
    val applyUrlText: (String) -> Unit = { updatedText -> urlTextFieldValue = textValueAtEnd(updatedText) }
    val applyScannedUrl: (String) -> Unit = { url ->
        applyUrlText(url)
        selectedImportType = ProfileImportType.Url
    }
    var hasCameraPermission by remember {
        mutableStateOf(
            ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED
        )
    }

    val cameraPermissionLauncher =
        rememberLauncherForActivityResult(contract = ActivityResultContracts.RequestPermission()) { isGranted ->
            hasCameraPermission = isGranted
            if (!isGranted) {
                context.toast(YumeTxt.ProfilesPage.QrScanner.NeedCamera, Toast.LENGTH_LONG)
                selectedImportType = ProfileImportType.Url
            }
        }

    val scanning =
        show &&
            pager.currentPage == ConfigTab.Subscription.ordinal &&
            !pager.isScrollInProgress &&
            selectedImportType == ProfileImportType.Qr &&
            !isDownloading
    LaunchedEffect(scanning) {
        if (scanning && !hasCameraPermission) cameraPermissionLauncher.launch(Manifest.permission.CAMERA)
    }

    val selectQrImage = rememberQrImagePicker(context = context, onQrDecoded = applyScannedUrl)
    val pickConfigFile =
        rememberProfileConfigFilePicker(
            context = context,
            onFileSelected = { uri, fileName ->
                // Cancelling the picker leaves the existing URL and import mode untouched.
                selectedImportType = ProfileImportType.LocalFile
                filePath = uri.toString()
                fileSize = readDisplaySize(context, uri)
                if (nameTextFieldValue.text.isBlank() || nameTextFieldValue.text == fileName) {
                    applyNameText(
                        profileNameFromConfigFileName(
                            fileName,
                            YumeTxt.ProfilesPage.Input.NewProfile,
                        )
                    )
                }
            },
            onUnsupportedFile = { context.toast(YumeTxt.ProfilesPage.Validation.YamlOnly, Toast.LENGTH_LONG) },
        )

    val dismissSheet = {
        if (!isDownloading && !overrideForm.busy) {
            selectedImportType = ProfileImportType.Url
            onDismiss()
        }
    }

    val actions =
        ProfileAddSheetActions(
            dismiss = dismissSheet,
            submit = {
                val draft =
                    ProfileDraft(
                        importType = selectedImportType,
                        name = nameTextFieldValue.text,
                        url = urlTextFieldValue.text,
                        filePath = filePath,
                        ageSecretKey = ageSecretKeyTextFieldValue.text,
                    )
                submitProfile(
                    actions =
                        ProfileSubmissionActions(
                            hideKeyboard = { keyboardController?.hide() },
                            showError = { context.toast(it, Toast.LENGTH_LONG) },
                            addProfile = onAddProfile,
                        ),
                    draft = draft,
                )
            },
            selectType = {
                keyboardController?.hide()
                selectedImportType = it
            },
            changeName = { value -> nameTextFieldValue = value },
            changeUrl = { value -> urlTextFieldValue = value },
            changeAgeSecretKey = { ageSecretKeyTextFieldValue = it },
            pickFile = {
                keyboardController?.hide()
                pickConfigFile()
            },
            selectQrImage = selectQrImage,
            qrScanned = applyScannedUrl,
        )
    ProfileAddSheetContent(
        actions = actions,
        pager = pager,
        overrideForm = overrideForm,
        onDismissFinished = onDismissFinished,
        onSubmitOverride = {
            keyboardController?.hide()
            scope.launch { overrideForm.submit(context, overrides, onOverrideAdded) }
        },
        show = show,
        selectedImportType = selectedImportType,
        form = form,
        hasCameraPermission = hasCameraPermission,
        showCameraPreview = scanning && hasCameraPermission,
        sheetState = sheetState,
        downloadProgress = downloadProgress,
    )
}
