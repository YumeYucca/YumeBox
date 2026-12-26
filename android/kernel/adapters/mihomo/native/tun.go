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
	"fmt"
	"net"
	"net/netip"
	"strings"

	"github.com/metacubex/mihomo/config"
	C "github.com/metacubex/mihomo/constant"
	LC "github.com/metacubex/mihomo/listener/config"
	"github.com/metacubex/mihomo/listener/sing_tun"
)

// configureTun injects the VpnService TUN fd into the parsed config before ApplyConfig. Routes
// and the portal address are the VpnService.Builder's business; the core only needs the gateway
// prefixes and the DNS hijack targets.
func configureTun(cfg *config.Config, opts options) error {
	prefix4, prefix6, err := splitGatewayPrefixes(opts.gateway)
	if err != nil {
		return err
	}
	if len(prefix4) == 0 {
		return fmt.Errorf("gateway %q has no IPv4 prefix", opts.gateway)
	}
	if opts.configPassthrough {
		// Attach Android's device without replacing DNS hijack, stack, or other profile options.
		tun := &cfg.General.Tun
		tun.Enable = true
		tun.Device = sing_tun.InterfaceName
		tun.AutoRoute = false
		tun.AutoDetectInterface = false
		tun.Inet4Address = prefix4
		tun.Inet6Address = prefix6
		tun.MTU = 1500
		tun.FileDescriptor = opts.tunFd
		return nil
	}
	targets, err := splitDNSHijack(opts.dns)
	if err != nil {
		return err
	}

	cfg.General.Tun = LC.Tun{
		Enable:    true,
		Device:    sing_tun.InterfaceName,
		Stack:     vpnTunStack(opts.stack),
		DNSHijack: targets,
		AutoRoute: false, // routes are set by the VpnService.Builder
		// Core sockets are protected through the launcher, so the TUN must not pick an interface.
		AutoDetectInterface: false,
		Inet4Address:        prefix4,
		Inet6Address:        prefix6,
		MTU:                 1500,
		FileDescriptor:      opts.tunFd,
	}

	return nil
}

// vpnTunStack maps the launcher --stack flag onto a TUNStack after config.Parse. Unknown names
// (including mips on a core that has not added it yet) fall back to gVisor so YAML never has
// to carry a value Parse would reject. System/Mixed need a kernel TUN this fd path does not have.
func vpnTunStack(name string) C.TUNStack {
	var stack C.TUNStack
	if err := stack.UnmarshalText([]byte(strings.TrimSpace(name))); err != nil {
		return C.TunGvisor
	}
	switch stack {
	case C.TunSystem, C.TunMixed:
		return C.TunGvisor
	default:
		return stack
	}
}

// splitGatewayPrefixes parses "172.19.0.1/30" or "172.19.0.1/30,fdfe:dcba:9876::1/126" into
// per-family prefix lists.
func splitGatewayPrefixes(gateway string) (prefix4, prefix6 []netip.Prefix, err error) {
	for entry := range strings.SplitSeq(gateway, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			return nil, nil, err
		}
		if prefix.Addr().Is4() {
			prefix4 = append(prefix4, prefix)
		} else {
			prefix6 = append(prefix6, prefix)
		}
	}
	return prefix4, prefix6, nil
}

// splitDNSHijack turns "172.19.0.2" or "172.19.0.2,fdfe:dcba:9876::2" into host:53 targets.
// "0.0.0.0" is the launcher's wildcard for hijacking every resolver address.
func splitDNSHijack(dns string) ([]string, error) {
	var targets []string
	for entry := range strings.SplitSeq(dns, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		addr, err := netip.ParseAddr(entry)
		if err != nil {
			return nil, fmt.Errorf("invalid dns hijack target %q: %w", entry, err)
		}
		addr = addr.Unmap()
		if addr.Zone() != "" {
			return nil, fmt.Errorf("invalid dns hijack target %q: zone not allowed", entry)
		}
		if targets == nil {
			targets = make([]string, 0, 2)
		}
		targets = append(targets, net.JoinHostPort(addr.String(), "53"))
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("no dns hijack targets")
	}
	return targets, nil
}
