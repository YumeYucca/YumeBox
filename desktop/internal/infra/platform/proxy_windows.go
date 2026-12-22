// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const internetSettings = "Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings"

const bypass = "localhost;127.*;10.*;172.16.*;172.17.*;172.18.*;172.19.*;172.20.*;172.21.*;172.22.*;172.23.*;172.24.*;172.25.*;172.26.*;172.27.*;172.28.*;172.29.*;172.30.*;172.31.*;192.168.*;<local>"

const (
	perConnectionOption = 75
	connectionFlags     = 1
	proxyServer         = 2
	proxyBypass         = 3
	connectionFlagsUI   = 10
	directAndProxy      = 0x01 | 0x02
)

var (
	wininet     = windows.NewLazySystemDLL("wininet.dll")
	queryOption = wininet.NewProc("InternetQueryOptionW")
	setOption   = wininet.NewProc("InternetSetOptionW")
	globalFree  = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalFree")
)

// INTERNET_PER_CONN_OPTIONW has a union of DWORD, LPWSTR and FILETIME.
type connectionOption struct {
	id    uint32
	value uint64
}

type optionList struct {
	size          uint32
	connection    *uint16
	count, failed uint32
	options       *connectionOption
}

func lanOptions(ctx context.Context, write bool, p lanProxy) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	opts := [...]connectionOption{{id: connectionFlagsUI}, {id: proxyServer}, {id: proxyBypass}}
	list := optionList{count: uint32(len(opts)), options: &opts[0]}
	list.size = uint32(unsafe.Sizeof(list))
	if write {
		server, err := windows.UTF16PtrFromString(p.Server)
		if err != nil {
			return "", err
		}
		bypassList, err := windows.UTF16PtrFromString(p.Bypass)
		if err != nil {
			return "", err
		}
		var pinned runtime.Pinner
		pinned.Pin(server)
		pinned.Pin(bypassList)
		defer pinned.Unpin()
		opts[0] = connectionOption{id: connectionFlags, value: uint64(p.Flags)}
		opts[1].value = uint64(uintptr(unsafe.Pointer(server)))
		opts[2].value = uint64(uintptr(unsafe.Pointer(bypassList)))
		ok, _, err := setOption.Call(0, perConnectionOption, uintptr(unsafe.Pointer(&list)), uintptr(list.size))
		if ok == 0 {
			return "", fmt.Errorf("WinINet 写入代理失败 · %w", err)
		}
		return "", nil
	}
	size := list.size
	ok, _, err := queryOption.Call(0, perConnectionOption, uintptr(unsafe.Pointer(&list)), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return "", fmt.Errorf("WinINet 读取代理失败 · %w", err)
	}
	p.Flags = uint32(opts[0].value)
	for i, target := range []*string{&p.Server, &p.Bypass} {
		ptr := *(**uint16)(unsafe.Pointer(&opts[i+1].value))
		if ptr != nil {
			*target = windows.UTF16PtrToString(ptr)
			globalFree.Call(uintptr(unsafe.Pointer(ptr)))
		}
	}
	data, err := json.Marshal(p)
	return string(data), err
}

func systemLease(_ context.Context, port int) (Lease, error) {
	data, err := json.Marshal(lanProxy{Flags: directAndProxy, Server: fmt.Sprintf("127.0.0.1:%d", port), Bypass: bypass})
	return Lease{Backend: "wininet", Changes: []Setting{{Key: "LAN", Applied: string(data)}}}, err
}

// Keep the previous registry format readable for crash recovery after upgrade.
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
	if l.Backend == "wininet" && c.Key == "LAN" {
		return lanOptions(ctx, false, lanProxy{})
	}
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
	if l.Backend == "wininet" && c.Key == "LAN" {
		var p lanProxy
		if err := json.Unmarshal([]byte(v), &p); err != nil {
			return err
		}
		_, err := lanOptions(ctx, true, p)
		return err
	}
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
	const settingsChanged = 39
	const refresh = 37
	for _, opt := range []uintptr{settingsChanged, refresh} {
		if ok, _, err := setOption.Call(0, opt, 0, 0); ok == 0 {
			return fmt.Errorf("WinINet 更新失败 · %w", err)
		}
	}
	return nil
}
