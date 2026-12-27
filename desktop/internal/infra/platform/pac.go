// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package platform

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// Older scripts use the same token in both HTTP and SOCKS directives.
var legacyPACEntry = regexp.MustCompile(`(?i)\b(PROXY|HTTP|HTTPS|SOCKS5?)\s+[^;"'\s]+:%mixed-port%`)

func renderPAC(script string, ports model.ProxyPorts) (string, error) {
	if !ports.Supports("auto") {
		return "", errors.New("本机系统代理没有可用的入站端口")
	}
	if script == "" {
		script = model.DefaultPAC
	}
	chain := make([]string, 0, 3)
	if ports.HTTP != 0 {
		chain = append(chain, "PROXY 127.0.0.1:"+strconv.Itoa(ports.HTTP))
	}
	if ports.SOCKS != 0 {
		chain = append(chain, "SOCKS5 127.0.0.1:"+strconv.Itoa(ports.SOCKS))
	}
	chain = append(chain, "DIRECT")
	script = strings.ReplaceAll(script, "%proxy-chain%", strings.Join(chain, "; "))

	if ports.HTTP != ports.SOCKS {
		script = legacyPACEntry.ReplaceAllStringFunc(script, func(entry string) string {
			token := "%http-port%"
			if strings.HasPrefix(strings.ToUpper(entry), "SOCKS") {
				token = "%socks-port%"
			}
			return strings.Replace(entry, "%mixed-port%", token, 1)
		})
		if strings.Contains(script, "%mixed-port%") {
			return "", errors.New("独立入站下请在 PAC 脚本中使用 %http-port% 或 %socks-port%")
		}
	}
	for _, item := range []struct {
		token string
		port  int
	}{
		{"%http-port%", ports.HTTP},
		{"%socks-port%", ports.SOCKS},
		{"%mixed-port%", ports.HTTP},
	} {
		if !strings.Contains(script, item.token) {
			continue
		}
		if item.port == 0 {
			return "", errors.New("PAC 脚本引用了当前不可用的代理端口")
		}
		script = strings.ReplaceAll(script, item.token, strconv.Itoa(item.port))
	}
	return script, nil
}
