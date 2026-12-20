// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
)

var (
	violet = ui.Hex("#7058b8")
	ocean  = ui.Hex("#236eaa")
	mint   = ui.Hex("#087858")
)

func (a *workspace) overview(c *ui.Context, pal *palette, cfg model.Settings) {
	_, h := c.Size()
	narrow := func() bool { w, _ := c.Size(); return w < 840 }()
	gap, pad := float32(14), float32(20)
	if narrow {
		gap, pad = 10, 14
	}
	ui.Scroll(c.Key("home")).Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).Padding(14, pad, pad, pad).Gap(gap).Children(func() {
			ui.Row(c).AlignItems(ui.End).Padding(0, 4, 2, 4).TextColor(pal.text).Children(func() {
				ui.Column(c).Grow(1).Gap(5).Children(func() {
					size := float32(32)
					if h < 625 {
						size = 26
					}
					ui.Text(c, greeting(a.clock.Get())).FontSize(size).LetterSpacing(-0.8).FontWeight(700).TextColor(pal.text)
					if cfg.Quote != "" {
						ui.Text(c, cfg.Quote).FontSize(15).FontWeight(500).TextColor(pal.text).MaxLines(2)
					}
					if cfg.Author != "" {
						ui.Text(c, "—  "+cfg.Author).TextColor(pal.textMuted).FontSize(12.5).SingleLine()
					}
				})
				if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
					raised(ui.Row(c).Gap(6).Padding(5, 10).Radius(12).Background(pal.chip).AlignItems(ui.Center), pal).Children(func() {
						symbol(c, "clock", 14)
						elapsed := max(0, int(a.clock.Get().Sub(st.Started).Seconds()))
						ui.Text(c, fmt.Sprintf("%02d:%02d:%02d", elapsed/3600, elapsed/60%60, elapsed%60)).FontSize(12.5).FontWeight(600).TextColor(pal.text)
					})
				}
			})
			ui.Row(c).Height(138).Shrink(0).AlignItems(ui.Stretch).Gap(gap).Children(func() {
				a.speedPane(c, pal, cfg, narrow)
				a.shortcutPane(c, pal, cfg, true)
				a.shortcutPane(c, pal, cfg, false)
			})
			a.launchBar(c, pal, cfg, narrow)
		})
	})
}

func frostedPane(c *ui.Context, cfg model.Settings, pal *palette, el ui.Element) ui.Element {
	el.Background(pal.chip).TextColor(pal.text).Clip()
	_ = cfg
	return el.Radius(12)
}

func paneHeader(c *ui.Context, iconName, label string, color ui.Color) {
	ui.Row(c).Gap(8).TextColor(color).AlignItems(ui.Center).Children(func() {
		pageSymbol(c, iconName, 16)
		ui.Text(c, label).FontWeight(600).FontSize(12.5).Grow(1).SingleLine()
		symbol(c, "right", 13)
	})
}
