// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func systemLease(_ context.Context, port int) (Lease, error) {
	desktop := os.Getenv("XDG_CURRENT_DESKTOP")
	if desktop == "" {
		desktop = os.Getenv("DESKTOP_SESSION")
	}
	return makeLease(strings.ToLower(desktop), port)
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
	_, err := command(ctx, "dbus-send", "--session", "--type=signal", "/KIO/Scheduler", "org.kde.KIO.Scheduler.reparseSlaveConfiguration", "string:")
	return err
}
func makeLease(desktop string, port int) (Lease, error) {
	var l Lease
	switch {
	case strings.Contains(desktop, "kde"), strings.Contains(desktop, "plasma"):
		l.Backend = "kde"
		for _, scheme := range []string{"http", "https", "socks"} {
			proto := "http"
			if scheme == "socks" {
				proto = "socks"
			}
			l.Changes = append(l.Changes, Setting{Key: scheme + "Proxy", Applied: fmt.Sprintf("%s://127.0.0.1 %d", proto, port)})
		}
		l.Changes = append(l.Changes, Setting{Key: "ProxyType", Applied: "1"})
	case strings.Contains(desktop, "gnome"), strings.Contains(desktop, "unity"), strings.Contains(desktop, "cinnamon"):
		l.Backend = "gnome"
		for _, scheme := range []string{"http", "https", "socks"} {
			group := "org.gnome.system.proxy." + scheme
			l.Changes = append(l.Changes, Setting{Group: group, Key: "host", Applied: "'127.0.0.1'"}, Setting{Group: group, Key: "port", Applied: strconv.Itoa(port)})
		}
		l.Changes = append(l.Changes, Setting{Group: "org.gnome.system.proxy", Key: "mode", Applied: "'manual'"})
	default:
		return l, errors.New("此桌面环境暂不支持自动设置系统代理，请在设置中选择仅运行内核")
	}
	return l, nil
}
