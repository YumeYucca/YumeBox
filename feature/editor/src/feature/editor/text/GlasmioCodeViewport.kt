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

package com.github.yumeyucca.yumebox.feature.editor.text

import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.unit.IntSize

/** DrawScope 属于整篇正文，不能用它的尺寸作为屏幕大小。返回正文坐标系中的裁剪区域。 */
internal fun codeTextDrawViewport(
    contentSize: Size,
    viewportSize: IntSize,
    scrollX: Int,
    scrollY: Int,
    topPadding: Int,
    textViewportWidth: Int,
): Rect {
    if (viewportSize.width <= 0 || viewportSize.height <= 0 || textViewportWidth <= 0) {
        return Rect.Zero
    }
    val left = scrollX.toFloat()
    val top = scrollY.toFloat() - topPadding
    val clipped =
        Rect(
                left,
                top,
                left + minOf(textViewportWidth, viewportSize.width),
                top + viewportSize.height,
            )
            .intersect(Rect(0f, 0f, contentSize.width, contentSize.height))
    return if (clipped.isEmpty) Rect.Zero else clipped
}
