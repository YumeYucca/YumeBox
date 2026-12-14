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

package com.github.yumeyucca.yumebox.screen.feature

import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.FixedScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import com.github.panpf.sketch.rememberAsyncImagePainter
import com.github.panpf.sketch.request.ImageRequest
import com.github.yumeyucca.yumebox.R
import com.github.yumeyucca.yumebox.core.locale.YumeTxt
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import com.github.yumeyucca.yumebox.presentation.component.FormSheetSection
import com.github.yumeyucca.yumebox.presentation.component.PagerFormSheet
import com.github.yumeyucca.yumebox.presentation.icon.Yume
import com.github.yumeyucca.yumebox.presentation.icon.yume.Repeat
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioIconButton
import io.github.neoruaa.glasmio.ui.GlasmioListRow
import io.github.neoruaa.glasmio.ui.GlasmioTextField
import io.github.yumeyucca.lucide.Images
import io.github.yumeyucca.lucide.Lucide

/** 创建桌面快捷方式弹窗：图标预览、可编辑名称、选图标/恢复默认。 */
@Composable
fun PanelShortcutDialog(
    show: Boolean,
    url: String,
    defaultLabel: String,
    onDismiss: () -> Unit,
    onConfirm: (label: String, iconUri: Uri?) -> Unit,
    onDismissFinished: () -> Unit = {},
) {
    val context = LocalContext.current

    var name by remember(url, defaultLabel) { mutableStateOf(defaultLabel) }
    var customIconUri by remember(url) { mutableStateOf<Uri?>(null) }

    val pickIconLauncher =
        rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
            if (uri != null) customIconUri = uri
        }

    val faviconUrl = remember(url) { faviconUrlOf(url) }
    val iconModel: String = customIconUri?.toString() ?: faviconUrl
    val canConfirm = name.isNotBlank() && url.isNotBlank()

    PagerFormSheet(
        show = show,
        title = YumeTxt.Feature.Panel.ShortcutTitle,
        onDismiss = onDismiss,
        onConfirm = {
            if (canConfirm) onConfirm(name.trim(), customIconUri)
        },
        confirmEnabled = canConfirm,
        onDismissFinished = onDismissFinished,
        partiallyExpanded = true,
    ) {
        Box(
            modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
            contentAlignment = Alignment.Center,
        ) {
            Box(
                contentAlignment = Alignment.Center,
                modifier = Modifier.size(100.dp).clip(RoundedCornerShape(25.dp)).background(Color.White),
            ) {
                Image(
                    painter = painterResource(R.mipmap.ic_launcher_foreground),
                    contentDescription = null,
                    contentScale = FixedScale(1.5f),
                )
                Image(
                    painter = rememberAsyncImagePainter(request = ImageRequest(context, iconModel)),
                    contentDescription = null,
                    contentScale = ContentScale.Crop,
                    modifier = Modifier.size(100.dp),
                )
            }
        }

        FormSheetSection(YumeTxt.Feature.Panel.ShortcutPickIcon) {
            GlasmioListRow(
                title = YumeTxt.Feature.Panel.ShortcutPickIcon,
                leading = {
                    AppIcon(
                        Lucide.Images,
                        null,
                        tint = GlasmioTheme.colors.accent,
                        modifier = Modifier.size(22.dp),
                    )
                },
                trailing = {
                    if (customIconUri != null) {
                        GlasmioIconButton(onClick = { customIconUri = null }) {
                            AppIcon(
                                Yume.Repeat,
                                YumeTxt.Feature.Panel.ShortcutResetIcon,
                                tint = GlasmioTheme.colors.content,
                                modifier = Modifier.size(20.dp),
                            )
                        }
                    }
                },
                onClick = { pickIconLauncher.launch("image/*") },
                showDisclosure = false,
            )
        }

        FormSheetSection(YumeTxt.Feature.Panel.ShortcutName) {
            GlasmioTextField(
                value = name,
                onValueChange = { name = it },
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
            )
        }
    }
}

private fun faviconUrlOf(url: String): String = runCatching {
    val u = java.net.URL(url)
    "${u.protocol}://${u.host}/favicon.ico"
}
    .getOrDefault(url)
