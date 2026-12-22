// SPDX-License-Identifier: AGPL-3.0-only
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
func systemLease(ctx context.Context, port int) (Lease, error) {
	service, err := macNetwork(ctx, "primary")
	if err != nil {
		return Lease{}, err
	}
	if service == "" {
		return Lease{}, errors.New("找不到活动的网络服务")
	}
	// Apply all schemes and suspend PAC/discovery in a single authorized commit.
	values := map[string]any{"ProxyAutoConfigEnable": 0, "ProxyAutoDiscoveryEnable": 0}
	for _, scheme := range []string{"HTTP", "HTTPS", "SOCKS"} {
		values[scheme+"Proxy"] = "127.0.0.1"
		values[scheme+"Port"] = port
		values[scheme+"Enable"] = 1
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
