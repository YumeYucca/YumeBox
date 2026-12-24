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

package com.github.yumeyucca.yumebox.di

import android.app.Application
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStoreMigration
import com.tencent.mmkv.MMKV
import org.koin.android.ext.koin.androidContext
import org.koin.core.Koin
import org.koin.core.context.GlobalContext
import org.koin.core.context.startKoin

/**
 * The single application composition root. Called from [com.github.yumeyucca.yumebox.AppGraphInitProvider] before any
 * other component runs, and idempotently from `App.onCreate` when the process is started without providers.
 */
object AppGraph {
    @Synchronized
    fun initialize(application: Application): Koin {
        GlobalContext.getOrNull()?.let {
            return it
        }
        MMKV.initialize(application)
        ServiceStoreMigration.run()
        return startKoin {
                androidContext(application)
                modules(appModule)
            }
            .koin
    }
}
