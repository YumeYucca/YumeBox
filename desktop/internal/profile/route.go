// SPDX-License-Identifier: AGPL-3.0-only
package profile

import (
	"errors"
	"net/netip"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

var RouteTypes = []string{"DOMAIN-SUFFIX", "DOMAIN", "DOMAIN-KEYWORD", "IP-CIDR", "IP-CIDR6", "GEOIP", "GEOSITE", "PROCESS-NAME", "PROCESS-PATH", "DST-PORT", "NETWORK"}

// Use Android's rules-start syntax so the generated rule participates in the
// normal per-profile binding, ordering, validation and backup paths.
func Route(kind, pattern, target string) (string, error) {
	pattern = strings.TrimSpace(pattern)
	target = strings.TrimSpace(target)
	if pattern == "" || target == "" || strings.ContainsAny(pattern+target, ",\r\n\x00") {
		return "", errors.New("请填写匹配条件和策略，内容中不能包含逗号或换行")
	}
	switch kind {
	case "DOMAIN", "DOMAIN-SUFFIX":
		if strings.ContainsAny(pattern, " /:@") || strings.HasPrefix(pattern, ".") {
			return "", errors.New("请输入域名，例如 example.org")
		}
	case "IP-CIDR", "IP-CIDR6":
		prefix, err := netip.ParsePrefix(pattern)
		if err != nil || prefix.Addr().Is4() != (kind == "IP-CIDR") {
			return "", errors.New("IP 地址段与所选类型不匹配")
		}
		pattern = prefix.Masked().String()
	case "DST-PORT":
		port, err := strconv.ParseUint(pattern, 10, 16)
		if err != nil || port == 0 {
			return "", errors.New("请输入 1–65535 范围内的端口")
		}
	case "NETWORK":
		pattern = strings.ToUpper(pattern)
		if pattern != "TCP" && pattern != "UDP" {
			return "", errors.New("请输入 TCP 或 UDP")
		}
	case "DOMAIN-KEYWORD", "GEOIP", "GEOSITE", "PROCESS-NAME", "PROCESS-PATH":
	default:
		return "", errors.New("不支持的规则类型")
	}
	text, err := yaml.Marshal(map[string][]string{"rules-start": {strings.Join([]string{kind, pattern, target}, ",")}})
	return string(text), err
}
