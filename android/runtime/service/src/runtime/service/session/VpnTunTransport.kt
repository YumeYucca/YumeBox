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
import android.net.IpPrefix
import android.net.ProxyInfo
import android.net.VpnService
import android.os.Build
import com.github.yumeyucca.yumebox.core.util.YamlCodec
import com.github.yumeyucca.yumebox.core.util.parseUserPackageSpec
import com.github.yumeyucca.yumebox.data.model.AccessControlMode
import com.github.yumeyucca.yumebox.data.store.NetworkSettingsStore
import com.github.yumeyucca.yumebox.runtime.api.RuntimeComponents
import com.github.yumeyucca.yumebox.runtime.api.currentAndroidUserId
import com.github.yumeyucca.yumebox.runtime.service.R
import com.github.yumeyucca.yumebox.runtime.service.core.CoreArtifacts
import com.github.yumeyucca.yumebox.runtime.service.core.CoreProcess
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonProbe
import com.github.yumeyucca.yumebox.runtime.service.core.RootDaemonState
import com.github.yumeyucca.yumebox.runtime.service.core.VpnTunnel
import com.github.yumeyucca.yumebox.runtime.service.log.RuntimeLog
import com.github.yumeyucca.yumebox.runtime.service.util.buildIncludedRoutesFromExcludedCidrs
import com.github.yumeyucca.yumebox.runtime.service.util.parseCIDR
import java.net.InetAddress

class VpnTunTransport(
    private val vpnService: VpnService,
    private val settings: NetworkSettingsStore,
    artifacts: CoreArtifacts,
    private val components: RuntimeComponents,
    rootDaemonState: RootDaemonState,
    rootDaemonProbe: RootDaemonProbe,
) {
    private val log = RuntimeLog.writer(vpnService, RuntimeLog.Source.LocalTun)
    private val core = CoreProcess(vpnService, artifacts, rootDaemonState, rootDaemonProbe)

    /** Blocking: reaps any previous core, establishes the tun and forks the child with [runtime]. */
    fun start(runtime: LoadedRuntime) {
        log.i(RuntimeLog.Type.Transport, "start begin")
        core.startVpn(
            config = runtime.config,
            profileDir = runtime.spec.profileDir,
            controlChannel = settings.controlChannel.value,
            passthrough = runtime.spec.passthrough,
            openTunnel = { openTunnel(runtime) },
        )
        log.i(RuntimeLog.Type.Transport, "success: tun attached and core launched")
    }

    private fun openTunnel(runtime: LoadedRuntime): VpnTunnel =
        with(vpnService.Builder()) {
            val passthrough = runtime.spec.passthrough
            val hijackDns =
                !passthrough &&
                    settings.dnsHijack.value &&
                    (YamlCodec.loadMap(runtime.config)["dns"] as? Map<*, *>)?.get("enable") == true
            val ipv6 = settings.enableIPv6.value
            addAddress(TUN_GATEWAY, TUN_SUBNET_PREFIX)
            if (ipv6) addAddress(TUN_GATEWAY6, TUN_SUBNET_PREFIX6)

            configureRoutes(ipv6, pinVpnDns = hijackDns)
            configurePerAppRouting()

            setBlocking(false)
            setMtu(TUN_MTU)
            setSession("YumeBox")
            if (hijackDns) {
                addDnsServer(TUN_DNS)
                if (ipv6) addDnsServer(TUN_DNS6)
            }
            setConfigureIntent(
                PendingIntent.getActivity(
                    vpnService,
                    R.id.nf_vpn_status,
                    Intent()
                        .setComponent(components.mainActivity)
                        .addFlags(
                            Intent.FLAG_ACTIVITY_NEW_TASK or
                                Intent.FLAG_ACTIVITY_CLEAR_TOP or
                                Intent.FLAG_ACTIVITY_SINGLE_TOP
                        ),
                    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
                )
            )
            if (settings.allowBypass.value) allowBypass()
            setMetered(false)
            if (!passthrough && settings.systemProxy.value) {
                httpProxyPort(runtime.config)?.let { port ->
                    setHttpProxy(ProxyInfo.buildDirectProxy("127.0.0.1", port, httpProxyExclusionList))
                }
            }

            VpnTunnel(
                fd = establish()?.detachFd() ?: error("Establish VPN rejected by system"),
                gateway = "$TUN_GATEWAY/$TUN_SUBNET_PREFIX" + if (ipv6) ",$TUN_GATEWAY6/$TUN_SUBNET_PREFIX6" else "",
                dns = if (hijackDns) NET_ANY else "",
            )
        }

    /**
     * Route table: explicit config route excludes win (native excludeRoute on API 33+, computed included routes below),
     * then the private-network bypass list, otherwise route everything. Partial tables also route the App DNS address
     * when the App advertises one.
     */
    private fun VpnService.Builder.configureRoutes(ipv6: Boolean, pinVpnDns: Boolean) {
        val excludes = settings.tunRouteExcludeAddress.value.map(String::trim).filter(String::isNotEmpty)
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
            settings.bypassPrivateNetwork.value -> {
                addRoutes(R.array.bypass_private_route)
                if (ipv6) addRoutes(R.array.bypass_private_route6)
            }
            else -> {
                addRoute(NET_ANY, 0)
                if (ipv6) addRoute(NET_ANY6, 0)
                return
            }
        }
        if (pinVpnDns) {
            addRoute(TUN_DNS, 32)
            if (ipv6) addRoute(TUN_DNS6, 128)
        }
    }

    private fun VpnService.Builder.addRoutes(cidrArray: Int) {
        vpnService.resources.getStringArray(cidrArray).map(::parseCIDR).forEach { addRoute(it.ip, it.prefix) }
    }

    /** Core sockets are protected individually; the app's own traffic must stay in the VPN. */
    private fun VpnService.Builder.configurePerAppRouting() {
        val self = vpnService.packageName
        val currentUserId = currentAndroidUserId()
        val currentUserPackages =
            settings.accessControlPackages.value
                .mapNotNull { parseUserPackageSpec(it, currentUserId) }
                .filter { it.userId == currentUserId }
                .mapTo(linkedSetOf()) { it.packageName }
        log.i(RuntimeLog.Type.Transport, "per-app routing: ui mode=${settings.accessControlMode.value}")
        when (settings.accessControlMode.value) {
            AccessControlMode.ALLOW_ALL -> Unit

            AccessControlMode.ALLOW_SPECIFIC ->
                (currentUserPackages + self).forEach {
                    try {
                        addAllowedApplication(it)
                    } catch (_: Throwable) {}
                }

            AccessControlMode.DENY_SPECIFIC -> {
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
        core.stop()
    }

    private companion object {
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
