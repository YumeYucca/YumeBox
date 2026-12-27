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

package model

import (
	"errors"
	"net"
	"net/netip"
	"runtime"
	"strconv"
	"strings"
)

type SystemProxySettings struct {
	Mode   string
	Host   string
	Bypass string
	Script string
}

type ProxyPorts struct {
	HTTP, SOCKS int
}

func (p ProxyPorts) Supports(mode string) bool {
	return p.HTTP > 0 || mode == "auto" && p.SOCKS > 0
}

const DefaultPAC = `function FindProxyForURL(url, host) {
  host = host.toLowerCase().replace(/\.$/, "");
  if (host === "::1" || host === "[::1]" ||
      (host.indexOf(":") === -1 && isPlainHostName(host)) ||
      /\.local$/.test(host) ||
      /^((127|10)\.\d+|192\.168|172\.(1[6-9]|2[0-9]|3[01]))\.\d+\.\d+$/.test(host)) {
    return "DIRECT";
  }
  return "%proxy-chain%";
}`

func DefaultBypass() string {
	if runtime.GOOS == "windows" {
		return "localhost, *.local, 127.*, 10.*, 172.16.*, 172.17.*, 172.18.*, 172.19.*, 172.20.*, 172.21.*, 172.22.*, 172.23.*, 172.24.*, 172.25.*, 172.26.*, 172.27.*, 172.28.*, 172.29.*, 172.30.*, 172.31.*, 192.168.*, <local>"
	}
	return "localhost, *.local, 127.0.0.0/8, ::1, 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16"
}

func (p SystemProxySettings) BypassHosts() []string {
	if p.Bypass == "" {
		return NetworkList(DefaultBypass())
	}
	return NetworkList(p.Bypass)
}

func networkSeparator(r rune) bool {
	return r == ',' || r == ';' || r == '，' || r == ' ' || r == '\n' || r == '\r' || r == '\t'
}

func NetworkList(raw string) []string {
	return strings.FieldsFunc(raw, networkSeparator)
}

func (p SystemProxySettings) Validate() error {
	if p.Mode == "auto" {
		if p.Script != "" && (len(p.Script) > 1<<20 || strings.ContainsRune(p.Script, 0) || !strings.Contains(p.Script, "FindProxyForURL")) {
			return errors.New("PAC 脚本必须包含 FindProxyForURL，且不超过 1 MiB")
		}
		return nil
	}
	if p.Mode != "manual" || (p.Host != "127.0.0.1" && p.Host != "localhost") {
		return errors.New("无效的本地代理地址")
	}
	for item := range strings.FieldsFuncSeq(p.Bypass, networkSeparator) {
		if strings.ContainsAny(item, "\x00'\"\\") || strings.HasPrefix(item, "-") || item == "__YUMEBOX_ABSENT__" {
			return errors.New("无效的代理绕过项")
		}
	}
	return nil
}

func (t TunnelSettings) validStack() bool {
	switch t.Stack {
	case "mips", "gvisor", "mixed", "system":
		return true
	}
	return false
}

func (t TunnelSettings) Validate() error {
	if (t.MTU != 0 && (t.MTU < 1280 || t.MTU > 9000)) || !t.validStack() {
		return errors.New("无效的 TUN 协议栈或 MTU")
	}
	if len(t.Device) > 64 || strings.ContainsAny(t.Device, "\x00\n\r/\\:") || t.Device == "." || t.Device == ".." {
		return errors.New("无效的网卡名称")
	}
	if runtime.GOOS == "darwin" && t.Device != "" {
		if _, err := strconv.ParseUint(strings.TrimPrefix(t.Device, "utun"), 10, 16); err != nil || !strings.HasPrefix(t.Device, "utun") {
			return errors.New("macOS 网卡名称须为 utun 加数字")
		}
	}
	for addr := range strings.FieldsFuncSeq(t.DNSHijack, networkSeparator) {
		if rest, ok := strings.CutPrefix(addr, "udp://"); ok {
			addr = rest
		} else {
			addr = strings.TrimPrefix(addr, "tcp://")
		}
		host, port, err := net.SplitHostPort(addr)
		n, portErr := strconv.ParseUint(port, 10, 16)
		if err != nil || portErr != nil || n == 0 || (host != "any" && net.ParseIP(host) == nil) {
			return errors.New("DNS 劫持格式示例：any:53, tcp://any:53")
		}
	}
	for cidr := range strings.FieldsFuncSeq(t.RouteExclude, networkSeparator) {
		if _, err := netip.ParsePrefix(cidr); err != nil {
			return errors.New("排除地址须为 IPv4 或 IPv6 CIDR")
		}
	}
	return nil
}
