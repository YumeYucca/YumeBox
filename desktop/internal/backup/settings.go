// SPDX-License-Identifier: AGPL-3.0-only
package backup

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
)

type Sidebar = model.Sidebar
type Appearance = model.BackupAppearance
type Display = model.Display
type Backend = model.Backend
type Desktop = model.Desktop
type Bundle = model.Bundle

type androidBackend struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
}
type remoteController struct {
	Backends []androidBackend `json:"backends"`
}

func Capture(l profile.Library, cfg model.Settings, list []Backend) Bundle {
	// Persist an empty array, since null means the archive omitted this category.
	if list == nil {
		list = []Backend{}
	}
	color, err := strconv.ParseUint(strings.TrimPrefix(cfg.Accent, "#"), 16, 24)
	if err != nil {
		color = 0x007339
	}
	theme := map[string]string{"浅色": "Light", "深色": "Dark"}[cfg.Theme]
	if theme == "" {
		theme = "Auto"
	}
	app := Appearance{Theme: theme, Color: int64(color) | 0xff000000, Quote: cfg.Quote, Author: cfg.Author, Flat: cfg.Flat, Expanded: !cfg.Collapsed}
	glass := !cfg.NoLens
	app.Glass = &glass
	app.Language, app.Classic = cfg.Language, cfg.Classic
	app.Style = &Sidebar{Blend: cfg.Blend, Blur: cfg.Blur, Noise: cfg.Noise, Brightness: cfg.Brightness, Contrast: cfg.Contrast, Saturation: cfg.Saturation}
	display := Display{Sort: "DEFAULT", Layout: "DOUBLE_DETAILED"}
	switch cfg.Order {
	case "按名称":
		display.Sort = "BY_NAME"
	case "按延迟":
		display.Sort = "BY_LATENCY"
	}
	if cfg.Layout == "列表" {
		display.Layout = "SINGLE_DETAILED"
	}
	return Bundle{Library: l, Appearance: &app, Display: &display, Backends: &list}
}
func androidOf(b Backend) (androidBackend, error) {
	u, err := url.Parse(b.Endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || strings.Trim(u.Path, "/") != "" {
		return androidBackend{}, errors.New("Android 后端仅支持主机和端口")
	}
	port := 80
	if u.Scheme == "https" {
		port = 443
	}
	if u.Port() != "" {
		port, _ = strconv.Atoi(u.Port())
	}
	out := androidBackend{b.ID, b.Name, u.Hostname(), port, strings.ToUpper(u.Scheme)}
	_, err = desktopOf(out)
	return out, err
}
func desktopOf(b androidBackend) (Backend, error) {
	scheme := strings.ToLower(b.Protocol)
	if scheme == "" {
		scheme = "http"
	}
	host := strings.TrimSpace(b.Host)
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if b.ID == "" || host == "" || strings.ContainsAny(host, "@/\\%?#[] \r\n\t") || strings.Contains(host, ":") && net.ParseIP(host) == nil || b.Port < 1 || b.Port > 65535 || (scheme != "http" && scheme != "https") {
		return Backend{}, errors.New("备份中的外部控制器地址无效")
	}
	endpoint := scheme + "://" + net.JoinHostPort(host, strconv.Itoa(b.Port))
	if _, err := url.Parse(endpoint); err != nil {
		return Backend{}, errors.New("无法解析外部控制器地址")
	}
	return Backend{ID: b.ID, Name: b.Name, Endpoint: endpoint}, nil
}
