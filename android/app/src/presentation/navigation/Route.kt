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

package com.github.yumeyucca.yumebox.presentation.navigation

import java.util.UUID

/**
 * Navigation keys for the whole app, replacing compose-destinations' generated `*Destination` objects. The arg-carrying
 * screens are data classes, the rest are objects.
 *
 * Routes are never serialised — the shell keeps them in a retained component and builds the stack with `serializer =
 * null` — so they may carry arguments a serialiser would reject.
 */
sealed interface Route {
    /** The `yumebox://screen/<name>` alias, or null for routes that are not addressable from outside. */
    val screenName: String?
        get() = null

    data object Main : Route

    data class MoeWallpaperCrop(
        val wallpaperUri: String,
        val initialZoom: Float = 1f,
        val initialBiasX: Float = 0f,
        val initialBiasY: Float = 0f,
    ) : Route

    data object AppSettings : Route {
        override val screenName: String = "appsettings"
    }

    data object ThemeSettings : Route

    data object NotificationSettings : Route

    /** Settings master list (SettingPager) hosted as a standalone pushed page. */
    data object Settings : Route

    data object NetworkSettings : Route {
        override val screenName: String = "network"
    }

    data object KernelSettings : Route {
        override val screenName: String = "kernel"
    }

    data object VpnServiceOptions : Route

    data object TunServiceOptions : Route

    data object AccessControl : Route {
        override val screenName: String = "access"
    }

    data object AccessControlAppList : Route

    data object MetaFeature : Route

    data object Connection : Route {
        override val screenName: String = "connection"
    }

    data object TrafficStatistics : Route {
        override val screenName: String = "traffic"
    }

    data object About : Route {
        override val screenName: String = "about"
    }

    data object RuntimeLogs : Route

    data object OpenSourceLicenses : Route

    /**
     * The config editor, showing the handoff [previewId] from the stack's config-preview slot.
     *
     * The id is what makes two consecutive openings two different routes: as a singleton route the second opening was
     * indistinguishable from the first and could be dropped, leaving the editor unopenable until its page was left and
     * re-entered.
     */
    data class OverrideConfigPreview(val previewId: Long) : Route

    /** "覆写" page for one profile: custom routing and override selection. */
    data class ProfileOverride(val profileId: String) : Route

    data class ProfileRuntimeConfig(val profileId: UUID, val profileName: String) : Route

    data object Feature : Route

    data object Extensions : Route

    data object BackupRestore : Route

    data object CustomRouting : Route

    companion object {
        /** Every externally addressable screen; [screenName] stays on the route itself. */
        private val screenRoutes: List<Route> =
            listOf(AppSettings, NetworkSettings, KernelSettings, About, AccessControl, TrafficStatistics, Connection)

        private val byScreenName: Map<String, Route> =
            screenRoutes
                .associateBy { requireNotNull(it.screenName) }
                .also { names -> check(names.size == screenRoutes.size) { "Duplicate deep-link screen name" } }

        /** Resolves a screen name, or `null` when the link predates or postdates this build. */
        fun fromScreenName(name: String?): Route? = name?.let(byScreenName::get)
    }
}
