// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
)

// buildRuntimeOverride turns the UI launch parameters into the final override document.
// liboverride merges it after the user's overrides; neither Go nor the core rewrites the result.
func buildRuntimeOverride(settings model.Settings, endpoint, secret string, preview bool) ([]byte, error) {
	doc := map[string]any{
		"external-controller":      endpoint,
		"external-controller-tls":  "",
		"external-controller-unix": "",
		"external-controller-pipe": "",
		"secret":                   secret,
		"mixed-port":               settings.Port,
		"allow-lan":                false,
		"bind-address":             "127.0.0.1",
		"port":                     0,
		"socks-port":               0,
		"redir-port":               0,
		"tproxy-port":              0,
		"dns":                      map[string]any{"listen": ""},
		"global-ua":                profile.ResolveUserAgent(settings.UserAgent),
	}
	if preview {
		doc["mixed-port"] = 0
		doc["listeners"] = []any{}
		doc["tun"] = map[string]any{"enable": false}
		return json.Marshal(doc)
	}
	if settings.Network != model.Tun {
		return json.Marshal(doc)
	}
	tunnel := settings.Tunnel
	if tunnel.MTU < 1280 || tunnel.MTU > 9000 || (tunnel.Stack != "gvisor" && tunnel.Stack != "mixed" && tunnel.Stack != "system") {
		return nil, errors.New("无效的 TUN 协议栈或 MTU")
	}
	dnsMode := tunnel.DNSMode
	if dnsMode == "" {
		dnsMode = "redir-host"
	}
	if dnsMode != "redir-host" && dnsMode != "fake-ip" {
		return nil, errors.New("无效的 TUN DNS 模式")
	}
	name := strings.TrimSpace(tunnel.Name)
	if name == "" {
		name = "Yume"
	}
	hijack := []string{}
	if tunnel.DNS {
		hijack = []string{"any:53"}
		dns := map[string]any{
			"enable":        true,
			"ipv6":          tunnel.IPv6,
			"enhanced-mode": dnsMode,
			"listen":        "",
		}
		if dnsMode == "fake-ip" {
			range4 := strings.TrimSpace(tunnel.FakeIPRange)
			if range4 == "" {
				range4 = "198.18.0.1/16"
			}
			dns["fake-ip-range"] = range4
			if tunnel.IPv6 {
				range6 := strings.TrimSpace(tunnel.FakeIPRange6)
				if range6 == "" {
					range6 = "fc00::/18"
				}
				dns["fake-ip-range6"] = range6
			}
		}
		doc["dns"] = dns
	}
	doc["ipv6"] = tunnel.IPv6
	doc["tun"] = map[string]any{
		"enable":                true,
		"device":                name,
		"stack":                 tunnel.Stack,
		"auto-route":            tunnel.AutoRoute,
		"strict-route":          tunnel.StrictRoute,
		"auto-redirect":         tunnel.AutoRedirect,
		"auto-detect-interface": true,
		"mtu":                   tunnel.MTU,
		"dns-hijack":            hijack,
	}
	return json.Marshal(doc)
}
