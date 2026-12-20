// SPDX-License-Identifier: AGPL-3.0-only

package model

import (
	"fmt"
	"slices"
	"strings"
)

// Legacy Android v1 wire fields kept for backup compatibility. The desktop
// app no longer has Liquid Glass settings and ignores them when restoring.
type BackupSidebarStyle struct {
	Blend      string  `json:"blend"`
	Blur       float64 `json:"blurRadiusDp"`
	Noise      float64 `json:"noiseCoefficient"`
	Brightness float64 `json:"brightness"`
	Contrast   float64 `json:"contrast"`
	Saturation float64 `json:"saturation"`
}
type BackupAppearance struct {
	Language string              `json:"appLanguage,omitempty"`
	Style    *BackupSidebarStyle `json:"moeSidebarStyle,omitempty"`
	Classic  bool                `json:"classicHomeEnabled"`
	Glass    *bool               `json:"liquidGlassEnabled,omitempty"`
	Theme    string              `json:"themeMode"`
	Color    int64               `json:"themeAccentColorArgb"`
	Quote    string              `json:"moeHomeQuote"`
	Author   string              `json:"moeHomeQuoteAuthor"`
	Flat     bool                `json:"reduceTransparency"`
	Expanded bool                `json:"moeSidebarExpanded"`
}
type Display struct {
	Sort   string `json:"sortMode"`
	Layout string `json:"displayMode"`
}
type Backend struct{ ID, Name, Endpoint string }

// DesktopProfile carries profile fields the Android v1 payload cannot store.
type DesktopProfile struct {
	ID        string
	UserAgent string
	UpdatedAt int64
}

// Snapshots embed Library to also read earlier profile-only snapshots.
type Desktop struct {
	Version  int
	Settings Settings
	Profiles []DesktopProfile
	Backends *[]Backend
}
type Bundle struct {
	Desktop *Desktop
	Library
	Appearance *BackupAppearance
	Display    *Display
	Backends   *[]Backend
}

func (b *Bundle) WithDesktop(cfg Settings) {
	desktop := &Desktop{Version: 1, Settings: cfg}
	if b.Backends != nil {
		list := slices.Clone(*b.Backends)
		desktop.Backends = &list
	}
	for _, p := range b.Library.Profiles {
		desktop.Profiles = append(desktop.Profiles, DesktopProfile{ID: p.ID, UserAgent: p.UserAgent, UpdatedAt: p.UpdatedAt})
	}
	b.Desktop = desktop
}

// UseDesktop applies desktop-only fields after a bundle is read or loaded
// from the restore snapshot: full controller endpoints and the profile
// fields the Android v1 payload does not carry.
func (b *Bundle) UseDesktop() {
	if b.Desktop == nil {
		return
	}
	if len(b.Desktop.Profiles) > 0 {
		extras := make(map[string]DesktopProfile, len(b.Desktop.Profiles))
		for _, extra := range b.Desktop.Profiles {
			extras[extra.ID] = extra
		}
		for i := range b.Library.Profiles {
			p := &b.Library.Profiles[i]
			if extra, ok := extras[p.ID]; ok {
				p.UserAgent = extra.UserAgent
				if extra.UpdatedAt > 0 {
					p.UpdatedAt = extra.UpdatedAt
				}
			}
		}
	}
	if b.Desktop.Backends != nil {
		list := slices.Clone(*b.Desktop.Backends)
		b.Backends = &list
	}
}

func (b Bundle) Settings(local Settings) Settings {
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
		local.Collapsed = !app.Expanded
		if slices.Contains([]string{"System", "Zh", "ZhHant", "Ja", "En", "Ru"}, app.Language) {
			local.Language = app.Language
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

func (b Bundle) MergeWith(local Bundle) Bundle {
	out := local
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
	return out
}

func Merge(local, incoming Library) Library {
	if len(local.Profiles) == 0 {
		return incoming
	}
	out := Library{Active: local.Active, Profiles: slices.Clone(local.Profiles)}
	for _, p := range incoming.Profiles {
		if _, ok := local.Find(p.ID); !ok {
			out.Profiles = append(out.Profiles, p)
		}
	}
	return out
}

// RestoreState is the typed set of keys committed atomically by a restore.
type RestoreState struct {
	Snapshot any
	Profiles Library
	Settings Settings
	Backends *[]Backend
}
