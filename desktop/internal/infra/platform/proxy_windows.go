// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"strconv"
)

const internetSettings = "Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings"

const bypass = "localhost;127.*;10.*;172.16.*;172.17.*;172.18.*;172.19.*;172.20.*;172.21.*;172.22.*;172.23.*;172.24.*;172.25.*;172.26.*;172.27.*;172.28.*;172.29.*;172.30.*;172.31.*;192.168.*;<local>"

func systemLease(_ context.Context, port int) (Lease, error) {
	return Lease{Backend: "wininet", Changes: []Setting{
		{Key: "ProxyServer", Applied: fmt.Sprintf("127.0.0.1:%d", port)},
		{Key: "ProxyEnable", Applied: "1"},
		{Key: "ProxyOverride", Applied: bypass},
	}}, nil
}
func (l Lease) open(ctx context.Context, c Setting, access uint32) (registry.Key, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if l.Backend != "wininet" || (c.Key != "ProxyServer" && c.Key != "ProxyEnable" && c.Key != "ProxyOverride") {
		return 0, errors.New("无效的 Windows 代理记录")
	}
	return registry.OpenKey(registry.CURRENT_USER, internetSettings, access)
}
func (l Lease) read(ctx context.Context, c Setting) (string, error) {
	key, err := l.open(ctx, c, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer key.Close()
	var val string
	var kind uint32
	if c.Key == "ProxyEnable" {
		var n uint64
		n, kind, err = key.GetIntegerValue(c.Key)
		if err == nil && kind != registry.DWORD {
			return "", errors.New("ProxyEnable 不是 DWORD")
		}
		val = strconv.FormatUint(n, 10)
	} else {
		val, kind, err = key.GetStringValue(c.Key)
		if err == nil && (kind != registry.SZ || val == missing) {
			return "", errors.New("无法无损保存 ProxyServer")
		}
	}
	if errors.Is(err, registry.ErrNotExist) {
		return missing, nil
	}
	return val, err
}
func (l Lease) write(ctx context.Context, c Setting, v string) error {
	key, err := l.open(ctx, c, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if v == missing {
		return key.DeleteValue(c.Key)
	}
	if c.Key == "ProxyEnable" {
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return err
		}
		return key.SetDWordValue(c.Key, uint32(n))
	}
	return key.SetStringValue(c.Key, v)
}
func (l Lease) notify(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dll := windows.NewLazySystemDLL("wininet.dll")
	set := dll.NewProc("InternetSetOptionW")
	if err := set.Find(); err != nil {
		return err
	}
	const settingsChanged = 39
	const refresh = 37
	for _, opt := range []uintptr{settingsChanged, refresh} {
		if ok, _, err := set.Call(0, opt, 0, 0); ok == 0 {
			return fmt.Errorf("WinINet 更新失败 · %w", err)
		}
	}
	return nil
}
