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

import android.app.PendingIntent
import android.content.Intent
import android.net.ConnectivityManager
import android.net.IpPrefix
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.net.ProxyInfo
import android.net.VpnService
import android.os.Build
import com.github.yumeyucca.yumebox.common.util.currentAndroidUserId
import com.github.yumeyucca.yumebox.common.util.parseUserPackageSpec
import com.github.yumeyucca.yumebox.runtime.api.Components
import com.github.yumeyucca.yumebox.runtime.service.R
import com.github.yumeyucca.yumebox.runtime.service.config.AccessControlMode
import com.github.yumeyucca.yumebox.runtime.service.config.ServiceStore
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.core.VpnTunnel
import com.github.yumeyucca.yumebox.runtime.service.log.RuntimeLog
import com.github.yumeyucca.yumebox.runtime.service.util.buildIncludedRoutesFromExcludedCidrs
import com.github.yumeyucca.yumebox.runtime.service.util.parseCIDR
import java.net.InetAddress

class VpnTunTransport(
    private val vpnService: VpnService,
    private val store: ServiceStore = ServiceStore(),
) {
    private val log = RuntimeLog.writer(vpnService, RuntimeLog.Source.LocalTun)
    private val core = CoreProcess(vpnService)
    private val connectivity = vpnService.getSystemService(ConnectivityManager::class.java)
    private var underlyingNetworkCallback: ConnectivityManager.NetworkCallback? = null

    /** Blocking: reaps any previous core, establishes the tun and forks the child with [runtime]. */
    fun start(runtime: LoadedRuntime) {
        log.i(RuntimeLog.Type.Transport, "start begin")
        core.startVpn(
            config = runtime.config,
            stack = store.tunStack.forVpnService().toCoreStack(),
            openTunnel = { openTunnel(runtime.config) },
        )
        trackUnderlyingNetworks()
        log.i(RuntimeLog.Type.Transport, "success: tun attached and core launched")
    }

    private fun openTunnel(config: String): VpnTunnel =
        with(vpnService.Builder()) {
            val ipv6 = store.allowIpv6
            addAddress(TUN_GATEWAY, TUN_SUBNET_PREFIX)
            if (ipv6) addAddress(TUN_GATEWAY6, TUN_SUBNET_PREFIX6)

            configureRoutes(ipv6)
            configurePerAppRouting()

            setBlocking(false)
            setMtu(TUN_MTU)
            setSession("YumeBox")
            addDnsServer(TUN_DNS)
            if (ipv6) addDnsServer(TUN_DNS6)
            setConfigureIntent(
                PendingIntent.getActivity(
                    vpnService,
                    R.id.nf_vpn_status,
                    Intent()
                        .setComponent(Components.PROXY_SHEET_ACTIVITY)
                        .addFlags(
                            Intent.FLAG_ACTIVITY_NEW_TASK or
                                Intent.FLAG_ACTIVITY_SINGLE_TOP or
                                Intent.FLAG_ACTIVITY_NO_ANIMATION
                        ),
                    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
                )
            )
            if (store.allowBypass) allowBypass()

            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                setMetered(false)
                // Apps that honour the system proxy rather than only the tun still reach the core.
                if (store.systemProxy) {
                    httpProxyPort(config)?.let { port ->
                        setHttpProxy(ProxyInfo.buildDirectProxy("127.0.0.1", port, httpProxyExclusionList))
                    }
                }
            }

            VpnTunnel(
                fd = establish()?.detachFd() ?: error("Establish VPN rejected by system"),
                gateway = "$TUN_GATEWAY/$TUN_SUBNET_PREFIX" + if (ipv6) ",$TUN_GATEWAY6/$TUN_SUBNET_PREFIX6" else "",
                dns = if (store.dnsHijacking) NET_ANY else TUN_DNS + if (ipv6) ",$TUN_DNS6" else "",
            )
        }

    /**
     * Route table: explicit config route excludes win (native excludeRoute on API 33+, computed included routes below),
     * then the private-network bypass list, otherwise route everything. Every partial table also routes the tun DNS
     * address.
     */
    private fun VpnService.Builder.configureRoutes(ipv6: Boolean) {
        val excludes = store.tunRouteExcludeAddress.map(String::trim).filter(String::isNotEmpty)
        when {
            excludes.isNotEmpty() && Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU -> {
                addRoute(NET_ANY, 0)
                if (ipv6) addRoute(NET_ANY6, 0)
                excludes.map(::parseCIDR).forEach {
                    try {
                        excludeRoute(IpPrefix(InetAddress.getByName(it.ip), it.prefix))
                    } catch (_: Throwable) {}
                }
            }
            excludes.isNotEmpty() -> {
                val routes = buildIncludedRoutesFromExcludedCidrs(excludes, includeIpv6 = ipv6)
                routes.ipv4.forEach { addRoute(it.ip, it.prefix) }
                if (ipv6) routes.ipv6.forEach { addRoute(it.ip, it.prefix) }
            }
            store.bypassPrivateNetwork -> {
                addRoutes(R.array.bypass_private_route)
                if (ipv6) addRoutes(R.array.bypass_private_route6)
            }
            else -> {
                addRoute(NET_ANY, 0)
                if (ipv6) addRoute(NET_ANY6, 0)
                return
            }
        }
        addRoute(TUN_DNS, 32)
        if (ipv6) addRoute(TUN_DNS6, 128)
    }

    private fun VpnService.Builder.addRoutes(cidrArray: Int) {
        vpnService.resources.getStringArray(cidrArray).map(::parseCIDR).forEach { addRoute(it.ip, it.prefix) }
    }

    /** Core sockets are protected individually; the app's own traffic must stay in the VPN. */
    private fun VpnService.Builder.configurePerAppRouting() {
        val self = vpnService.packageName
        val currentUserId = currentAndroidUserId()
        val currentUserPackages =
            store.accessControlPackages
                .mapNotNull { parseUserPackageSpec(it, currentUserId) }
                .filter { it.userId == currentUserId }
                .mapTo(linkedSetOf()) { it.packageName }
        log.i(RuntimeLog.Type.Transport, "per-app routing: ui mode=${store.accessControlMode}")
        when (store.accessControlMode) {
            AccessControlMode.AcceptAll,
            AccessControlMode.RejectAll -> Unit

            AccessControlMode.AcceptSelected ->
                (currentUserPackages + self).forEach {
                    try {
                        addAllowedApplication(it)
                    } catch (_: Throwable) {}
                }

            AccessControlMode.RejectSelected -> {
                (currentUserPackages - self).forEach {
                    try {
                        addDisallowedApplication(it)
                    } catch (_: Throwable) {}
                }
            }
        }
    }

    /** The core's HTTP proxy port from the compiled config (mixed-port preferred, else http port). */
    private fun httpProxyPort(config: String): Int? =
        portFromConfig(config, "mixed-port") ?: portFromConfig(config, "port")

    private fun portFromConfig(config: String, key: String): Int? =
        config
            .lineSequence()
            .map(String::trimStart)
            .firstOrNull { it.startsWith("$key:") }
            ?.substringAfter("$key:")
            ?.trim()
            ?.toIntOrNull()
            ?.takeIf { it in 1..65535 }

    /** Blocking: SIGTERM with a grace period, then SIGKILL. */
    fun stop() {
        underlyingNetworkCallback?.let { callback ->
            try {
                connectivity?.unregisterNetworkCallback(callback)
            } catch (_: Throwable) {}
        }
        underlyingNetworkCallback = null
        core.stop()
    }

    /**
     * Before API 29 a VPN does not follow default-network switches on its own; re-declaring "use the default network"
     * on every change keeps the tun's egress from sticking to a dead link.
     */
    private fun trackUnderlyingNetworks() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q || underlyingNetworkCallback != null) {
            return
        }
        val callback =
            object : ConnectivityManager.NetworkCallback() {
                override fun onAvailable(network: Network) = resetUnderlyingNetworks()

                override fun onLosing(network: Network, maxMsToLive: Int) = resetUnderlyingNetworks()

                override fun onLost(network: Network) = resetUnderlyingNetworks()

                override fun onLinkPropertiesChanged(
                    network: Network,
                    linkProperties: LinkProperties,
                ) = resetUnderlyingNetworks()
            }
        val request =
            NetworkRequest.Builder()
                .addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)
                .addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
                .addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_RESTRICTED)
                .build()
        runCatching { connectivity?.registerNetworkCallback(request, callback) }
            .onSuccess { underlyingNetworkCallback = callback }
    }

    private fun resetUnderlyingNetworks() {
        vpnService.setUnderlyingNetworks(null)
    }

    private companion object {
        // Keep in lockstep with the core's tun MTU (native/tun/tun.go). 1500 is the standard value;
        // a jumbo 9000 MTU broke path-MTU on some paths, so both sides pin 1500.
        private const val TUN_MTU = 1500
        private const val TUN_SUBNET_PREFIX = 30
        private const val TUN_GATEWAY = "172.19.0.1"
        private const val TUN_SUBNET_PREFIX6 = 126
        private const val TUN_GATEWAY6 = "fdfe:dcba:9876::1"
        private const val TUN_PORTAL = "172.19.0.2"
        private const val TUN_PORTAL6 = "fdfe:dcba:9876::2"
        private const val TUN_DNS = TUN_PORTAL
        private const val TUN_DNS6 = TUN_PORTAL6
        private const val NET_ANY = "0.0.0.0"
        private const val NET_ANY6 = "::"

        private val httpProxyExclusionList =
            listOf(
                "localhost",
                "*.local",
                "127.*",
                "10.*",
                "172.16.*",
                "172.17.*",
                "172.18.*",
                "172.19.*",
                "172.2*",
                "172.30.*",
                "172.31.*",
                "192.168.*",
                "*zhihu.com",
                "*zhimg.com",
                "*jd.com",
                "100ime-iat-api.xfyun.cn",
                "*360buyimg.com",
            )
    }
}
