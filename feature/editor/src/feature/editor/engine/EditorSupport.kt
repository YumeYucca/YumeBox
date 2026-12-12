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

package com.github.yumeyucca.yumebox.feature.editor.engine

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.navigationevent.NavigationEventInfo
import androidx.navigationevent.compose.LocalNavigationEventDispatcherOwner
import androidx.navigationevent.compose.NavigationBackHandler
import androidx.navigationevent.compose.rememberNavigationEventState
import com.github.yumeyucca.yumebox.core.locale.YumeStrings_Editor_Menu
import com.github.yumeyucca.yumebox.core.locale.currentYumeStrings
import com.github.yumeyucca.yumebox.feature.editor.R

/** 编辑器共用 JetBrains Mono Regular；未覆盖的中文字形由系统字体回退。 */
val EditorFontFamily: FontFamily = FontFamily(Font(R.font.jetbrains_mono_regular, weight = FontWeight.Normal))

/** 页面把顶栏和底栏占掉的区域交给编辑器，光标滚动时让出这两块。 */
val LocalEditorContentInsets = compositionLocalOf<PaddingValues> { PaddingValues(0.dp) }

/** 转场结束前不抢焦点，避免键盘在页面还没落定的时候弹出来。 */
val LocalEditorFocusReady = staticCompositionLocalOf { true }

/** 选区菜单和搜索栏在当前页面内处理返回，切换页面时重新绑定分发器。 */
@Composable
internal fun EditorBackHandler(enabled: Boolean = true, onBack: () -> Unit) {
    val currentEnabled by rememberUpdatedState(enabled)
    val currentOnBack by rememberUpdatedState(onBack)
    val guardedOnBack = { if (currentEnabled) currentOnBack() }
    val dispatcher = LocalNavigationEventDispatcherOwner.current?.navigationEventDispatcher
    if (dispatcher == null) {
        BackHandler(enabled = enabled, onBack = guardedOnBack)
    } else {
        key(dispatcher) {
            val state = rememberNavigationEventState(currentInfo = NavigationEventInfo.None)
            NavigationBackHandler(
                state = state,
                isBackEnabled = enabled,
                onBackCompleted = guardedOnBack,
            )
        }
    }
}

@Composable internal fun editorMenu(): YumeStrings_Editor_Menu = currentYumeStrings.Editor.Menu
