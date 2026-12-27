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

type Setting struct{ Group, Key, Old, Applied string }
type Lease struct {
	Backend string
	Changes []Setting
}
type Proxy struct{ Root string }

func (p Proxy) path() string  { return filepath.Join(p.Root, "proxy-lease.json") }
func (p Proxy) Pending() bool { _, err := os.Stat(p.path()); return err == nil }
func command(ctx context.Context, program string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, program, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s 执行失败 · %w", program, err)
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}

const missing = "__YUMEBOX_ABSENT__"

func (p Proxy) Apply(ctx context.Context, ports model.ProxyPorts, options model.SystemProxySettings, pacURL string) error {
	if !ports.Supports(options.Mode) || ports.HTTP < 0 || ports.HTTP > 65535 || ports.SOCKS < 0 || ports.SOCKS > 65535 {
		return errors.New("本机系统代理没有可用的入站端口")
	}
	l, err := systemLease(ctx, ports, options, pacURL)
	if err != nil {
		return err
	}
	if p.Pending() {
		if err := p.Restore(ctx); err != nil {
			return fmt.Errorf("系统代理恢复失败 · %w", err)
		}
	}
	changes := l.Changes[:0]
	for _, c := range l.Changes {
		c.Old, err = l.read(ctx, c)
		if err != nil {
			return err
		}
		if l.Backend != "wininet" || c.Key != "RAS" || c.Old != missing {
			changes = append(changes, c)
		}
	}
	l.Changes = changes
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(p.path(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("保存系统代理设置失败 · %w", err)
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(p.path())
		return err
	}
	for _, c := range l.Changes {
		if ctx.Err() != nil {
			err = ctx.Err()
			break
		}
		if c.Applied == c.Old {
			continue
		}
		if err = l.write(ctx, c, c.Applied); err != nil {
			break
		}
		var actual string
		actual, err = l.read(ctx, c)
		if err != nil {
			break
		}
		if actual != c.Applied {
			err = errors.New("系统代理写入校验失败")
			break
		}
	}
	if err == nil {
		err = l.notify(ctx)
	}
	if err != nil {
		return errors.Join(err, p.restore(context.Background(), true))
	}
	return nil
}

// Recheck the setting before undoing it. A different endpoint belongs to
// the user or another client, including when both clients use manual mode.
func (l Lease) restore(ctx context.Context, force bool) error {
	if err := l.restoreSettings(ctx, force, l.read, l.write); err != nil {
		return errors.Join(err, l.notify(ctx))
	}
	_ = l.notify(ctx)
	return nil
}

func (l Lease) restoreSettings(ctx context.Context, force bool,
	read func(context.Context, Setting) (string, error),
	write func(context.Context, Setting, string) error,
) error {
	actual := make([]string, len(l.Changes))
	known := make([]bool, len(l.Changes))
	var failure error
	for i, c := range l.Changes {
		value, err := read(ctx, c)
		if err != nil {
			failure = errors.Join(failure, err)
			continue
		}
		actual[i] = value
		known[i] = true
	}
	for i := len(l.Changes) - 1; i >= 0; i-- {
		c := l.Changes[i]
		if !known[i] || (l.Backend == "wininet" && c.Key == "RAS" && actual[i] == missing) {
			continue
		}
		if actual[i] == c.Old || c.Old == c.Applied || (!force && l.replaced(c, actual, known)) {
			continue
		}
		var want string
		if force {
			want = c.Old
		} else {
			var err error
			want, err = l.restoreValue(c, actual[i])
			if err != nil {
				failure = errors.Join(failure, err)
				continue
			}
		}
		if want == actual[i] {
			continue
		}
		err := write(ctx, c, want)
		if err == nil {
			var value string
			value, err = read(ctx, c)
			if err == nil && value != want {
				err = errors.New("系统代理恢复校验失败")
			}
		}
		failure = errors.Join(failure, err)
	}
	return failure
}

// WinINet and SystemConfiguration commit a snapshot in one operation, but
// another application can take ownership of just part of that snapshot.
func (l Lease) restoreValue(c Setting, actual string) (string, error) {
	if actual == c.Applied {
		return c.Old, nil
	}
	switch {
	case l.Backend == "wininet" && (c.Key == "LAN" || c.Key == "RAS"):
		return mergeSnapshot(c, actual, restoreLAN)
	case l.Backend == "systemconfiguration" && c.Key == "all":
		return mergeSnapshot(c, actual, restoreMacProxies)
	default:
		return actual, nil
	}
}

func mergeSnapshot[T any](c Setting, actual string, merge func(old, applied, current T) T) (string, error) {
	var old, applied, current T
	if err := json.Unmarshal([]byte(c.Old), &old); err != nil {
		return "", err
	}
	if err := json.Unmarshal([]byte(c.Applied), &applied); err != nil {
		return "", err
	}
	if err := json.Unmarshal([]byte(actual), &current); err != nil {
		return "", err
	}
	data, err := json.Marshal(merge(old, applied, current))
	return string(data), err
}

type lanProxy struct {
	Flags          uint32
	Server, Bypass string
	PAC            string `json:",omitempty"`
}

func restoreLAN(old, applied, current lanProxy) lanProxy {
	if current.PAC != applied.PAC || current.Server != applied.Server {
		return current
	}
	current.PAC = old.PAC
	current.Server = old.Server
	// Keep independently changed PAC and discovery bits.
	changed := current.Flags ^ applied.Flags
	current.Flags = current.Flags&changed | old.Flags&^changed
	if current.Bypass == applied.Bypass {
		current.Bypass = old.Bypass
	}
	return current
}

func restoreMacProxies(old, applied, current map[string]json.RawMessage) map[string]json.RawMessage {
	matches := func(key string) bool {
		return string(current[key]) == string(applied[key])
	}
	restore := func(key string) {
		if !matches(key) {
			return
		}
		if value, present := old[key]; present {
			current[key] = value
		} else {
			delete(current, key)
		}
	}
	for _, scheme := range []string{"HTTP", "HTTPS", "SOCKS"} {
		if matches(scheme+"Proxy") && matches(scheme+"Port") {
			restore(scheme + "Proxy")
			restore(scheme + "Port")
			restore(scheme + "Enable")
		}
	}
	if matches("ProxyAutoConfigURLString") {
		restore("ProxyAutoConfigURLString")
		restore("ProxyAutoConfigEnable")
	}
	restore("ExceptionsList")
	restore("ExcludeSimpleHostnames")
	restore("ProxyAutoDiscoveryEnable")
	return current
}

func (l Lease) replaced(c Setting, actual []string, known []bool) bool {
	for i, other := range l.Changes {
		if known[i] && (actual[i] == other.Applied || actual[i] == other.Old) {
			continue
		}
		switch l.Backend {
		case "gnome":
			if c.Group == other.Group || c.Key == "mode" {
				return true
			}
		case "kde":
			if c.Key == "ProxyType" {
				return true
			}
		case "wininet":
			if other.Key == "ProxyServer" {
				return true
			}
		}
	}
	return false
}

func (p Proxy) Restore(ctx context.Context) error {
	return p.restore(ctx, false)
}

func (p Proxy) restore(ctx context.Context, force bool) error {
	data, err := os.ReadFile(p.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var l Lease
	if err = json.Unmarshal(data, &l); err != nil {
		// Remove unreadable lease data so future Apply calls are not permanently blocked.
		_ = os.Remove(p.path())
		return err
	}
	if err := l.restore(ctx, force); err != nil {
		return err
	}
	return os.Remove(p.path())
}
