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
 */

package com.github.yumeyucca.yumebox.screen.settings

import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.component.AppCard
import com.github.yumeyucca.yumebox.presentation.component.rememberAppIconBitmap
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme.spacing

internal fun LazyListScope.accessControlAppItems(
    apps: List<AccessControlViewModel.AppInfo>,
    uiState: AccessControlViewModel.UiState,
    viewModel: AccessControlViewModel,
) {
    items(items = apps, key = { it.key }) { app ->
        AccessControlAppCard(
            app = app,
            selected = app.key in uiState.selectedPackages,
            onSelectionChange = { checked -> viewModel.onAppSelectionChange(app.key, checked) },
        )
    }
}

@Composable
private fun AccessControlAppCard(
    app: AccessControlViewModel.AppInfo,
    selected: Boolean,
    onSelectionChange: (Boolean) -> Unit,
) {
    val spacing = spacing
    val componentSizes = AppTheme.sizes
    val iconPx = with(LocalDensity.current) { componentSizes.iconBadgeMedium.roundToPx().coerceAtLeast(80) }

    AppCard(
        modifier = Modifier.padding(vertical = spacing.space4),
        applyHorizontalPadding = false,
    ) {
        AppSettingsItem(
            title = app.label,
            summary = app.key,
            insideMargin = PaddingValues(horizontal = spacing.space16, vertical = spacing.space12),
            startAction = {
                AccessControlAppIcon(
                    packageName = app.key,
                    imageSize = componentSizes.iconBadgeMedium,
                    bitmapSize = iconPx,
                    modifier = Modifier.padding(end = spacing.space12),
                )
            },
            behavior =
                AppSettingsBehavior.Toggle(
                    checked = selected,
                    onCheckedChange = onSelectionChange,
                    control = AppSettingsToggleControl.Checkbox,
                ),
        )
    }
}

@Composable
private fun AccessControlAppIcon(
    packageName: String,
    imageSize: androidx.compose.ui.unit.Dp,
    bitmapSize: Int,
    modifier: Modifier = Modifier,
) {
    val bitmap = rememberAppIconBitmap(packageName, bitmapSize)
    if (bitmap == null) {
        Spacer(modifier = modifier.size(imageSize))
        return
    }
    Image(
        bitmap = bitmap,
        contentDescription = null,
        modifier = modifier.size(imageSize),
    )
}
