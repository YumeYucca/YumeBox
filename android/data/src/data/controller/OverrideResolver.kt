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

package com.github.yumeyucca.yumebox.data.controller

import com.github.yumeyucca.yumebox.core.model.OverrideSpec
import com.github.yumeyucca.yumebox.data.model.ProfileBinding
import com.github.yumeyucca.yumebox.data.store.OverrideConfigStore
import com.github.yumeyucca.yumebox.data.store.ProfileBindingProvider

class OverrideResolver(
    private val configStore: OverrideConfigStore,
    private val bindingProvider: ProfileBindingProvider,
) {
    suspend fun resolveChain(profileId: String): Pair<List<String>, List<OverrideSpec>> {
        val ids = resolveIds(profileId)
        return ids to configStore.resolveSpecs(ids)
    }

    suspend fun getOverrideUsageCounts(overrideIds: Collection<String>): Map<String, Int> =
        bindingProvider.getOverrideUsageCounts(overrideIds)

    private suspend fun resolveIds(profileId: String): List<String> {
        val binding = bindingProvider.getBinding(profileId) ?: return emptyList()
        return ProfileBinding.executableIds(binding.overrideIds, binding.disabledOverrideIds)
    }
}
