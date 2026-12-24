// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package config

import (
	"runtime"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// PrepareConfig applies the app-owned runtime fields directly to the compiled
// profile.
func PrepareConfig(cfg map[string]any, settings model.Settings, endpoint, secret string) error {
	profileTun, _ := cfg["tun"].(map[string]any)
	for _, key := range []string{
		"port", "socks-port", "redir-port", "tproxy-port", "ss-config", "vmess-config",
		"tcptun-config", "udptun-config", "tuic-server", "listeners", "tunnels",
		"external-controller-tls", "external-controller-unix", "external-controller-pipe",
		"external-ui", "external-ui-url", "external-doh-server", "external-controller-cors",
		"tun", "ebpf", "iptables", "routing-mark", "interface-name", "geox-url",
		"global-client-fingerprint", "tls", "authentication", "hosts-file", "profile",
	} {
		delete(cfg, key)
	}
	cfg["allow-lan"] = false
	cfg["bind-address"] = "127.0.0.1"
	cfg["external-controller"] = endpoint
	cfg["secret"] = secret
	cfg["geo-auto-update"] = false
	cfg["tun"] = map[string]any{"enable": false}
	cfg["mixed-port"] = settings.Port
	// Collect process names even when no routing rule needs them. Respect
	// profiles that explicitly restrict or disable process discovery.
	if _, specified := cfg["find-process-mode"]; !specified {
		cfg["find-process-mode"] = "always"
	}
	if settings.RoutingMode != "" {
		cfg["mode"] = settings.RoutingMode
	}
	if ntp, ok := cfg["ntp"].(map[string]any); ok {
		ntp["enable"] = false
	}
	if !model.UsesTun(settings.Network) {
		return nil
	}
	tunnel := settings.Tunnel
	// Only inherit the editable fields. The service repeats this validation
	// on the JSON payload and never forwards arbitrary profile TUN options.
	if tunnel.Device == "" {
		tunnel.Device, _ = profileTun["device"].(string)
	}
	if tunnel.MTU == 0 {
		switch mtu := profileTun["mtu"].(type) {
		case int:
			tunnel.MTU = mtu
		case float64:
			if float64(int(mtu)) == mtu {
				tunnel.MTU = int(mtu)
			}
		}
	}
	if tunnel.DNSHijack == "" {
		tunnel.DNSHijack = profileList(profileTun["dns-hijack"])
	}
	if tunnel.RouteExclude == "" {
		tunnel.RouteExclude = profileList(profileTun["route-exclude-address"])
	}
	if err := tunnel.Validate(); err != nil {
		return err
	}
	cfg["ipv6"] = tunnel.IPv6
	tun := map[string]any{
		"enable":                true,
		"stack":                 tunnel.Stack,
		"auto-route":            tunnel.AutoRoute,
		"auto-detect-interface": tunnel.AutoDetectInterface,
		"strict-route":          tunnel.StrictRoute,
	}
	if tunnel.Device != "" {
		tun["device"] = tunnel.Device
	}
	if tunnel.MTU != 0 {
		tun["mtu"] = tunnel.MTU
	}
	if dns := model.NetworkList(tunnel.DNSHijack); len(dns) != 0 {
		tun["dns-hijack"] = dns
	}
	if exclude := model.NetworkList(tunnel.RouteExclude); len(exclude) != 0 {
		tun["route-exclude-address"] = exclude
	}
	if runtime.GOOS == "linux" {
		tun["auto-redirect"] = tunnel.AutoRoute && tunnel.AutoRedirect
	}
	cfg["tun"] = tun
	return nil
}

func profileList(value any) string {
	switch items := value.(type) {
	case string:
		return items
	case []string:
		return strings.Join(items, ",")
	case []any:
		var list strings.Builder
		for _, item := range items {
			if s, ok := item.(string); ok {
				if list.Len() != 0 {
					list.WriteByte(',')
				}
				list.WriteString(s)
			}
		}
		return list.String()
	}
	return ""
}
