// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"slices"
	"strconv"
	"sync"

	"github.com/YumeYucca/YumeBox/internal/model"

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
	theme, language, quote, author string
	font                           string
	fontWeight, fontSize           int
}

func (a *workspace) appearanceDraft(current model.Settings) *appearanceDraft {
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
		theme: current.Theme, language: current.Language,
		font: current.Font, fontWeight: fontWeight, fontSize: fontSize,
		quote: current.Quote, author: current.Author,
	}
}

func (a *workspace) syncAppearance() *appearanceDraft {
	d := a.settings.appearance
	if d == nil {
		d = a.appearanceDraft(a.cfg.Peek())
		a.settings.appearance = d
	}
	cfg := a.cfg.Peek()
	if d.theme != cfg.Theme || d.language != cfg.Appearance.Language || d.quote != cfg.Quote ||
		d.author != cfg.Author || d.font != cfg.Font || d.fontWeight != cfg.FontWeight || d.fontSize != cfg.FontSize {
		next := cfg
		next.Theme, next.Quote, next.Author = d.theme, d.quote, d.author
		next.Appearance.Language = d.language
		next.Font, next.FontWeight, next.FontSize = d.font, d.fontWeight, d.fontSize
		languageChanged := next.Appearance.Language != cfg.Appearance.Language
		a.cfg.Set(next)
		if next.Theme != cfg.Theme || next.Font != cfg.Font || next.FontWeight != cfg.FontWeight || next.FontSize != cfg.FontSize {
			a.theme(next)
		}
		a.scheduleSettingsSave()
		if languageChanged {
			a.after(0, func() {
				if a.setWin != nil {
					w := a.setWin
					a.setWin = nil
					w.Close()
					a.openSettings("外观")
				}
			})
		}
	}
	return d
}

func (a *workspace) appearancePage(pal *palette) {
	d := a.syncAppearance()
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("主题"), "", func() {
			segmented("theme", &d.theme, []string{"跟随系统", "浅色", "深色"},
				[]string{a.tr("跟随系统"), a.tr("浅色"), a.tr("深色")})
		})
		settingRow(pal, a.tr("语言"), "", func() {
			popup("language", &d.language, []string{"System", "Zh", "ZhHant", "En", "Ja", "Ru"}, func(v string) string {
				return map[string]string{"System": a.tr("跟随系统"), "Zh": "简体中文", "ZhHant": "繁體中文", "En": "English", "Ja": "日本語", "Ru": "Русский"}[v]
			}, 160, pal)
		})
	})
}

func (a *workspace) fontsPage(pal *palette) {
	d := a.syncAppearance()
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("字体"), "", func() {
			a.searchPopup("ui-font", &d.font, uiFonts(d.font), func(v string) string {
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
			popup("ui-font-size", &d.fontSize, sizes, func(s int) string { return strconv.Itoa(s) }, 100, pal)
		})
		settingRow(pal, a.tr("字重"), "", func() {
			weights := []int{300, 400, 500, 600}
			if !slices.Contains(weights, d.fontWeight) {
				weights = append(weights, d.fontWeight)
				slices.Sort(weights)
			}
			popup("ui-font-weight", &d.fontWeight, weights, func(w int) string {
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

func (a *workspace) homeSettingsPage(pal *palette) {
	d := a.syncAppearance()
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("文案"), "", func() {
			textField("quote", &d.quote, a.tr("文案"), 300, pal)
		})
		settingRow(pal, a.tr("作者"), "", func() {
			textField("author", &d.author, a.tr("作者"), 220, pal)
		})
	})
}
