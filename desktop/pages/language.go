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

package pages

import (
	"slices"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/locale"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var panelLanguages = []string{"System", "Zh", "ZhHant", "En", "Ja", "Ru"}

type panelLanguage struct {
	choice *ui.Signal[string]
	system string
}

func newPanelLanguage(system, saved string) panelLanguage {
	if !slices.Contains(panelLanguages, saved) {
		saved = "System"
	}
	return panelLanguage{choice: ui.NewSignal(saved), system: system}
}

// Non-browser hosts (including the panel test harness) use the source language.
var browserLanguage = func(string) panelLanguage { return newPanelLanguage("Zh", "") }
var panelPref = func(platform, key string) string { return "" }
var savePanelPref = func(platform, key, value string) bool { return false }

func (l panelLanguage) code() string {
	if code := l.choice.Peek(); code != "System" {
		return code
	}
	return l.system
}

func (l panelLanguage) picker(pal *dashboard.Palette, inset func() float32, field s.Attr) {
	title := locale.Text(l.code(), "语言")
	names := map[string]string{
		"System": locale.Text(l.code(), "跟随系统"), "Zh": "简体中文", "ZhHant": "繁體中文",
		"En": "English", "Ja": "日本語", "Ru": "Русский",
	}
	dashboard.SettingsGroupWithInset(pal, "", "", inset, func() {
		dashboard.SettingRow(pal, false, title, "", func() {
			ui.SelectNamed(l.choice, panelLanguages, func(code string) string { return names[code] }).
				Label(title).Style(field)
		})
	})
}
