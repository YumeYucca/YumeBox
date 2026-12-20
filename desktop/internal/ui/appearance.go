// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"

	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
)

type appearanceDraft struct {
	theme, language, blend, quote, author                  string
	accent                                                 ui.Color
	flat, still, classic, noLens                           bool
	blur, noise, brightness, contrast, saturation, clarity float64
}

func (a *workspace) appearanceDraft(current model.Settings) *appearanceDraft {
	if current.Language == "" {
		current.Language = "System"
	}
	return &appearanceDraft{
		theme: current.Theme, language: current.Language, blend: current.Blend,
		quote: current.Quote, author: current.Author, accent: ui.Hex(current.Accent),
		flat: current.Flat, still: current.Still, classic: current.Classic, noLens: current.NoLens,
		blur: current.Blur, noise: current.Noise, brightness: current.Brightness,
		contrast: current.Contrast, saturation: current.Saturation, clarity: current.Clarity,
	}
}

func (d *appearanceDraft) apply(cfg model.Settings) model.Settings {
	cfg.Appearance = model.Appearance{
		Language: d.language, Blend: d.blend, Classic: d.classic, Still: d.still, NoLens: d.noLens,
		Blur: d.blur, Noise: d.noise, Brightness: d.brightness, Contrast: d.contrast,
		Saturation: d.saturation, Clarity: d.clarity,
	}
	cfg.Accent = fmt.Sprintf("#%02X%02X%02X", d.accent.R, d.accent.G, d.accent.B)
	cfg.Theme, cfg.Quote, cfg.Author, cfg.Flat = d.theme, d.quote, d.author, d.flat
	return cfg
}

func (a *workspace) appearancePage(c *ui.Context, pal *palette) {
	d := a.settings.appearance
	if d == nil {
		d = a.appearanceDraft(a.cfg.Peek())
		a.settings.appearance = d
	}
	save := func() {
		previous := a.cfg.Peek()
		next := d.apply(a.preferences())
		login := a.openAtLogin
		a.run("保存设置", func(ctx context.Context) (completion, error) {
			if err := a.settingsSvc.Save(ctx, next, login, login); err != nil {
				return nil, err
			}
			return func() {
				languageChanged := previous.Language != next.Language
				a.cfg.Set(next)
				a.theme(next)
				a.settings.toast = "设置已保存"
				a.invalidate()
				if languageChanged && a.setWin != nil {
					w := a.setWin
					a.setWin = nil
					w.Close()
					a.openSettings("主题与首页")
				}
			}, nil
		})
	}
	sliderRow := func(label, key string, v *float64, lo, hi, step float64) {
		settingRow(c, pal, a.tr(label), "", func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				slider(c, key, v, lo, hi, 240, pal)
				ui.Text(c, fmt.Sprintf("%.4g", *v)).FontSize(12).TextColor(pal.textMuted).Width(42)
			})
		})
	}

	settingsGroup(c, pal, "", "", func() {
		settingRow(c, pal, a.tr("保存更改"), a.tr("保存后立即应用主题与外观设置"), func() {
			saveBtn := buttonElement(c, "save-appearance", a.tr("保存设置"), "", true, 30, 8, false, pal).Disabled(a.busy.Get())
			if saveBtn.Clicked() {
				save()
			}
		})
	})

	settingsGroup(c, pal, "", "", func() {
		settingRow(c, pal, a.tr("主题"), "", func() {
			segmented(c, "theme", &d.theme, []string{"跟随系统", "浅色", "深色"},
				[]string{a.tr("跟随系统"), a.tr("浅色"), a.tr("深色")})
		})
		settingRow(c, pal, a.tr("语言"), "", func() {
			popup(c, "language", &d.language, []string{"System", "Zh", "ZhHant", "En", "Ja", "Ru"}, func(v string) string {
				return map[string]string{"System": a.tr("跟随系统"), "Zh": "简体中文", "ZhHant": "繁體中文", "En": "English", "Ja": "日本語", "Ru": "Русский"}[v]
			}, 160, pal)
		})
		settingRow(c, pal, a.tr("强调色"), "", func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				for _, color := range []string{"#007339", "#4378BC", "#7855B7", "#BE5378"} {
					color := color
					selected := d.accent == ui.Hex(color)
					b := ui.ButtonBase(c.Key("accent-"+color)).Label(color).Size(22, 22).Padding(0).Radius(11).Background(ui.Hex(color))
					if selected {
						b.Border(2, pal.card).Shadow(0, 0, 0, 0, ui.Transparent)
					}
					if b.Hovered() || selected {
						b.Shadow(0, 0, 0, 1.5, pal.accent.Alpha(0.45))
					}
					if b.Clicked() {
						d.accent = ui.Hex(color)
					}
				}
				ui.ColorWell(c, &d.accent).Label(a.tr("强调色"))
			})
		})
	})

	settingsGroup(c, pal, "Liquid Glass", "", func() {
		settingRow(c, pal, a.tr("经典首页"), "", func() {
			toggle(c.Key("classic"), &d.classic, pal)
		})
		settingRow(c, pal, a.tr("减少动效"), "", func() {
			toggle(c.Key("still"), &d.still, pal)
		})
		settingRow(c, pal, a.tr("降低透明度"), "", func() {
			toggle(c.Key("flat"), &d.flat, pal)
		})
		settingRow(c, pal, a.tr("关闭透镜"), "", func() {
			toggle(c.Key("no-lens"), &d.noLens, pal)
		})
		settingRow(c, pal, a.tr("混合模式"), "", func() {
			popup(c, "blend", &d.blend, model.Blends, func(v string) string { return v }, 180, pal)
		})
		sliderRow("清晰度", "clarity", &d.clarity, 0, 1, .01)
		sliderRow("模糊半径", "blur", &d.blur, 0, 100, 1)
		sliderRow("噪点", "noise", &d.noise, 0, .1, .0005)
		sliderRow("亮度", "brightness", &d.brightness, -1, 1, .01)
		sliderRow("对比度", "contrast", &d.contrast, 0, 3, .01)
		sliderRow("饱和度", "saturation", &d.saturation, 0, 3, .01)
		settingRow(c, pal, a.tr("重置"), a.tr("恢复 Liquid Glass 默认参数"), func() {
			b := actionBtn(c, "glass-reset", a.tr("重置"), pal)
			if b.Clicked() {
				defaults := model.MoeDefaults()
				d.clarity, d.blur, d.noise = defaults.Clarity, defaults.Blur, defaults.Noise
				d.brightness, d.contrast, d.saturation = defaults.Brightness, defaults.Contrast, defaults.Saturation
				d.blend = defaults.Blend
			}
		})
	})

	settingsGroup(c, pal, a.tr("首页文案"), "", func() {
		settingRow(c, pal, a.tr("首页文案"), "", func() {
			textField(c, "quote", &d.quote, a.tr("首页文案"), 300, pal)
		})
		settingRow(c, pal, a.tr("作者"), "", func() {
			textField(c, "author", &d.author, a.tr("作者"), 220, pal)
		})
	})
}
