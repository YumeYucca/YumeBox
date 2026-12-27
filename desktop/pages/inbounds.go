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

package pages

import (
	"cmp"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Inbounds separates router interception from standalone Mihomo listeners.
// Empty port strings mean inherit, never an implicit port assignment.
type Inbounds struct {
	Redirect, Detect, Include, Exclude, Bind    string
	ProxyEnabled                                string
	TCPMode, UDPMode, TunRoute                  string
	RouterProxy, LANProxy, IPv4Proxy, IPv6Proxy string
	HTTPPort, SocksPort, RedirPort, TProxyPort  string
}

type inboundForm struct {
	redirect, detect, include, exclude, bind *ui.Signal[string]
	enabled                                  *ui.Signal[string]
	tcp, udp, route                          *ui.Signal[string]
	local, clients, ipv4, ipv6               *ui.Signal[string]
	http, socks, redir, tproxy               *ui.Signal[string]
}

func newInbounds() inboundForm {
	return inboundForm{
		redirect: ui.NewSignal("auto"), detect: ui.NewSignal("auto"), include: ui.NewSignal(""), exclude: ui.NewSignal(""), bind: ui.NewSignal(""),
		enabled: ui.NewSignal("0"),
		tcp:     ui.NewSignal("tproxy"), udp: ui.NewSignal("tproxy"), route: ui.NewSignal("auto"),
		local: ui.NewSignal("1"), clients: ui.NewSignal("1"), ipv4: ui.NewSignal("1"), ipv6: ui.NewSignal("auto"),
		http: ui.NewSignal(""), socks: ui.NewSignal(""), redir: ui.NewSignal(""), tproxy: ui.NewSignal(""),
	}
}

func (f *inboundForm) load(s Inbounds) {
	f.enabled.Set(cmp.Or(s.ProxyEnabled, "0"))
	f.tcp.Set(cmp.Or(s.TCPMode, "tproxy"))
	f.udp.Set(cmp.Or(s.UDPMode, "tproxy"))
	f.route.Set(cmp.Or(s.TunRoute, "auto"))
	f.redirect.Set(cmp.Or(s.Redirect, "auto"))
	f.detect.Set(cmp.Or(s.Detect, "auto"))
	f.include.Set(s.Include)
	f.exclude.Set(s.Exclude)
	f.bind.Set(s.Bind)
	f.local.Set(cmp.Or(s.RouterProxy, "1"))
	f.clients.Set(cmp.Or(s.LANProxy, "1"))
	f.ipv4.Set(cmp.Or(s.IPv4Proxy, "1"))
	f.ipv6.Set(cmp.Or(s.IPv6Proxy, "auto"))
	f.http.Set(s.HTTPPort)
	f.socks.Set(s.SocksPort)
	f.redir.Set(s.RedirPort)
	f.tproxy.Set(s.TProxyPort)
}

func (f *inboundForm) usesTProxy() bool {
	return f.enabled.Get() == "1" && (f.tcp.Get() == "tproxy" || f.udp.Get() == "tproxy")
}

func (f *inboundForm) usesRedirect() bool {
	return f.enabled.Get() == "1" && f.tcp.Get() == "redirect"
}

func (f *inboundForm) read(s *Settings, tr func(string) string) string {
	s.Inbounds = Inbounds{
		Bind: strings.TrimSpace(f.bind.Peek()), Redirect: f.redirect.Peek(), Detect: f.detect.Peek(),
		Include: f.include.Peek(), Exclude: f.exclude.Peek(),
		ProxyEnabled: f.enabled.Peek(),
		TCPMode:      f.tcp.Peek(), UDPMode: f.udp.Peek(), TunRoute: f.route.Peek(),
		RouterProxy: f.local.Peek(), LANProxy: f.clients.Peek(), IPv4Proxy: f.ipv4.Peek(), IPv6Proxy: f.ipv6.Peek(),
		HTTPPort: f.http.Peek(), SocksPort: f.socks.Peek(), RedirPort: f.redir.Peek(), TProxyPort: f.tproxy.Peek(),
	}
	if s.ProxyEnabled == "1" {
		if s.Tun == "1" {
			s.Tun = "0"
		}
		if s.TCPMode == "off" && s.UDPMode == "off" {
			return "请为 TCP 或 UDP 选择透明代理方式。"
		}
		if s.RouterProxy == "0" && s.LANProxy == "0" {
			return "请至少选择一个透明代理范围。"
		}
		if s.IPv4Proxy == "0" && s.IPv6Proxy == "0" {
			return "请至少开启一种 IP 协议。"
		}
	} else if s.Tun == "1" && s.TunRoute == "0" && s.Redirect == "1" {
		return "自动重定向需要自动路由。"
	}
	if s.Bind != "" && s.Bind != "*" {
		if ip, err := netip.ParseAddr(s.Bind); err != nil || ip.Zone() != "" {
			return "监听地址请填 IP 或 *，留空跟随配置。"
		}
	}
	used := make(map[string]string)
	for _, port := range []struct {
		label  string
		value  *string
		active bool
	}{
		{"HTTP 端口", &s.HTTPPort, true}, {"SOCKS 端口", &s.SocksPort, true}, {"混合端口", &s.Port, true},
		{"Redirect 端口", &s.RedirPort, f.usesRedirect()}, {"TProxy 端口", &s.TProxyPort, f.usesTProxy()},
	} {
		if !port.active {
			continue
		}
		v := strings.TrimSpace(*port.value)
		*port.value = v
		if v == "" {
			continue
		}
		n, err := strconv.ParseUint(v, 10, 16)
		if err != nil || n == 0 {
			return fmt.Sprintf(tr("%s请填 1–65535，留空跟随配置。"), tr(port.label))
		}
		v = strconv.FormatUint(n, 10)
		if other := used[v]; other != "" {
			return fmt.Sprintf(tr("%s与%s不能重复。"), tr(port.label), tr(other))
		}
		used[v], *port.value = port.label, v
	}
	return ""
}
