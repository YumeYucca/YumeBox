// SPDX-License-Identifier: AGPL-3.0-only
package backup

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/automation"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/YumeYucca/YumeBox-Desktop/internal/substore"
	_ "golang.org/x/image/webp"
)

const wallpaperFile = "files/moe-wallpaper/wallpaper.dat"

type Sidebar struct {
	Blend      string  `json:"blend"`
	Blur       float64 `json:"blurRadiusDp"`
	Noise      float64 `json:"noiseCoefficient"`
	Brightness float64 `json:"brightness"`
	Contrast   float64 `json:"contrast"`
	Saturation float64 `json:"saturation"`
}
type Appearance struct {
	Language        string   `json:"appLanguage,omitempty"`
	Zoom            float64  `json:"moeWallpaperZoom,omitempty"`
	X               float64  `json:"moeWallpaperBiasX"`
	Y               float64  `json:"moeWallpaperBiasY"`
	Style           *Sidebar `json:"moeSidebarStyle,omitempty"`
	Classic         bool     `json:"classicHomeEnabled"`
	Glass           *bool    `json:"liquidGlassEnabled,omitempty"`
	Theme           string   `json:"themeMode"`
	Color           int64    `json:"themeAccentColorArgb"`
	Quote           string   `json:"moeHomeQuote"`
	Author          string   `json:"moeHomeQuoteAuthor"`
	Flat            bool     `json:"reduceTransparency"`
	Expanded        bool     `json:"moeSidebarExpanded"`
	SystemWallpaper bool     `json:"useSystemWallpaper"`
}
type Display struct {
	Sort   string `json:"sortMode"`
	Layout string `json:"displayMode"`
}
type Backend struct{ ID, Name, Endpoint string }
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

// Snapshots embed Library to also read earlier profile-only snapshots.
type Desktop struct {
	Version  int
	Settings storage.Settings
	Service  substore.Config
}
type Bundle struct {
	Desktop *Desktop
	SubData map[string][]byte
	profile.Library
	Appearance *Appearance
	Display    *Display
	Wallpaper  []byte
	Backends   *[]Backend
	Wifi       *automation.Policy
}

func Capture(l profile.Library, cfg storage.Settings, list []Backend, policy automation.Policy) Bundle {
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
	app.Zoom, app.X, app.Y = cfg.Zoom, cfg.BiasX, cfg.BiasY
	app.Style = &Sidebar{cfg.Blend, cfg.Blur, cfg.Noise, cfg.Brightness, cfg.Contrast, cfg.Saturation}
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
	return Bundle{Library: l, Appearance: &app, Display: &display, Backends: &list, Wifi: &policy}
}
func (b Bundle) Settings(local storage.Settings) storage.Settings {
	if b.Desktop != nil {
		return b.Desktop.Settings
	}
	if app := b.Appearance; app != nil {
		local.Theme = map[string]string{"Auto": "跟随系统", "Light": "浅色", "Dark": "深色"}[app.Theme]
		if local.Theme == "" {
			local.Theme = "跟随系统"
		}
		local.Accent = fmt.Sprintf("#%06X", app.Color&0xffffff)
		local.Quote, local.Author = app.Quote, app.Author
		local.Flat, local.Collapsed = app.Flat, !app.Expanded
		local.Wallpaper = ""
		local.Source = "moe"
		local.Classic = app.Classic
		if app.Glass != nil {
			local.NoLens = !*app.Glass
		}
		if slices.Contains([]string{"System", "Zh", "ZhHant", "Ja", "En", "Ru"}, app.Language) {
			local.Language = app.Language
		}
		local.Zoom, local.BiasX, local.BiasY = min(4, max(1, app.Zoom)), min(1, max(-1, app.X)), min(1, max(-1, app.Y))
		if st := app.Style; st != nil {
			if slices.Contains(storage.Blends, st.Blend) {
				local.Blend = st.Blend
			}
			local.Blur, local.Noise = min(100, max(0, st.Blur)), min(.1, max(0, st.Noise))
			local.Contrast, local.Saturation, local.Brightness = min(3, max(0, st.Contrast)), min(3, max(0, st.Saturation)), min(1, max(-1, st.Brightness))
		}
	}
	if d := b.Display; d != nil {
		local.Order = "原始顺序"
		switch d.Sort {
		case "BY_NAME":
			local.Order = "按名称"
		case "BY_LATENCY":
			local.Order = "按延迟"
		}
		local.Layout = "列表"
		if strings.HasPrefix(d.Layout, "DOUBLE_") {
			local.Layout = "卡片"
		}
	}
	return local
}
func (b *Bundle) LoadWallpaper(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := profile.Read(f)
	if err != nil {
		return err
	}
	b.Wallpaper = data
	return checkImage(data)
}
func checkImage(data []byte) error {
	info, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || info.Width < 1 || info.Height < 1 || info.Width > 16384 || info.Height > 16384 || info.Width*info.Height > 32_000_000 {
		return errors.New("壁纸格式或尺寸无效")
	}
	return nil
}
func SaveWallpaper(root string, data []byte) (string, error) {
	if err := checkImage(data); err != nil {
		return "", err
	}
	dir := filepath.Join(root, "wallpapers")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%x.dat", sha256.Sum256(data)))
	tmp, err := os.CreateTemp(dir, "image-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil || closeErr != nil {
		return "", errors.Join(err, closeErr)
	}
	return path, os.Rename(tmp.Name(), path)
}
func (b Backend) android() (androidBackend, error) {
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
	_, err = out.desktop()
	return out, err
}
func (b androidBackend) desktop() (Backend, error) {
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
	return Backend{b.ID, b.Name, endpoint}, nil
}
func (b Bundle) MergeWith(local Bundle) Bundle {
	out := local
	if b.SubData != nil {
		out.SubData = make(map[string][]byte)
		for k, data := range b.SubData {
			out.SubData[k] = data
		}
		for k, data := range local.SubData {
			out.SubData[k] = data
		}
	}
	out.Library = Merge(local.Library, b.Library)
	if b.Backends != nil && local.Backends != nil {
		list := slices.Clone(*local.Backends)
		for _, entry := range *b.Backends {
			if !slices.ContainsFunc(list, func(old Backend) bool { return old.ID == entry.ID || old.Endpoint == entry.Endpoint }) {
				list = append(list, entry)
			}
		}
		out.Backends = &list
	}
	if local.Wifi != nil && b.Wifi != nil {
		policy := *local.Wifi
		policy.Rules = slices.Clone(policy.Rules)
		for _, r := range b.Wifi.Rules {
			if !slices.ContainsFunc(policy.Rules, func(old automation.Rule) bool { return old.SSID == r.SSID }) {
				policy.Rules = append(policy.Rules, r)
			}
		}
		if len(policy.Rules) != len(local.Wifi.Rules) {
			policy.Enabled = false
		}
		out.Wifi = &policy
	}
	return out
}
