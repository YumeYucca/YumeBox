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

package main

import (
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/metacubex/mihomo/config"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
)

func TestInheritedVPNPreservesProfilePolicy(t *testing.T) {
	profile := []byte(`log-level: warning
ipv6: false
dns:
  enable: false
tun:
  stack: mixed
  mtu: 9000
  auto-route: true
  auto-redirect: true
  auto-detect-interface: true
  endpoint-independent-nat: true
  udp-timeout: 120
  inet4-address: [192.0.2.1/24]
  route-exclude-address: [203.0.113.0/24]
`)
	for _, passthrough := range []bool{false, true} {
		cfg, _, err := parseRuntimeConfig(options{
			mode: "vpn", tunFd: 41, gateway: "172.19.0.1/30,fdfe:dcba:9876::1/126", configPassthrough: passthrough,
		}, profile)
		if err != nil {
			t.Fatal(err)
		}
		tun := cfg.General.Tun
		if !tun.Enable || tun.FileDescriptor != 41 || tun.MTU != 1500 ||
			tun.AutoRoute || tun.AutoRedirect || tun.AutoDetectInterface ||
			!slices.Equal(tun.Inet4Address, []netip.Prefix{netip.MustParsePrefix("172.19.0.1/30")}) ||
			!slices.Equal(tun.Inet6Address, []netip.Prefix{netip.MustParsePrefix("fdfe:dcba:9876::1/126")}) {
			t.Fatalf("passthrough=%t: wrong inherited TUN geometry: %+v", passthrough, tun)
		}
		if tun.Stack != C.TunMixed || !tun.EndpointIndependentNat || tun.UDPTimeout != 120 ||
			!slices.Equal(tun.RouteExcludeAddress, []netip.Prefix{netip.MustParsePrefix("203.0.113.0/24")}) ||
			cfg.General.LogLevel != log.WARNING {
			t.Fatalf("passthrough=%t: profile policy was replaced", passthrough)
		}
		if cfg.DNS.Enable || len(tun.DNSHijack) != 0 || !tun.NoGatewayDNSHijack {
			t.Fatalf("passthrough=%t: Android enabled implicit DNS interception", passthrough)
		}
	}
}

func TestInheritedVPNOnlyChangesExplicitHostOptions(t *testing.T) {
	profile := []byte(`dns:
  enable: true
  nameserver: [1.1.1.1]
tun:
  stack: system
  dns-hijack: [192.0.2.53:53]
`)
	opts := options{mode: "vpn", tunFd: 41, gateway: "172.19.0.1/30"}
	cfg, _, err := parseRuntimeConfig(opts, profile)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.General.Tun.DNSHijack, []string{"192.0.2.53:53"}) {
		t.Fatal("explicit profile hijack was not retained without --dns")
	}
	opts.dns = "0.0.0.0,fdfe:dcba:9876::2"
	cfg, _, err = parseRuntimeConfig(opts, profile)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.General.Tun.Stack != C.TunSystem ||
		!slices.Equal(cfg.General.Tun.DNSHijack, []string{"0.0.0.0:53", "[fdfe:dcba:9876::2]:53"}) {
		t.Fatal("explicit Android options were not honored")
	}
	if _, _, err := parseRuntimeConfig(opts, []byte("dns: {enable: false}")); err == nil || !strings.Contains(err.Error(), "dns.enable") {
		t.Fatalf("--dns without the profile resolver: %v", err)
	}
}

func TestManagedRootTunMergesOnlyExplicitOptions(t *testing.T) {
	opts := options{mode: "tun", tunFd: -1, hasManagedTun: true,
		managedTun: `{"enable":true,"stack":"gvisor","auto-route":false,"strict-route":false,"mtu":1450,"inet4-address":["172.23.1.1/24"]}`}
	profile := []byte(`dns:
  enable: true
  enhanced-mode: redir-host
  nameserver: [1.1.1.1]
tun:
  stack: system
  dns-hijack: [192.0.2.53:53]
  strict-route: true
  udp-timeout: 90
`)
	cfg, _, err := parseRuntimeConfig(opts, profile)
	if err != nil {
		t.Fatal(err)
	}
	tun := cfg.General.Tun
	if !tun.Enable || tun.AutoRoute || !tun.StrictRoute || tun.UDPTimeout != 90 || tun.MTU != 1450 ||
		!slices.Equal(tun.Inet4Address, []netip.Prefix{netip.MustParsePrefix("172.23.1.1/24")}) {
		t.Fatalf("managed merge failed: %+v", tun)
	}
	if tun.Stack != C.TunSystem || !cfg.DNS.Enable || cfg.DNS.EnhancedMode != C.DNSMapping ||
		!slices.Equal(tun.DNSHijack, []string{"192.0.2.53:53"}) {
		t.Fatal("managed merge replaced the profile stack or DNS")
	}

	cfg, _, err = parseRuntimeConfig(opts, []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.General.Tun.Stack != C.TunGvisor || len(cfg.General.Tun.DNSHijack) != 0 || !cfg.General.Tun.NoGatewayDNSHijack || cfg.DNS.Enable {
		t.Fatal("managed TUN without profile policy should use the requested stack fallback without enabling DNS interception")
	}

	cfg, _, err = parseRuntimeConfig(opts, []byte("tun: {enable: true}"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.General.Tun.NoGatewayDNSHijack ||
		!slices.Equal(cfg.General.Tun.DNSHijack, config.DefaultRawConfig().Tun.DNSHijack) {
		t.Fatal("managed options changed DNS defaults for the profile's own active TUN")
	}

	opts.configPassthrough = true
	cfg, _, err = parseRuntimeConfig(opts, []byte("tun: {enable: true, mtu: 1300, stack: mixed}"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.General.Tun.MTU != 1300 || cfg.General.Tun.Stack != C.TunMixed || cfg.General.Tun.NoGatewayDNSHijack {
		t.Fatal("passthrough applied managed settings to the profile's own TUN")
	}
}

func TestManagedRootTunRejectsInvalidOrDNSOptions(t *testing.T) {
	for _, payload := range []string{``, `null`, `[]`, `{}` + `{}`, `{"unknown":true}`, `{"mtu":"secret"}`, `{"dns-hijack":[]}`, `{"dns-mode":"hijack"}`} {
		_, _, err := parseRuntimeConfig(options{
			mode: "tun", tunFd: -1, hasManagedTun: true, managedTun: payload,
		}, []byte("tun: {enable: true}"))
		if err == nil || !strings.Contains(err.Error(), "--managed-tun") || strings.Contains(err.Error(), "secret") {
			t.Errorf("invalid managed JSON %q: %v", payload, err)
		}
	}
}

func TestRuntimeRejectsConflictingTrafficModes(t *testing.T) {
	const namedTun = "listeners: [{name: profile-tun, type: tun}]"
	for _, tc := range []struct {
		opts    options
		profile string
		wantErr string
	}{
		{options{mode: "vpn", tunFd: 41}, namedTun, "inherited TUN descriptor"},
		{options{mode: "vpn", tunFd: 41, configPassthrough: true}, namedTun, "inherited TUN descriptor"},
		{options{mode: "vpn", tunFd: 41}, "listeners: [{name: ebpf-in, type: ebpf}]", "requires eBPF mode"},
		{options{mode: "tun", tunFd: -1}, "{}", "TUN mode requires"},
		{options{mode: "tun", tunFd: -1, hasManagedTun: true, managedTun: `{"enable":true}`}, namedTun, "second TUN"},
		{options{mode: "ebpf", tunFd: -1}, "{}", "eBPF mode requires"},
		{options{mode: "ebpf", tunFd: -1}, "tun: {enable: true}", "tun.enable"},
		{options{mode: "ebpf", tunFd: -1}, namedTun, "named TUN listener"},
	} {
		_, _, err := parseRuntimeConfig(tc.opts, []byte(tc.profile))
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("mode %q profile %q: want %q error, got %v", tc.opts.mode, tc.profile, tc.wantErr, err)
		}
	}
	_, names, err := parseRuntimeConfig(options{mode: "tun", tunFd: -1}, []byte(namedTun))
	if err != nil || !slices.Equal(names, []string{"profile-tun"}) {
		t.Fatalf("root TUN did not use the profile's named listener: %v (%v)", names, err)
	}

	// Validate the mode on all Mihomo channels without needing to start an eBPF device.
	raw := &config.RawConfig{Listeners: []map[string]any{{"name": "profile-ebpf", "type": "ebpf"}}}
	names, err = validateTrafficMode(options{mode: "ebpf", tunFd: -1}, raw)
	if err != nil || !slices.Equal(names, []string{"profile-ebpf"}) {
		t.Fatalf("eBPF mode did not use the profile's named listener: %v (%v)", names, err)
	}
}
