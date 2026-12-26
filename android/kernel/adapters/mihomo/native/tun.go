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
	"github.com/metacubex/mihomo/listener/sing_tun"
)

// configureTun attaches Android's device without replacing the profile's TUN policy.
func configureTun(cfg *config.Config, opts options) error {
	prefix4, prefix6, err := splitGatewayPrefixes(opts.gateway)
	if err != nil {
		return err
	}
	if len(prefix4) == 0 {
		return fmt.Errorf("gateway %q has no IPv4 prefix", opts.gateway)
	}
	tun := &cfg.General.Tun
	if opts.dns != "" {
		if !cfg.DNS.Enable {
			return fmt.Errorf("--dns requires dns.enable in the profile")
		}
		targets, err := splitDNSHijack(opts.dns)
		if err != nil {
			return err
		}
		tun.DNSHijack = targets
	}

	tun.Enable = true
	tun.Device = sing_tun.InterfaceName
	tun.MTU = 1500 // matches VpnService.Builder
	tun.Inet4Address = prefix4
	tun.Inet6Address = prefix6
	tun.FileDescriptor = opts.tunFd
	tun.AutoRoute = false
	tun.AutoRedirect = false
	tun.AutoDetectInterface = false // VpnService protects outgoing core sockets
	tun.NoGatewayDNSHijack = true

	return nil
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
