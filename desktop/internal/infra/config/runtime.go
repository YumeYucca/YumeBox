// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"errors"

	"github.com/YumeYucca/YumeBox/internal/model"
)

// PrepareConfig applies the app-owned runtime fields directly to the compiled
// profile.
func PrepareConfig(cfg map[string]any, settings model.Settings, endpoint, secret string) error {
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
	if tunnel.MTU < 1280 || tunnel.MTU > 9000 || (tunnel.Stack != "gvisor" && tunnel.Stack != "mixed" && tunnel.Stack != "system") {
		return errors.New("无效的 TUN 协议栈或 MTU")
	}
	cfg["ipv6"] = tunnel.IPv6
	cfg["tun"] = map[string]any{
		"enable":                true,
		"stack":                 tunnel.Stack,
		"auto-route":            true,
		"auto-detect-interface": true,
		"mtu":                   tunnel.MTU,
	}
	return nil
}
