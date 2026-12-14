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

package com.github.yumeyucca.yumebox.data.store

import com.github.yumeyucca.yumebox.core.model.RunMode
import com.github.yumeyucca.yumebox.core.model.TunConfig
import com.github.yumeyucca.yumebox.core.model.TunDnsMode
import com.github.yumeyucca.yumebox.data.model.AccessControlImportStrategy
import com.github.yumeyucca.yumebox.data.model.AccessControlMode
import com.github.yumeyucca.yumebox.data.model.AccessControlSortMode
import com.github.yumeyucca.yumebox.data.model.TunStack
import com.github.yumeyucca.yumebox.data.model.WifiAutomationFallbackAction
import com.github.yumeyucca.yumebox.data.model.WifiAutomationRule
import com.tencent.mmkv.MMKV
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.serialization.decodeFromString
import kotlinx.serialization.encodeToString

/** The Tun knobs the network-settings screens render as one group. */
data class TunOptionsSnapshot(
    val ifName: String = TunConfig.DefaultIfName,
    val mtu: Int = TunConfig.DefaultMtu,
    val stack: TunStack = TunStack.Mips,
    val autoRoute: Boolean = true,
    val strictRoute: Boolean = false,
    val autoRedirect: Boolean = true,
    val dnsMode: TunDnsMode = TunDnsMode.RedirHost,
    val enableIPv6: Boolean = false,
)

/** Every network/Tun setting the settings screens need, emitted as one value. */
data class NetworkSettingsSnapshot(
    val runMode: RunMode = RunMode.VpnService,
    val bypassPrivateNetwork: Boolean = true,
    val dnsHijack: Boolean = true,
    val allowBypass: Boolean = true,
    val enableIPv6: Boolean = false,
    val systemProxy: Boolean = true,
    val disableAllOverride: Boolean = false,
    val accessControlMode: AccessControlMode = AccessControlMode.ALLOW_ALL,
    val tun: TunOptionsSnapshot = TunOptionsSnapshot(),
)

class NetworkSettingsStore(externalMmkv: MMKV) : MMKVPreference(externalMmkv = externalMmkv) {
    companion object {
        const val MMKV_ID = "network_settings"

        /**
         * The process-wide instance.
         *
         * Every property above caches a `MutableStateFlow` per store instance, so a second `NetworkSettingsStore` over
         * the same MMKV file silently splits notifications: a write through one instance never reaches a screen
         * collecting the other. Code that cannot receive Koin injection (Android services, runtime factories) uses this
         * instance; Koin binds the same object.
         */
        val shared: NetworkSettingsStore by lazy {
            NetworkSettingsStore(MMKVProvider().getMMKV(MMKV_ID))
        }
    }

    // Run mode selected in the UI (VpnService / Tun).
    val runMode by enumFlow(RunMode.VpnService)

    val bypassPrivateNetwork by boolFlow(true)
    val dnsHijack by boolFlow(true)
    val allowBypass by boolFlow(true)
    val enableIPv6 by boolFlow(false)
    val systemProxy by boolFlow(true)

    // All modes: drop the user override chain. Root Tun additionally skips mode geometry
    // injection and compiler runtime patches (skipRuntimePatches).
    val disableAllOverride by boolFlow(false)

    // Network stack for both Root Tun and VpnService. Defaults to mips, the core's own default.
    // VpnService cannot attach System/Mixed to its app-owned fd, so the start path maps those onto
    // gVisor.
    val tunStack by enumFlow(TunStack.Mips)
    val tunRouteExcludeAddress by stringListFlow(emptyList())
    val tunIfName by strFlow(TunConfig.DefaultIfName)
    val tunMtu by intFlow(TunConfig.DefaultMtu)
    val tunAutoRoute by boolFlow(true)

    // strict-route off (can black-hole traffic); auto-redirect on — it carries the app TCP egress.
    val tunStrictRoute by boolFlow(false)
    val tunAutoRedirect by boolFlow(true)

    // Empty: omit include-android-user so the core includes every Android user automatically.
    val tunIncludeAndroidUser by intListFlow(emptyList())

    // redir-host is the reliable default (real IPs, no fake-ip pool/filter to get wrong); fake-ip
    // stays selectable.
    val tunDnsMode by enumFlow(TunDnsMode.RedirHost)
    val tunFakeIpRange by strFlow(TunConfig.DefaultFakeIpRange)
    val tunFakeIpRange6 by strFlow(TunConfig.DefaultFakeIpRange6)

    val accessControlMode by enumFlow(AccessControlMode.ALLOW_ALL)
    val accessControlPackages by stringSetFlow(emptySet())
    val accessControlSelectedFirst by boolFlow(true)
    val accessControlShowSystemApps by boolFlow(false)
    val accessControlSortMode by enumFlow(AccessControlSortMode.LABEL)
    val accessControlImportStrategy by enumFlow(AccessControlImportStrategy.MERGE)

    // Wi-Fi SSIDs are location-sensitive on Android. This state is only enabled after the user
    // explicitly completes the location-permission flow from the Wi-Fi automation screen.
    val wifiAutomationEnabled by boolFlow(false)
    val wifiAutomationLocationRequested by boolFlow(false)
    val wifiAutomationRules: Preference<List<WifiAutomationRule>> by
        jsonListFlow(
            default = emptyList(),
            decode = { source -> decodeFromString<List<WifiAutomationRule>>(source) },
            encode = { rules -> encodeToString(rules) },
        )

    // These explicitly cover physical Wi-Fi transport changes. They intentionally default to
    // Keep so enabling SSID automation never changes behavior outside the user's rules.
    val wifiAutomationOtherWifiAction by enumFlow(WifiAutomationFallbackAction.Keep)
    val wifiAutomationNoWifiAction by enumFlow(WifiAutomationFallbackAction.Keep)

    // Empty string means "do not switch" when the corresponding fallback action is Start.
    val wifiAutomationOtherWifiProfileUuid by strFlow("")
    val wifiAutomationNoWifiProfileUuid by strFlow("")

    /** The current snapshot, for state holders that need a synchronous initial value. */
    fun initialSnapshot(): NetworkSettingsSnapshot =
        NetworkSettingsSnapshot(
            runMode = runMode.value,
            bypassPrivateNetwork = bypassPrivateNetwork.value,
            dnsHijack = dnsHijack.value,
            allowBypass = allowBypass.value,
            enableIPv6 = enableIPv6.value,
            systemProxy = systemProxy.value,
            disableAllOverride = disableAllOverride.value,
            accessControlMode = accessControlMode.value,
            tun =
                TunOptionsSnapshot(
                    ifName = tunIfName.value,
                    mtu = tunMtu.value,
                    stack = tunStack.value,
                    autoRoute = tunAutoRoute.value,
                    strictRoute = tunStrictRoute.value,
                    autoRedirect = tunAutoRedirect.value,
                    dnsMode = tunDnsMode.value,
                    enableIPv6 = enableIPv6.value,
                ),
        )

    /**
     * One reactive view over every network/Tun setting. The screens aggregate this instead of nesting `combine` calls
     * over individual preferences, so adding a setting cannot silently leave a screen one field behind.
     */
    fun snapshotFlow(): Flow<NetworkSettingsSnapshot> =
        combine(
            combine(
                runMode.state,
                bypassPrivateNetwork.state,
                dnsHijack.state,
                allowBypass.state,
                enableIPv6.state,
            ) { mode, bypassPrivate, dns, allow, ipv6 ->
                BaseSnapshot(mode, bypassPrivate, dns, allow, ipv6)
            },
            combine(systemProxy.state, disableAllOverride.state, accessControlMode.state) { proxy, disableAll, access ->
                ProxySnapshot(proxy, disableAll, access)
            },
            combine(
                tunIfName.state,
                tunMtu.state,
                tunStack.state,
                tunAutoRoute.state,
                tunStrictRoute.state,
            ) { ifName, mtu, stack, autoRoute, strictRoute ->
                TunSnapshot(ifName, mtu, stack, autoRoute, strictRoute)
            },
            combine(tunAutoRedirect.state, tunDnsMode.state) { autoRedirect, dnsMode ->
                TunExtra(autoRedirect, dnsMode)
            },
        ) { base, proxy, tun, extra ->
            NetworkSettingsSnapshot(
                runMode = base.runMode,
                bypassPrivateNetwork = base.bypassPrivateNetwork,
                dnsHijack = base.dnsHijack,
                allowBypass = base.allowBypass,
                enableIPv6 = base.enableIPv6,
                systemProxy = proxy.systemProxy,
                disableAllOverride = proxy.disableAllOverride,
                accessControlMode = proxy.accessControlMode,
                tun =
                    TunOptionsSnapshot(
                        ifName = tun.ifName,
                        mtu = tun.mtu,
                        stack = tun.stack,
                        autoRoute = tun.autoRoute,
                        strictRoute = tun.strictRoute,
                        autoRedirect = extra.autoRedirect,
                        dnsMode = extra.dnsMode,
                        enableIPv6 = base.enableIPv6,
                    ),
            )
        }

    private data class BaseSnapshot(
        val runMode: RunMode,
        val bypassPrivateNetwork: Boolean,
        val dnsHijack: Boolean,
        val allowBypass: Boolean,
        val enableIPv6: Boolean,
    )

    private data class ProxySnapshot(
        val systemProxy: Boolean,
        val disableAllOverride: Boolean,
        val accessControlMode: AccessControlMode,
    )

    private data class TunSnapshot(
        val ifName: String,
        val mtu: Int,
        val stack: TunStack,
        val autoRoute: Boolean,
        val strictRoute: Boolean,
    )

    private data class TunExtra(
        val autoRedirect: Boolean,
        val dnsMode: TunDnsMode,
    )
}
