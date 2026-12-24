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

/**
 * Access to the controller and profile backends.
 *
 * The implementation is owned by the composition root because building it needs the service layer (`CoreController`,
 * `CoreProcess`, `ProfileService`); the client and feature modules only consume this interface, so no UI-facing module
 * has to compile against the service module.
 */
interface RuntimeCoreGateway {
    /**
     * The controller for the active backend, connecting the local socket on first use. Throws when the backend cannot
     * be initialized.
     */
    suspend fun core(): CoreApi

    /** Profile CRUD; connects on first use like [core]. */
    suspend fun profile(): ProfileApi

    /** Probes the configured remote controller without routing through [core]. */
    suspend fun probeRemoteController(): Boolean
}
