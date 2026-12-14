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

import com.github.yumeyucca.yumebox.core.model.ProxyGroup
import com.github.yumeyucca.yumebox.core.model.ProxySort
import kotlinx.coroutines.flow.StateFlow

/** Snapshot published by the inspect-only process. Empty groups are a valid, but non-displayable, config. */
data class PreviewNodeState(
    val fingerprint: String = "",
    val groups: List<ProxyGroup> = emptyList(),
    val ready: Boolean = false,
)

/**
 * Operations on the inspect-only core the node list reads while no real core serves traffic.
 *
 * The preview process belongs to the runtime coordinator; this seam is how the UI-facing facade drives it without
 * owning a second core lifecycle.
 */
interface PreviewRuntimeControl {
    /** Groups the preview process currently publishes. */
    val nodeState: StateFlow<PreviewNodeState>

    /** Who owns the runtime right now; preview work is gated on this being [RuntimeRoute.Idle]. */
    val route: StateFlow<RuntimeRoute>

    /**
     * [route] evaluated synchronously, for callers that must not act on the previous owner while the observable state
     * is still dispatching an attach/detach.
     */
    fun routeNow(): RuntimeRoute

    /** Real-slot lifecycle, used to decide whether the active runtime can serve the node list. */
    val runtimeState: StateFlow<RuntimeState>

    /** Stops the preview process; blocking, so UI callers hop to IO first. */
    fun stopPreview()

    suspend fun ensurePreviewRunning()

    suspend fun refreshPreviewGroup(name: String, sort: ProxySort)

    suspend fun previewHealthCheck(group: String, onProgress: (Int, Int) -> Unit)

    suspend fun previewHealthCheckAll(onProgress: (Int, Int) -> Unit)

    suspend fun previewHealthCheckProxy(proxyName: String): Int

    /** Resume point for the preview after a real core stops or the active profile changes. */
    suspend fun resumePreviewWhenEligible()

    /** Whether the node list should be served by the inspect-only process. */
    suspend fun usePreviewForNodes(): Boolean
}
