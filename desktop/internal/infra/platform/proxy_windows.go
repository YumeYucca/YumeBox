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
	"net"
	"runtime"
	"strconv"
	"strings"
	"unsafe"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const internetSettings = "Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings"

const (
	perConnectionOption = 75
	connectionFlags     = 1
	proxyServer         = 2
	proxyBypass         = 3
	autoConfigURL       = 4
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

func connectionOptions(ctx context.Context, name string, write bool, p lanProxy) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	opts := [...]connectionOption{{id: connectionFlagsUI}, {id: proxyServer}, {id: proxyBypass}, {id: autoConfigURL}}
	var pinned runtime.Pinner
	pinned.Pin(&opts[0])
	defer pinned.Unpin()
	list := optionList{count: uint32(len(opts)), options: &opts[0]}
	if name != "" {
		conn, err := windows.UTF16PtrFromString(name)
		if err != nil {
			return "", err
		}
		pinned.Pin(conn)
		list.connection = conn
	}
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
		pac, err := windows.UTF16PtrFromString(p.PAC)
		if err != nil {
			return "", err
		}
		pinned.Pin(server)
		pinned.Pin(bypassList)
		pinned.Pin(pac)
		opts[0] = connectionOption{id: connectionFlags, value: uint64(p.Flags)}
		opts[1].value = uint64(uintptr(unsafe.Pointer(server)))
		opts[2].value = uint64(uintptr(unsafe.Pointer(bypassList)))
		opts[3].value = uint64(uintptr(unsafe.Pointer(pac)))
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
	for i, target := range []*string{&p.Server, &p.Bypass, &p.PAC} {
		ptr := *(**uint16)(unsafe.Pointer(&opts[i+1].value))
		if ptr != nil {
			*target = windows.UTF16PtrToString(ptr)
			globalFree.Call(uintptr(unsafe.Pointer(ptr)))
		}
	}
	data, err := json.Marshal(p)
	return string(data), err
}

func systemLease(ctx context.Context, ports model.ProxyPorts, options model.SystemProxySettings, pacURL string) (Lease, error) {
	p := lanProxy{Flags: directAndProxy, Server: net.JoinHostPort(options.Host, strconv.Itoa(ports.HTTP)), Bypass: strings.Join(options.BypassHosts(), ";")}
	if pacURL != "" {
		p = lanProxy{Flags: 0x01 | 0x04, PAC: pacURL}
	}
	data, err := json.Marshal(p)
	if err != nil {
		return Lease{}, err
	}
	connections, err := rasProxyConnections(ctx)
	if err != nil {
		return Lease{}, err
	}
	l := Lease{Backend: "wininet", Changes: []Setting{{Key: "LAN", Applied: string(data)}}}
	for _, name := range connections {
		l.Changes = append(l.Changes, Setting{Key: "RAS", Group: name, Applied: string(data)})
	}
	return l, nil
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
	if l.Backend == "wininet" && (c.Key == "LAN" || c.Key == "RAS") {
		value, err := connectionOptions(ctx, c.Group, false, lanProxy{})
		if err != nil && c.Key == "RAS" {
			if connections, enumErr := rasProxyConnections(ctx); enumErr == nil && !hasConnection(connections, c.Group) {
				return missing, nil
			}
		}
		return value, err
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
	if l.Backend == "wininet" && (c.Key == "LAN" || c.Key == "RAS") {
		var p lanProxy
		if err := json.Unmarshal([]byte(v), &p); err != nil {
			return err
		}
		_, err := connectionOptions(ctx, c.Group, true, p)
		return err
	}
	key, err := l.open(ctx, c, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if v == missing {
		if err := key.DeleteValue(c.Key); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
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
