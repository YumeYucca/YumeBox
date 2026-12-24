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

package com.github.yumeyucca.yumebox.screen.profiles

import android.content.Context
import android.net.Uri
import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.data.model.OverrideContentType
import com.github.yumeyucca.yumebox.feature.override.presentation.viewmodel.OverrideConfigViewModel
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.AppText
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.theme.UiDp
import com.github.yumeyucca.yumebox.presentation.util.readDisplayName
import com.github.yumeyucca.yumebox.presentation.util.toast
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioGroupedList
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioMenu
import io.github.neoruaa.glasmio.ui.GlasmioMenuItem
import io.github.neoruaa.glasmio.ui.GlasmioTextField
import io.github.yumeyucca.lucide.ChevronsUpDown
import io.github.yumeyucca.lucide.Lucide
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal enum class OverrideSource {
    New,
    File,
    Url,
}

/** One draft per sheet opening, independent of which pager page is currently composed. */
internal class OverrideAddForm {
    var source by mutableStateOf(OverrideSource.New)
    var name by mutableStateOf("")
    var type by mutableStateOf(OverrideContentType.Yaml)
    var url by mutableStateOf("")
    var uri by mutableStateOf<Uri?>(null)
    var filename by mutableStateOf("")
    var busy by mutableStateOf(false)
        private set

    val canSubmit: Boolean
        get() =
            when (source) {
                OverrideSource.New -> name.isNotBlank()
                OverrideSource.File -> uri != null && filename.isNotBlank()
                OverrideSource.Url -> url.isNotBlank()
            }

    suspend fun submit(context: Context, overrides: OverrideConfigViewModel, onAdded: (String) -> Unit) {
        if (busy || !canSubmit) return
        busy = true
        val saved =
            try {
                when (source) {
                    OverrideSource.New -> overrides.createConfig(name.trim(), type)
                    OverrideSource.Url -> overrides.importConfigFromUrl(url.trim())
                    OverrideSource.File -> {
                        val file = requireNotNull(uri)
                        val sourceName = filename
                        withContext(Dispatchers.IO) {
                            val content =
                                context.contentResolver.openInputStream(file)?.bufferedReader()?.use { it.readText() }
                                    ?: error(YumeTxt.Override.Import.ReadError)
                            overrides.importConfig(content, sourceName)
                        }
                    }
                }.getOrThrow()
            } catch (error: Exception) {
                if (error is CancellationException) throw error
                val reason = error.message ?: YumeTxt.Util.Error.UnknownError
                context.toast(
                    when (source) {
                        OverrideSource.New -> YumeTxt.Override.Save.Failed
                        OverrideSource.File -> reason
                        OverrideSource.Url -> YumeTxt.Override.Import.NetworkError.format(reason)
                    },
                    Toast.LENGTH_LONG,
                )
                return
            } finally {
                busy = false
            }
        onAdded(saved.id)
    }
}

@Composable
internal fun <T> ImportTypeRow(
    title: String,
    selected: T,
    items: List<T>,
    onSelected: (T) -> Unit,
    label: @Composable (T) -> String,
) {
    val keyboard = LocalSoftwareKeyboardController.current
    val accent = GlasmioTheme.colors.accent
    var expanded by remember { mutableStateOf(false) }
    GlasmioGroupedList {
        GlasmioListRow(
            title = title,
            showDisclosure = false,
            trailing = {
                GlasmioMenu(
                    expanded = expanded,
                    onExpandedChange = { expanded = it },
                    itemCount = items.size,
                    exportChildBackdrop = false,
                    anchor = { openMenu ->
                        Row(
                            Modifier.height(44.dp)
                                .clickable(
                                    interactionSource = null,
                                    indication = null,
                                    role = Role.Button,
                                    onClick = openMenu,
                                ),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(4.dp),
                        ) {
                            AppText(text = label(selected), style = GlasmioTheme.textStyles.body, color = accent)
                            AppIcon(
                                imageVector = Lucide.ChevronsUpDown,
                                contentDescription = null,
                                modifier = Modifier.size(18.dp),
                                tint = accent,
                            )
                        }
                    },
                ) { menuBackdrop, close ->
                    Column(Modifier.verticalScroll(rememberScrollState())) {
                        items.forEach { item ->
                            GlasmioMenuItem(
                                title = label(item),
                                onClick = {
                                    keyboard?.hide()
                                    onSelected(item)
                                    close()
                                },
                                checked = item == selected,
                                backdrop = menuBackdrop,
                            )
                        }
                    }
                }
            },
        )
    }
}

@Composable
internal fun OverrideFormContent(form: OverrideAddForm) {
    val context = LocalContext.current
    val create = YumeTxt.Override.Dialog.Create
    val input = YumeTxt.ProfilesPage.Input
    val picker =
        rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
            if (uri == null) return@rememberLauncherForActivityResult
            val fallback = uri.lastPathSegment?.substringAfterLast('/').orEmpty()
            val filename = runCatching { readDisplayName(context, uri, fallback) }.getOrDefault(fallback)
            if (filename.isBlank()) {
                context.toast(YumeTxt.Override.Import.ReadError)
            } else {
                form.uri = uri
                form.filename = filename
            }
        }
    Column(modifier = Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(UiDp.dp12)) {
        ImportTypeRow(YumeTxt.ProfilesPage.Type.Title, form.source, OverrideSource.entries, { form.source = it }) {
            when (it) {
                OverrideSource.New -> YumeTxt.Override.Action.New
                OverrideSource.File -> YumeTxt.ProfilesPage.Type.LocalFile
                OverrideSource.Url -> YumeTxt.Override.Action.NetworkImport
            }
        }
        when (form.source) {
            OverrideSource.New -> {
                ImportTypeRow(create.Type, form.type, OverrideContentType.entries, { form.type = it }) {
                    it.displayName
                }
                FormSheetSection(create.Name) {
                    GlasmioTextField(
                        value = form.name,
                        onValueChange = { form.name = it },
                        placeholder = input.Required,
                    )
                }
            }
            OverrideSource.File ->
                FormSheetSection(YumeTxt.ProfilesPage.Type.LocalFile) {
                    GlasmioListRow(
                        title = input.SelectFile,
                        detail = form.filename.takeIf { it.isNotBlank() },
                        onClick = { picker.launch("*/*") },
                    )
                }
            OverrideSource.Url ->
                FormSheetSection(create.Url) {
                    GlasmioTextField(
                        value = form.url,
                        onValueChange = { form.url = it },
                        placeholder = input.Required,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                    )
                }
        }
    }
}
