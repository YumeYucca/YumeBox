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
	"strconv"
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
	lease := Lease{Backend: "systemconfiguration"}
	for _, scheme := range []string{"HTTP", "HTTPS", "SOCKS"} {
		for _, field := range []struct{ suffix, value string }{{"Proxy", strconv.Quote("127.0.0.1")}, {"Port", strconv.Itoa(port)}, {"Enable", "1"}} {
			lease.Changes = append(lease.Changes, Setting{Group: service, Key: scheme + field.suffix, Applied: field.value})
		}
	}
	return lease, nil
}
func (l Lease) read(ctx context.Context, c Setting) (string, error) {
	if l.Backend != "systemconfiguration" {
		return "", errors.New("无效的 macOS 代理记录")
	}
	value, err := macNetwork(ctx, "get", c.Group, c.Key)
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
