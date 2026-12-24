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

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.github.yumeyucca.yumebox.core.locale.currentYumeStrings
import com.github.yumeyucca.yumebox.core.model.LanguageScope
import com.github.yumeyucca.yumebox.feature.editor.screen.ConfigPreviewScreen
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.navigation.Navigator
import com.github.yumeyucca.yumebox.runtime.service.RuntimeCoordinator
import com.github.yumeyucca.yumebox.runtime.service.session.ProfileRuntimeConfig
import io.github.yumeyucca.lucide.ChevronLeft
import io.github.yumeyucca.lucide.Lucide
import java.util.UUID
import kotlinx.coroutines.CancellationException
import org.koin.compose.koinInject

@Composable
internal fun ProfileRuntimeConfigScreen(navigator: Navigator, profileId: UUID, profileName: String) {
    val coordinator = koinInject<RuntimeCoordinator>()
    val result by
        produceState<Result<ProfileRuntimeConfig>?>(null, profileId) {
            value =
                try {
                    Result.success(coordinator.profileRuntimeConfig(profileId))
                } catch (error: CancellationException) {
                    throw error
                } catch (error: Exception) {
                    Result.failure(error)
                }
        }
    val config = result?.getOrNull()
    val titles = currentYumeStrings.Editor.Title
    if (config != null) {
        val title = if (config.isPreview) titles.RuntimeConfigPreview else titles.RuntimeConfig
        ConfigPreviewScreen(
            navigator = navigator,
            title = "$title · $profileName",
            initialContent = config.yaml,
            language = LanguageScope.Yaml,
        )
        return
    }

    AppScaffold(
        topBar = {
            TopBar(
                title = titles.RuntimeConfig,
                scrollBehavior = rememberAppScrollBehavior(),
                expandable = false,
                navigationIcon = {
                    AppBarIconButton(onClick = { navigator.navigateUp() }) {
                        AppIcon(Lucide.ChevronLeft, currentYumeStrings.Component.Navigation.Back)
                    }
                },
            )
        }
    ) { padding ->
        Box(Modifier.fillMaxSize().padding(padding), contentAlignment = Alignment.Center) {
            if (result == null) {
                AppProgress()
            } else {
                // Compiler errors may include fragments of the subscription.
                EmptyState(scene = EmptyScene.Inbox, title = currentYumeStrings.Editor.Message.RuntimeConfigFailed)
            }
        }
    }
}
