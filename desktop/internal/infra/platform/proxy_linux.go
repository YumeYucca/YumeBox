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
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func systemLease(_ context.Context, ports model.ProxyPorts, options model.SystemProxySettings, pacURL string) (Lease, error) {
	desktop := os.Getenv("XDG_CURRENT_DESKTOP")
	if desktop == "" {
		desktop = os.Getenv("DESKTOP_SESSION")
	}
	if desktop == "" && os.Getenv("KDE_SESSION_VERSION") != "" {
		desktop = "KDE"
	}
	return makeLease(strings.ToLower(desktop), ports, options, pacURL)
}
func kdeTool(name string) string {
	if os.Getenv("KDE_SESSION_VERSION") == "5" {
		return name + "5"
	}
	if _, err := exec.LookPath(name + "6"); err == nil {
		return name + "6"
	}
	return name + "5"
}

func (l Lease) read(ctx context.Context, c Setting) (string, error) {
	if l.Backend == "kde" {
		return command(ctx, kdeTool("kreadconfig"), "--file", "kioslaverc", "--group", "Proxy Settings", "--key", c.Key, "--default", missing)
	}
	if l.Backend != "gnome" {
		return "", errors.New("代理记录与当前平台不匹配")
	}
	return command(ctx, "gsettings", "get", c.Group, c.Key)
}
func (l Lease) write(ctx context.Context, c Setting, v string) error {
	if l.Backend == "kde" {
		args := []string{"--file", "kioslaverc", "--group", "Proxy Settings", "--key", c.Key}
		if v == missing {
			args = append(args, "--delete")
		} else {
			args = append(args, "--", v)
		}
		_, err := command(ctx, kdeTool("kwriteconfig"), args...)
		return err
	}
	_, err := command(ctx, "gsettings", "set", c.Group, c.Key, v)
	return err
}
func (l Lease) notify(ctx context.Context) error {
	if l.Backend != "kde" {
		return nil
	}
	if _, err := exec.LookPath("dbus-send"); err != nil {
		return nil
	}
	_, err := command(ctx, "dbus-send", "--session", "--type=signal", "/KIO/Scheduler", "org.kde.KIO.Scheduler.reparseSlaveConfiguration", "string:")
	return err
}
func makeLease(desktop string, ports model.ProxyPorts, options model.SystemProxySettings, pacURL string) (Lease, error) {
	var l Lease
	switch {
	case strings.Contains(desktop, "kde"), strings.Contains(desktop, "plasma"):
		l.Backend = "kde"
		if pacURL != "" {
			l.Changes = []Setting{{Key: "Proxy Config Script", Applied: pacURL}, {Key: "ProxyType", Applied: "2"}}
			break
		}
		l.Changes = append(l.Changes, Setting{Key: "NoProxyFor", Applied: strings.Join(options.BypassHosts(), ",")})
		for _, scheme := range []string{"http", "https"} {
			l.Changes = append(l.Changes, Setting{Key: scheme + "Proxy", Applied: fmt.Sprintf("http://%s %d", options.Host, ports.HTTP)})
		}
		socks := ""
		if ports.SOCKS != 0 {
			socks = fmt.Sprintf("socks://%s %d", options.Host, ports.SOCKS)
		}
		l.Changes = append(l.Changes, Setting{Key: "socksProxy", Applied: socks})
		l.Changes = append(l.Changes, Setting{Key: "ProxyType", Applied: "1"})
	case strings.Contains(desktop, "gnome"), strings.Contains(desktop, "unity"), strings.Contains(desktop, "cinnamon"):
		l.Backend = "gnome"
		const root = "org.gnome.system.proxy"
		if pacURL != "" {
			l.Changes = []Setting{{Group: root, Key: "autoconfig-url", Applied: "'" + pacURL + "'"}, {Group: root, Key: "mode", Applied: "'auto'"}}
			break
		}
		ignore := "@as []"
		if items := options.BypassHosts(); len(items) > 0 {
			ignore = "['" + strings.Join(items, "', '") + "']"
		}
		l.Changes = append(l.Changes, Setting{Group: root, Key: "ignore-hosts", Applied: ignore})
		for _, scheme := range []string{"http", "https", "socks"} {
			group := "org.gnome.system.proxy." + scheme
			host, port := options.Host, ports.HTTP
			if scheme == "socks" {
				port = ports.SOCKS
				if port == 0 {
					host = ""
				}
			}
			l.Changes = append(l.Changes, Setting{Group: group, Key: "host", Applied: "'" + host + "'"}, Setting{Group: group, Key: "port", Applied: strconv.Itoa(port)})
		}
		l.Changes = append(l.Changes, Setting{Group: "org.gnome.system.proxy", Key: "mode", Applied: "'manual'"})
	default:
		return l, errors.New("此桌面环境暂不支持自动设置系统代理，请在设置中选择仅运行内核")
	}
	return l, nil
}
