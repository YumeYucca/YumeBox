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
import com.github.yumeyucca.yumebox.common.util.ANDROID_PER_USER_UID_RANGE
import com.github.yumeyucca.yumebox.common.util.currentAndroidUserId
import com.github.yumeyucca.yumebox.common.util.parseUserPackageSpec
import com.github.yumeyucca.yumebox.common.util.userHandleForUserId
import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.model.TunConfig
import com.github.yumeyucca.yumebox.data.store.MMKVProvider
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.runtime.api.appContextOrSelf
import com.github.yumeyucca.yumebox.runtime.service.config.AccessControlMode
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.profile.Imported
import com.github.yumeyucca.yumebox.runtime.service.profile.ImportedDao
import com.github.yumeyucca.yumebox.runtime.service.root.RootPackageShell
import com.github.yumeyucca.yumebox.runtime.service.util.importedDir

class SessionRuntimeSpecFactory(
    context: Context,
    private val store: ServiceStore = ServiceStore(),
) {
    private val context: Context = context.appContextOrSelf
    private val compiledConfigPipeline = CompiledConfigPipeline(this.context)
    private val networkSettings by lazy { NetworkSettingsStore(MMKVProvider().getMMKV("network_settings")) }

    fun createVpnSpec(): RuntimeSpec = createSpec(RunMode.VpnService)

    fun createRootSpec(runMode: RunMode): RuntimeSpec = createSpec(runMode)

    /** A local, no-TUN core used only to materialize proxy-group state while the app is foregrounded. */
    fun createPreviewSpec(): RuntimeSpec = createSpec(RunMode.VpnService, preview = true)

    private fun createSpec(
        runMode: RunMode,
        preview: Boolean = false,
    ): RuntimeSpec {
        val profile = requireActiveProfile()
        val profileDir = context.importedDir.resolve(profile.uuid.toString())
        val disableAllUserOverrides = networkSettings.disableAllOverride.value
        val skipModePatches = disableAllUserOverrides && runMode == RunMode.Tun
        val skipRuntimePatches = skipModePatches || runMode == RunMode.Ebpf
        val userOverrides =
            if (disableAllUserOverrides) {
                emptyList()
            } else {
                compiledConfigPipeline.resolveOverrideSpecs(profile.uuid.toString())
            }
        val tunConfig = if (!skipModePatches && runMode == RunMode.Tun) buildTunConfig() else null
        // Mode/system fragments first; app global-ua always last so it beats subscription + user
        // overrides and survives disable-all (core provider refresh must use the same UA).
        val modeOverrides =
            when {
                tunConfig != null -> {
                    userOverrides + TunOverride.materialize(tunConfig, profileDir)
                }

                runMode == RunMode.Ebpf -> {
                    userOverrides +
                        listOfNotNull(
                            EbpfOverride.materialize(
                                EbpfOverride.Config(bypassCn = store.ebpfBypassCn),
                                profileDir,
                            )
                        )
                }

                else -> {
                    userOverrides
                }
            }
        val overrideSpecs =
            if (runMode == RunMode.Ebpf) modeOverrides else modeOverrides + GlobalUaOverride.materialize(profileDir)
        return RuntimeSpec(
            profileUuid = profile.uuid.toString(),
            profileName = profile.name,
            profileDir = profileDir.absolutePath,
            ageSecretKey = profile.ageSecretKey?.trim()?.takeIf { it.isNotEmpty() },
            overrideSpecs = overrideSpecs,
            runMode = runMode,
            // eBPF keeps the profile authoritative; Root Tun only skips patches for disable-all.
            skipRuntimePatches = skipRuntimePatches,
            preview = preview,
        )
    }

    private fun buildTunConfig(): TunConfig {
        val access = resolveTunAccessControl()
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
    private fun resolveTunAccessControl(): TunAccessControl {
        val self = context.applicationInfo.uid
        val allUsers = resolveIncludeAndroidUsers()
        return when (store.accessControlMode) {
            AccessControlMode.AcceptAll -> {
                TunAccessControl(includeAndroidUser = allUsers)
            }

            AccessControlMode.AcceptSelected -> {
                TunAccessControl(includeUid = (resolveSelectedUids(excludeUid = self) + self).distinct().sorted())
            }

            AccessControlMode.RejectSelected -> {
                TunAccessControl(excludeUid = resolveSelectedUids(excludeUid = self), includeAndroidUser = allUsers)
            }

            // Whitelist only ourselves ⇒ no other app is ever routed into the tun.
            AccessControlMode.RejectAll -> {
                TunAccessControl(includeUid = listOf(self))
            }
        }
    }

    private fun resolveSelectedUids(excludeUid: Int): List<Int> {
        val selectedPackages =
            store.accessControlPackages
                .mapNotNull { parseUserPackageSpec(it, currentAndroidUserId())?.key }
                .toSet()
        if (selectedPackages.isEmpty()) return emptyList()
        val rootUidMap = RootPackageShell.queryPackageUidMap(selectedPackages)
        val resolvedUids = ArrayList<Int>(selectedPackages.size)
        val unresolvedPackages = ArrayList<String>()
        for (pkgKey in selectedPackages) {
            val uid = rootUidMap?.get(pkgKey) ?: resolvePackageUid(pkgKey)
            if (uid == null) {
                unresolvedPackages += pkgKey
            } else if (uid != excludeUid) {
                resolvedUids += uid
            }
        }
        check(unresolvedPackages.isEmpty()) {
            "Unable to resolve access-control UID(s) for ${unresolvedPackages.sorted().joinToString()}; " +
                "grant root access or remove stale selections."
        }
        return resolvedUids.distinct().sorted()
    }

    /**
     * Empty list means "all Android users": TunOverride omits include-android-user and sing-tun does not install
     * per-user ExcludeUID ranges. The old hard-coded default [0, 10] only kept owner + work-profile traffic and
     * silently dropped every other multi-user profile.
     */
    private fun resolveIncludeAndroidUsers(): List<Int> {
        val users = networkSettings.tunIncludeAndroidUser.value
        if (users == LEGACY_INCLUDE_ANDROID_USERS) {
            networkSettings.tunIncludeAndroidUser.set(emptyList())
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
        // Pre-fix default that only covered owner + common work-profile id.
        private val LEGACY_INCLUDE_ANDROID_USERS = listOf(0, 10)
    }

    private fun requireActiveProfile(): Imported {
        val profileId = store.activeProfile ?: error("No active profile selected")
        return ImportedDao.queryByUUID(profileId) ?: error("Active profile metadata not found: $profileId")
    }
}
