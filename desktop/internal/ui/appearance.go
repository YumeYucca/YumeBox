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

package ui

import (
	"slices"
	"strconv"
	"sync"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"

	"github.com/egoist/mygo/ui"
)

var (
	fontListOnce sync.Once
	fontList     []string
)

// uiFonts lists the families the UI font setting offers, the system
// default first.
func uiFonts(current string) []string {
	fontListOnce.Do(func() {
		families := ui.FontFamilies()
		fontList = make([]string, 1, len(families)+2)
		for _, f := range families {
			fontList = append(fontList, f.Name)
		}
	})
	options := fontList
	if current != "" && !slices.Contains(options, current) {
		options = append([]string{"", current}, options[1:]...)
	}
	return options
}

type appearanceDraft struct {
	theme, language, material string
	font                      string
	fontWeight, fontSize      int
}

func (a *workspace) appearanceDraft(current model.Settings) *appearanceDraft {
	if current.Theme != "浅色" && current.Theme != "深色" {
		current.Theme = "跟随系统"
	}
	if current.Material != "system" {
		current.Material = "none"
	}
	if current.Language == "" {
		current.Language = "System"
	}
	fontWeight := current.FontWeight
	if fontWeight < 100 || fontWeight > 900 {
		fontWeight = 400
	}
	fontSize := current.FontSize
	if fontSize < model.MinFontSize || fontSize > model.MaxFontSize {
		fontSize = model.DefaultFontSize
	}
	return &appearanceDraft{
		theme: current.Theme, language: current.Language, material: current.Material,
		font: current.Font, fontWeight: fontWeight, fontSize: fontSize,
	}
}

func (a *workspace) ensureAppearanceDraft() *appearanceDraft {
	d := a.settings.appearance
	if d == nil {
		d = a.appearanceDraft(a.cfg.Peek())
		a.settings.appearance = d
	}
	return d
}

func (a *workspace) applyAppearanceDraft() {
	d := a.ensureAppearanceDraft()
	cfg := a.cfg.Peek()
	if d.theme == cfg.Theme && d.language == cfg.Appearance.Language && d.material == cfg.Material &&
		d.font == cfg.Font && d.fontWeight == cfg.FontWeight && d.fontSize == cfg.FontSize {
		return
	}
	next := cfg
	next.Theme, next.Material = d.theme, d.material
	next.Appearance.Language = d.language
	next.Font, next.FontWeight, next.FontSize = d.font, d.fontWeight, d.fontSize
	languageChanged := next.Appearance.Language != cfg.Appearance.Language
	themeChanged := next.Theme != cfg.Theme || next.Font != cfg.Font || next.FontWeight != cfg.FontWeight || next.FontSize != cfg.FontSize
	materialChanged := next.Material != cfg.Material
	if themeChanged {
		// Update theme source before a.cfg.Set so bindWindowTheme resolves
		// ThemeSystem with the OS appearance on the first pass.
		rememberTheme(next)
		a.themeSource(next.Theme)
	}
	a.cfg.Set(next)
	if themeChanged {
		a.applySettingsMaterial()
		a.invalidate()
	}
	if materialChanged {
		a.applySettingsMaterial()
		if !themeChanged {
			a.invalidate()
		}
	}
	a.scheduleSettingsSave()
	if languageChanged {
		if w := a.setWin; w != nil && !w.IsDestroyed() {
			w.SetTitle(a.tr("设置"))
		}
		if w := a.editWin; w != nil && !w.IsDestroyed() {
			w.SetTitle(a.tr("配置编辑器"))
		}
		if w := a.settings.pacWin; w != nil && !w.IsDestroyed() {
			w.SetTitle(a.tr("PAC 脚本"))
		}
		if !themeChanged && !materialChanged {
			a.invalidate()
		}
	}
}

func appearanceChoice[T comparable](field *T, onChange func()) *Signal[T] {
	sig := ui.NewSignal(*field)
	watchPreference(sig, func() {
		*field = sig.Peek()
		onChange()
	})
	return sig
}

func (a *workspace) appearancePage(pal *palette) {
	d := a.ensureAppearanceDraft()
	settingsGroup(pal, "", "", func() {
		label := a.tr("显示日志页面")
		settingRow(pal, label, "", func() {
			SettingSwitch("show-logs", label, func() bool { return a.cfg.Get().ShowLogs }, func(on bool) {
				next := a.cfg.Peek()
				next.ShowLogs = on
				if !on && a.page.Peek() == "日志" {
					a.navigate("首页")
				}
				a.cfg.Set(next)
				a.scheduleSettingsSave()
			})
		})
		settingRow(pal, a.tr("主题"), "", func() {
			a.segmented("theme", appearanceChoice(&d.theme, a.applyAppearanceDraft), []string{"跟随系统", "浅色", "深色"},
				[]string{a.tr("跟随系统"), a.tr("浅色"), a.tr("深色")})
		})
		if supportsWindowMaterial() {
			settingRow(pal, a.tr("窗口材质"), a.tr("用于设置窗口的侧栏和外沿"), func() {
				a.segmented("window-material", appearanceChoice(&d.material, a.applyAppearanceDraft), []string{"none", "system"},
					[]string{a.tr("关闭"), a.tr("系统材质")})
			})
		}
		settingRow(pal, a.tr("语言"), "", func() {
			popup("language", appearanceChoice(&d.language, a.applyAppearanceDraft), []string{"System", "Zh", "ZhHant", "En", "Ja", "Ru"}, func(v string) string {
				return map[string]string{"System": a.tr("跟随系统"), "Zh": "简体中文", "ZhHant": "繁體中文", "En": "English", "Ja": "日本語", "Ru": "Русский"}[v]
			}, 160, pal)
		})
		settingRow(pal, a.tr("界面字体"), "", func() {
			a.searchPopup("ui-font", appearanceChoice(&d.font, a.applyAppearanceDraft), uiFonts(d.font), func(v string) string {
				if v == "" {
					return a.tr("系统默认")
				}
				return v
			}, 220, pal)
		})
		settingRow(pal, a.tr("字号"), "", func() {
			sizes := []int{12, 13, 14, 15, 16, 18, 20}
			if !slices.Contains(sizes, d.fontSize) {
				sizes = append(sizes, d.fontSize)
				slices.Sort(sizes)
			}
			popup("ui-font-size", appearanceChoice(&d.fontSize, a.applyAppearanceDraft), sizes, func(s int) string { return strconv.Itoa(s) }, 100, pal)
		})
		settingRow(pal, a.tr("字重"), "", func() {
			weights := []int{300, 400, 500, 600}
			if !slices.Contains(weights, d.fontWeight) {
				weights = append(weights, d.fontWeight)
				slices.Sort(weights)
			}
			popup("ui-font-weight", appearanceChoice(&d.fontWeight, a.applyAppearanceDraft), weights, func(w int) string {
				switch w {
				case 300:
					return a.tr("细体")
				case 400:
					return a.tr("常规")
				case 500:
					return a.tr("中等")
				case 600:
					return a.tr("半粗")
				}
				return strconv.Itoa(w)
			}, 140, pal)
		})
	})
}
