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

package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// Use the signed companion bundled in Contents/Resources. It reads and changes
// only the proxy keys of the service captured at activation, even after roaming.
func macNetwork(ctx context.Context, args ...string) (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "MacOS" {
		dir = filepath.Join(filepath.Dir(dir), "Resources")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, filepath.Join(dir, "yumebox-network"), args...).Output()
	if err != nil {
		return "", fmt.Errorf("macOS 网络设置未完成，请检查系统授权 · %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}
func systemLease(ctx context.Context, ports model.ProxyPorts, options model.SystemProxySettings, pacURL string) (Lease, error) {
	service, err := macNetwork(ctx, "primary")
	if err != nil {
		return Lease{}, err
	}
	if service == "" {
		return Lease{}, errors.New("找不到活动的网络服务")
	}
	// Write the full proxy snapshot in a single authorized commit.
	values := map[string]any{"ProxyAutoConfigEnable": 0, "ProxyAutoDiscoveryEnable": 0}
	if pacURL != "" {
		values["ProxyAutoConfigEnable"] = 1
		values["ProxyAutoConfigURLString"] = pacURL
	} else {
		for _, scheme := range []string{"HTTP", "HTTPS"} {
			values[scheme+"Proxy"] = options.Host
			values[scheme+"Port"] = ports.HTTP
			values[scheme+"Enable"] = 1
		}
		if ports.SOCKS != 0 {
			values["SOCKSProxy"] = options.Host
			values["SOCKSPort"] = ports.SOCKS
			values["SOCKSEnable"] = 1
		}
		if options.Bypass == "" {
			values["ExcludeSimpleHostnames"] = 1
		}
		if bypass := options.BypassHosts(); len(bypass) > 0 {
			values["ExceptionsList"] = bypass
		}
	}
	data, err := json.Marshal(values)
	return Lease{Backend: "systemconfiguration", Changes: []Setting{{Group: service, Key: "all", Applied: string(data)}}}, err
}
func (l Lease) read(ctx context.Context, c Setting) (string, error) {
	if l.Backend != "systemconfiguration" {
		return "", errors.New("无效的 macOS 代理记录")
	}
	value, err := macNetwork(ctx, "get", c.Group, c.Key)
	if err == nil && c.Key == "all" {
		var values map[string]any
		if err := json.Unmarshal([]byte(value), &values); err != nil {
			return "", err
		}
		data, err := json.Marshal(values)
		return string(data), err
	}
	if err == nil && !json.Valid([]byte(value)) {
		return "", errors.New("无法读取代理设置")
	}
	return value, err
}
func (l Lease) write(ctx context.Context, c Setting, v string) error {
	_, err := macNetwork(ctx, "set", c.Group, c.Key, v)
	return err
}
func (l Lease) notify(context.Context) error { return nil }
