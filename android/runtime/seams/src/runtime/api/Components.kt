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

package com.github.yumeyucca.yumebox.runtime.api

import android.content.ComponentName

/**
 * Activity entry points consumed by runtime notifications/tiles. Injected by the app module during Application.onCreate
 * — the runtime layer must not hardcode app class names, and the app process always initializes before any of these
 * consumers run.
 */
class RuntimeComponents(
    val mainActivity: ComponentName,
) {
    companion object {
        const val PROXY_PAGE_DEEP_LINK = "yumebox://page/proxy"
    }
}
