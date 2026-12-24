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

package com.github.yumeyucca.yumebox.runtime.service.session

import android.content.Context
import android.content.pm.LauncherApps
import android.content.pm.PackageManager
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.model.TunConfig
import com.github.yumeyucca.yumebox.core.util.ANDROID_PER_USER_UID_RANGE
import com.github.yumeyucca.yumebox.core.util.parseUserPackageSpec
import com.github.yumeyucca.yumebox.data.model.AccessControlMode
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.runtime.api.appContextOrSelf
import com.github.yumeyucca.yumebox.runtime.api.currentAndroidUserId
import com.github.yumeyucca.yumebox.runtime.api.userHandleForUserId
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.profile.Imported
import com.github.yumeyucca.yumebox.runtime.service.profile.ImportedDao
import com.github.yumeyucca.yumebox.runtime.service.root.RootPackageShell
import com.github.yumeyucca.yumebox.runtime.service.util.importedDir
import java.io.File
import java.nio.file.Files
import java.util.UUID
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class SessionRuntimeSpecFactory(
    context: Context,
    private val store: ServiceStore,
    private val networkSettings: NetworkSettingsStore,
    private val importedDao: ImportedDao,
    private val rootPackageShell: RootPackageShell,
) {
    private val context: Context = context.appContextOrSelf
    private val compiledConfigPipeline = CompiledConfigPipeline(this.context)

    fun createVpnSpec(): RuntimeSpec = createSpec(RunMode.VpnService)

    fun createRootSpec(runMode: RunMode): RuntimeSpec = createSpec(runMode)

    /** A local, no-TUN core used only to materialize proxy-group state while the app is foregrounded. */
    fun createPreviewSpec(): RuntimeSpec = createSpec(RunMode.VpnService, preview = true)

    /**
     * Compile the selected profile as it would launch. The node preview strips listeners and ports. Stage generated
     * overrides outside importedDir so opening the editor cannot change the profile's update time.
     */
    internal suspend fun compileForDisplay(uuid: UUID): ProfileRuntimeConfig =
        withContext(Dispatchers.IO) {
            val profile = importedDao.queryByUUID(uuid) ?: error("Profile not found: $uuid")
            val scratchDir = Files.createTempDirectory(context.cacheDir.toPath(), "runtime-config-").toFile()
            try {
                val spec = createSpec(networkSettings.runMode.value, profile = profile, scratchDir = scratchDir)
                ProfileRuntimeConfig(spec.profileUuid, compiledConfigPipeline.compile(spec).finalYaml, isPreview = true)
            } finally {
                scratchDir.deleteRecursively()
            }
        }

    private fun createSpec(
        runMode: RunMode,
        preview: Boolean = false,
        profile: Imported = requireActiveProfile(),
        scratchDir: File? = null,
    ): RuntimeSpec {
        val profileDir = context.importedDir.resolve(profile.uuid.toString())
        val generatedDir = scratchDir ?: profileDir
        val disableAllUserOverrides = networkSettings.disableAllOverride.value
        val skipModePatches = disableAllUserOverrides && runMode == RunMode.Tun
        val skipRuntimePatches = skipModePatches || runMode == RunMode.Ebpf
        val userOverrides =
            if (disableAllUserOverrides) {
                emptyList()
            } else {
                compiledConfigPipeline.resolveOverrideSpecs(profile.uuid.toString(), scratchDir)
            }
        val modeOverrides =
            when {
                !skipModePatches && runMode == RunMode.Tun -> {
                    val tunConfig = buildTunConfig(forDisplay = scratchDir != null)
                    userOverrides + TunOverride.materialize(tunConfig, generatedDir)
                }

                runMode == RunMode.Ebpf -> {
                    userOverrides + EbpfOverride.materialize(profileDir, scratchDir)
                }

                else -> {
                    userOverrides
                }
            }
        val overrideSpecs =
            if (runMode == RunMode.Ebpf) modeOverrides else modeOverrides + GlobalUaOverride.materialize(generatedDir)
        return RuntimeSpec(
            profileUuid = profile.uuid.toString(),
            profileName = profile.name,
            profileDir = profileDir.absolutePath,
            ageSecretKey = profile.ageSecretKey?.trim()?.takeIf { it.isNotEmpty() },
            overrideSpecs = overrideSpecs,
            runMode = runMode,
            skipRuntimePatches = skipRuntimePatches,
            preview = preview,
        )
    }

    private fun buildTunConfig(forDisplay: Boolean): TunConfig {
        val access = resolveTunAccessControl(forDisplay)
        return TunConfig(
            ifName = networkSettings.tunIfName.value,
            mtu = networkSettings.tunMtu.value,
            stack = networkSettings.tunStack.value.toCoreStack(),
            autoRoute = networkSettings.tunAutoRoute.value,
            strictRoute = networkSettings.tunStrictRoute.value,
            autoRedirect = networkSettings.tunAutoRedirect.value,
            includeUid = access.includeUid,
            excludeUid = access.excludeUid,
            includeAndroidUser = access.includeAndroidUser,
            routeExcludeAddress = networkSettings.tunRouteExcludeAddress.value,
            dnsMode = networkSettings.tunDnsMode.value,
            fakeIpRange = networkSettings.tunFakeIpRange.value,
            fakeIpRange6 = networkSettings.tunFakeIpRange6.value,
            allowIpv6 = networkSettings.enableIPv6.value,
        )
    }

    /**
     * Maps the shared access-control setting onto Tun uid rules. The cmfa build stubs out mihomo's
     * include/exclude-package, so a selected PACKAGE must be resolved to a UID here (include-uid / exclude-uid).
     * All-apps modes fall back to include-android-user (+ the built-in system-uid exclusion in [TunConfig]).
     */
    private fun resolveTunAccessControl(forDisplay: Boolean): TunAccessControl {
        val self = context.applicationInfo.uid
        val allUsers = resolveIncludeAndroidUsers(migrate = !forDisplay)
        // Opening a document must not trigger a superuser prompt.
        val allowRoot = !forDisplay || rootPackageShell.hasCachedRootAccess()
        return when (networkSettings.accessControlMode.value) {
            AccessControlMode.ALLOW_ALL -> {
                TunAccessControl(includeAndroidUser = allUsers)
            }

            AccessControlMode.ALLOW_SPECIFIC -> {
                TunAccessControl(includeUid = (resolveSelectedUids(self, allowRoot) + self).distinct().sorted())
            }

            AccessControlMode.DENY_SPECIFIC -> {
                TunAccessControl(excludeUid = resolveSelectedUids(self, allowRoot), includeAndroidUser = allUsers)
            }
        }
    }

    private fun resolveSelectedUids(excludeUid: Int, allowRoot: Boolean): List<Int> {
        val selectedPackages =
            networkSettings.accessControlPackages.value
                .mapNotNull { parseUserPackageSpec(it, currentAndroidUserId())?.key }
                .toSet()
        if (selectedPackages.isEmpty()) return emptyList()
        val rootUidMap = if (allowRoot) rootPackageShell.queryPackageUidMap(selectedPackages) else null
        return selectedPackages
            .mapNotNull { pkgKey -> rootUidMap?.get(pkgKey) ?: resolvePackageUid(pkgKey) }
            .filter { it != excludeUid }
            .distinct()
            .sorted()
    }

    /**
     * Empty list means "all Android users": TunOverride omits include-android-user and sing-tun does not install
     * per-user ExcludeUID ranges. The old hard-coded default [0, 10] only kept owner + work-profile traffic and
     * silently dropped every other multi-user profile.
     */
    private fun resolveIncludeAndroidUsers(migrate: Boolean): List<Int> {
        val users = networkSettings.tunIncludeAndroidUser.value
        if (users == LEGACY_INCLUDE_ANDROID_USERS) {
            if (migrate) networkSettings.tunIncludeAndroidUser.set(emptyList())
            return emptyList()
        }
        return users
    }

    private fun resolvePackageUid(pkgKey: String): Int? {
        val spec = parseUserPackageSpec(pkgKey, currentAndroidUserId()) ?: return null
        if (spec.userId == currentAndroidUserId()) {
            return runCatching {
                context.packageManager.getPackageInfo(spec.packageName, 0).applicationInfo?.uid
            }
                .getOrNull()
        }
        val userHandle = userHandleForUserId(spec.userId)
        val profileUid = runCatching {
            context.getSystemService(LauncherApps::class.java)?.getApplicationInfo(spec.packageName, 0, userHandle)?.uid
        }
            .getOrNull()
        if (profileUid != null) return profileUid

        val baseUid =
            runCatching {
                context.packageManager
                    .getApplicationInfo(
                        spec.packageName,
                        PackageManager.ApplicationInfoFlags.of(PackageManager.MATCH_UNINSTALLED_PACKAGES.toLong()),
                    )
                    .uid
            }
                .getOrNull() ?: return null
        return spec.userId * ANDROID_PER_USER_UID_RANGE + (baseUid % ANDROID_PER_USER_UID_RANGE)
    }

    private data class TunAccessControl(
        val includeUid: List<Int> = emptyList(),
        val excludeUid: List<Int> = emptyList(),
        val includeAndroidUser: List<Int> = emptyList(),
    )

    private companion object {
        private val LEGACY_INCLUDE_ANDROID_USERS = listOf(0, 10)
    }

    private fun requireActiveProfile(): Imported {
        val profileId = store.activeProfile ?: error("No active profile selected")
        return importedDao.queryByUUID(profileId) ?: error("Active profile metadata not found: $profileId")
    }
}
