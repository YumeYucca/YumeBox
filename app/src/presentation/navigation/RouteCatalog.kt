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

/**
 * The external names of [Route]s, in one place.
 *
 * Every `yumebox://screen/<name>` link a release publishes has to keep working from then on, so the mapping lives next
 * to the routes instead of inside the parser: adding a screen now means adding its name here, and the parser stays a
 * lookup with no second table to drift from.
 *
 * [Route.Main] and the bottom-bar pages are deliberately absent — a page link scrolls the shell rather than pushing a
 * route, so it is resolved by `deepLinkOf` against `BottomBarDestination`.
 */
internal object RouteCatalog {
    private val screens: Map<String, Route> =
        mapOf(
            "appsettings" to Route.AppSettings,
            "network" to Route.NetworkSettings,
            "about" to Route.About,
            "access" to Route.AccessControl,
            "traffic" to Route.TrafficStatistics,
            "connection" to Route.Connection,
        )

    /** Resolves a screen name, or `null` when the link predates or postdates this build. */
    fun screenOf(name: String?): Route? = name?.let(screens::get)
}
