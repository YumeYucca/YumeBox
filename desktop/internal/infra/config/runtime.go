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
	"errors"
	"fmt"
	"net/netip"
	"runtime"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// Build a sparse patch, never a replacement profile.
func overrideFields(settings model.Settings, enabled bool) (map[string]any, error) {
	cfg := make(map[string]any)
	o := settings.Overrides
	if o.Port {
		if settings.Port < 1 || settings.Port > 65535 {
			return nil, errors.New("混合端口超出范围")
		}
		cfg["mixed-port"] = settings.Port
	}
	if o.LAN {
		cfg["allow-lan"] = settings.AllowLAN
	}
	if o.Mode && settings.RoutingMode != "" {
		cfg["mode"] = settings.RoutingMode
	}
	tun := make(map[string]any)
	if o.Tun {
		enabled = model.UsesTun(settings.Network)
		tun["enable"] = enabled
		cfg["tun"] = tun
	}
	if !o.Tunnel || !enabled {
		return cfg, nil
	}
	t := settings.Tunnel
	if err := t.Validate(); err != nil {
		return nil, err
	}
	cfg["tun"] = tun
	cfg["ipv6"] = t.IPv6
	tun["stack"] = t.Stack
	tun["auto-route"] = t.AutoRoute
	tun["auto-detect-interface"] = t.AutoDetectInterface
	tun["strict-route"] = t.StrictRoute
	if runtime.GOOS == "linux" {
		tun["auto-redirect"] = t.AutoRoute && t.AutoRedirect
	}
	if t.Device != "" {
		tun["device"] = t.Device
	}
	if t.MTU != 0 {
		tun["mtu"] = t.MTU
	}
	if dns := model.NetworkList(t.DNSHijack); len(dns) != 0 {
		tun["dns-hijack"] = dns
	}
	if exclude := model.NetworkList(t.RouteExclude); len(exclude) != 0 {
		tun["route-exclude-address"] = exclude
	}
	return cfg, nil
}

// Probe a concrete local interface when the profile restricts the listener.
// Leave wildcard binds and a disabled LAN listener on the default loopback.
func MixedHost(cfg map[string]any) string {
	bind, _ := cfg["bind-address"].(string)
	if cfg["allow-lan"] == true {
		if ip, err := netip.ParseAddr(strings.Trim(bind, "[]")); err == nil {
			if ip == netip.IPv6Unspecified() {
				return "::1"
			}
			if !ip.IsUnspecified() {
				return ip.Unmap().String()
			}
		}
	}
	return "127.0.0.1"
}

// A missing mixed listener is valid for an IPC-only core.
func RuntimeNetwork(cfg map[string]any) (int, bool, error) {
	var port int
	switch v := cfg["mixed-port"].(type) {
	case nil:
	case int:
		port = v
	case float64:
		if v != float64(int(v)) {
			return 0, false, errors.New("混合端口超出范围")
		}
		port = int(v)
	default:
		return 0, false, errors.New("混合端口超出范围")
	}
	if port < 0 || port > 65535 {
		return 0, false, errors.New("混合端口超出范围")
	}
	tun, _ := cfg["tun"].(map[string]any)
	return port, nativeEnabled(tun["enable"]), nil
}

// Both launch paths reserve the unauthenticated local IPC endpoint. Fail
// before starting the process if a profile would redirect it or cause an
// unlink on a caller-supplied path. HTTP, TLS and CORS stay independent.
func ValidateRuntime(cfg map[string]any) error {
	for _, key := range []string{"external-controller-unix", "external-controller-pipe"} {
		if v := cfg[key]; v != nil && v != "" {
			return fmt.Errorf("内核监听地址无效: %s", key)
		}
	}
	// Reject unsafe local key references instead of silently stripping them.
	check := func(raw any) error {
		list, _ := raw.([]any)
		for _, entry := range list {
			item, _ := entry.(map[string]any)
			kind, _ := item["type"].(string)
			for _, key := range []string{"ca", "certificate", "private-key"} {
				if key == "private-key" && strings.EqualFold(kind, "wireguard") {
					continue
				}
				v, _ := item[key].(string)
				if v != "" && !strings.HasPrefix(strings.TrimSpace(v), "-----BEGIN ") {
					return fmt.Errorf("内核配置无效: proxies.%s", key)
				}
			}
		}
		return nil
	}
	if err := check(cfg["proxies"]); err != nil {
		return err
	}
	providers, _ := cfg["proxy-providers"].(map[string]any)
	for _, raw := range providers {
		item, _ := raw.(map[string]any)
		if err := check(item["payload"]); err != nil {
			return err
		}
	}
	return nil
}
