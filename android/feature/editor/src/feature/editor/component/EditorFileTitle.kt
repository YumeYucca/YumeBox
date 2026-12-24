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

package com.github.yumeyucca.yumebox.feature.editor.component

import android.content.ClipData
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.ClipEntry
import androidx.compose.ui.platform.LocalClipboard
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.github.yumeyucca.yumebox.core.locale.currentYumeStrings
import com.github.yumeyucca.yumebox.presentation.component.AppIcon
import io.github.neoruaa.glasmio.core.GlasmioTheme
import io.github.neoruaa.glasmio.ui.GlasmioMenu
import io.github.neoruaa.glasmio.ui.GlasmioMenuItem
import io.github.yumeyucca.lucide.File
import io.github.yumeyucca.lucide.Lucide
import kotlinx.coroutines.launch

/** Local config requests carry a name, not a remote path or browser URL. */
@Composable
internal fun EditorFileTitle(title: String, enabled: Boolean) {
    var expanded by remember(title) { mutableStateOf(false) }
    val clipboard = LocalClipboard.current
    val scope = rememberCoroutineScope()
    val copyLabel = currentYumeStrings.Editor.Action.Copy
    GlasmioMenu(
        expanded = expanded && enabled,
        onExpandedChange = { expanded = it },
        itemCount = 1,
        menuWidth = 320.dp,
        forceBelowAnchor = true,
        centerHorizontally = true,
        anchorEnabled = enabled,
        anchor = { toggle ->
            Box(
                Modifier.fillMaxWidth()
                    .heightIn(min = 40.dp)
                    .clickable(
                        enabled = enabled,
                        interactionSource = null,
                        indication = null,
                        role = Role.Button,
                        onClickLabel = copyLabel,
                        onClick = toggle,
                    ),
                contentAlignment = Alignment.Center,
            ) {
                BasicText(
                    title,
                    style =
                        GlasmioTheme.textStyles.headline.copy(color = GlasmioTheme.colors.content, fontSize = 16.sp),
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        },
    ) { backdrop, close ->
        GlasmioMenuItem(
            title = title,
            icon = { AppIcon(Lucide.File, contentDescription = null, modifier = Modifier.size(20.dp)) },
            enabled = enabled,
            onClick = {
                scope.launch { clipboard.setClipEntry(ClipEntry(ClipData.newPlainText("", title))) }
                expanded = false
                close()
            },
            backdrop = backdrop,
        )
    }
}
