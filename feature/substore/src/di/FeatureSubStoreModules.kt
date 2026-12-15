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

import com.github.yumeyucca.yumebox.presentation.viewmodel.FeatureViewModel
import com.github.yumeyucca.yumebox.substore.SubStorePaths
import com.github.yumeyucca.yumebox.substore.SubStoreServiceController
import com.github.yumeyucca.yumebox.substore.engine.NativeLibraryManager
import com.github.yumeyucca.yumebox.substore.util.SubStoreDownloadClient
import org.koin.android.ext.koin.androidApplication
import org.koin.android.ext.koin.androidContext
import org.koin.core.module.Module
import org.koin.core.module.dsl.viewModel
import org.koin.dsl.module

val featureSubStoreViewModelModule = module {
    single { SubStorePaths(androidContext()) }
    single { SubStoreDownloadClient(androidApplication(), get()) }
    single { SubStoreServiceController() }
    single { NativeLibraryManager(androidContext()) }
    viewModel { FeatureViewModel(get(), androidApplication(), get(), get(), get(), get(), get()) }
}

val featureSubStoreModules: List<Module> = listOf(featureSubStoreViewModelModule)
