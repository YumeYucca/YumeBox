// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"bufio"
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func wallpaperPath(raw string) string {
	raw = strings.Trim(strings.TrimSpace(raw), "'\"")
	if strings.HasPrefix(raw, "file:") {
		u, err := url.Parse(raw)
		if err != nil || u.User != nil || (u.Host != "" && u.Host != "localhost") || u.RawQuery != "" || u.Fragment != "" {
			return ""
		}
		raw = u.Path
	}
	if !filepath.IsAbs(raw) {
		return ""
	}
	return filepath.Clean(raw)
}
func Wallpaper(ctx context.Context) (string, error) {
	if runtime.GOOS == "linux" {
		if strings.Contains(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), "kde") {
			dir, _ := os.UserConfigDir()
			f, err := os.Open(filepath.Join(dir, "plasma-org.kde.plasma.desktop-appletsrc"))
			if err == nil {
				defer f.Close()
				scan := bufio.NewScanner(f)
				imageSection := false
				for scan.Scan() {
					line := scan.Text()
					if strings.HasPrefix(line, "[") {
						imageSection = strings.HasSuffix(line, "[Wallpaper][org.kde.image][General]")
					}
					if imageSection && strings.HasPrefix(line, "Image=") {
						if path := wallpaperPath(strings.TrimPrefix(line, "Image=")); path != "" {
							return path, nil
						}
					}
				}
			}
		} else {
			scheme, _ := command(ctx, "gsettings", "get", "org.gnome.desktop.interface", "color-scheme")
			keys := []string{"picture-uri"}
			if strings.Contains(scheme, "dark") {
				keys = append([]string{"picture-uri-dark"}, keys...)
			}
			for _, key := range keys {
				raw, err := command(ctx, "gsettings", "get", "org.gnome.desktop.background", key)
				if path := wallpaperPath(raw); err == nil && path != "" {
					return path, nil
				}
			}
		}
	}
	return "", errors.New("未找到可读取的系统壁纸，请手动选择图片")
}
