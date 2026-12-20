// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	violet = s.Hex("#7058b8")
	ocean  = s.Hex("#236eaa")
	mint   = s.Hex("#087858")
)

func (a *workspace) overview(pal *palette, cfg model.Settings) {
	c := ui.Current()
	sz := c.Size().Get()
	h := sz.Height
	narrow := sz.Width < 840
	gap, pad := float32(14), float32(20)
	if narrow {
		gap, pad = 10, 14
	}
	ui.ScrollView().Key("home").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Padding(14, pad, pad, pad), s.Gap(gap)).Children(func() {
			ui.Row().Style(s.Align(s.End), s.Padding(0, 4, 2, 4), s.TextColor(pal.text)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(5)).Children(func() {
					size := float32(32)
					if h < 625 {
						size = 26
					}
					ui.Text(greeting(a.clock.Get())).Style(s.FontSize(fontPx(size)), s.LetterSpacing(-0.8), s.FontWeight(700), s.TextColor(pal.text))
					if cfg.Quote != "" {
						ui.Text(cfg.Quote).Style(s.FontSize(fontPx(15)), s.FontWeight(500), s.TextColor(pal.text), s.MaxLines(2))
					}
					if cfg.Author != "" {
						ui.Text("—  "+cfg.Author).Style(s.TextColor(pal.textMuted), s.FontSize(fontPx(12.5)), s.SingleLine(true))
					}
				})
				if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
					raised(ui.Row().Style(s.Gap(6), s.Padding(5, 10), s.Radius(12), s.Background(pal.chip), s.Align(s.Center)), pal).Children(func() {
						symbol("clock", 14)
						elapsed := max(0, int(a.clock.Get().Sub(st.Started).Seconds()))
						ui.Textf("%02d:%02d:%02d", elapsed/3600, elapsed/60%60, elapsed%60).Style(s.FontSize(fontPx(12.5)), s.FontWeight(600), s.TextColor(pal.text))
					})
				}
			})
			ui.Row().Style(s.Height(138), s.NoShrink(true), s.Align(s.Stretch), s.Gap(gap)).Children(func() {
				a.speedPane(pal, cfg, narrow)
				a.shortcutPane(pal, cfg, true)
				a.shortcutPane(pal, cfg, false)
			})
			a.launchBar(pal, cfg, narrow)
		})
	})
}

func frostedPane(cfg model.Settings, pal *palette, el ui.Element) ui.Element {
	_ = cfg
	return el.Style(s.Background(pal.chip), s.TextColor(pal.text), s.Overflow(s.Clip), s.Radius(12))
}

func paneHeader(iconName, label string, color s.Color) {
	ui.Row().Style(s.Gap(8), s.TextColor(color), s.Align(s.Center)).Children(func() {
		pageSymbol(iconName, 16)
		ui.Text(label).Style(s.FontWeight(600), s.FontSize(fontPx(12.5)), s.Grow(1), s.SingleLine(true))
		symbol("right", 13)
	})
}
