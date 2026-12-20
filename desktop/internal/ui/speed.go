// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/traffic"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) speedPane(c *ui.Context, pal *palette, cfg model.Settings, narrow bool) {
	weight := float32(1.5)
	if narrow {
		weight = 1.28
	}
	pane := frostedPane(c, cfg, pal, ui.Column(c)).Grow(weight).Basis(0).Cursor(ui.CursorPointer)
	if pane.Hovered() {
		pane.Background(pal.card)
	}
	pane.Children(func() {
		ui.Column(c).Padding(16, 17, 0, 17).Gap(12).Children(func() {
			paneHeader(c, "activity", a.tr("实时速率"), mint)
			ui.Row(c).Gap(5).Children(func() {
				for _, down := range []bool{true, false} {
					color, arrow := violet, "up"
					if down {
						color, arrow = mint, "down"
					}
					value := func() string {
						m := a.metrics.Get()
						if down {
							return formatBytes(m.Down)
						}
						return formatBytes(m.Up)
					}
					ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
						ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, symbols[arrow]).Size(16, 16).TextColor(color)
							parts := strings.Fields(value())
							ui.Text(c, parts[0]).FontSize(23).FontWeight(700).SingleLine()
						})
						parts := strings.Fields(value())
						unit := "/s"
						if len(parts) > 1 {
							unit = parts[1] + "/s"
						}
						ui.Text(c, unit).FontSize(13).TextColor(pal.textMuted).Margin(0, 0, 0, 20)
					})
				}
			})
		})
		a.rateChart(c, pal, false)
	})
	if pane.Clicked() {
		a.navigate("流量统计")
	}
}

func (a *workspace) rateChart(c *ui.Context, pal *palette, grid bool) {
	series := a.metrics.Get().Rates
	chart := ui.Box(c).Grow(1).MinWidth(0).MinHeight(0)
	if !grid {
		chart.Height(30).Shrink(0)
	}
	accentMint, accentViolet, grey := mint, violet, pal.divider
	chart.Draw(func(p *ui.Painter, r ui.Rect) {
		if grid {
			for i := range 4 {
				y := r.Y + float32(i)*(r.H-3)/3
				p.Line(r.X, y, r.X+r.W, y, 1, grey)
			}
		}
		drawRates(p, r, series, accentMint, accentViolet)
	})
}

func drawRates(p *ui.Painter, r ui.Rect, series [traffic.SampleCount]traffic.Rate, mint, violet ui.Color) {
	if r.W <= 0 || r.H < 5 {
		return
	}
	var peak int64
	for _, point := range series {
		peak = max(peak, point.Up, point.Down)
	}
	if peak == 0 {
		return
	}
	step := r.W / float32(len(series)-1)
	for _, down := range []bool{true, false} {
		tint := mint
		if !down {
			tint = violet
		}
		var line ui.Path
		var previousY float32
		for i, sample := range series {
			rate := sample.Up
			if down {
				rate = sample.Down
			}
			x := r.X + float32(i)*step
			y := r.Y + 2 + (r.H-5)*(1-float32(rate)/float32(peak))
			if i == 0 {
				line.MoveTo(x, y)
			} else {
				line.QuadTo(x-.75*step, previousY, x-.5*step, (previousY+y)/2)
				line.QuadTo(x-.25*step, y, x, y)
			}
			previousY = y
		}
		p.StrokePath(&line, 1.8, tint.Alpha(.94))
		line.LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
		p.FillPathGradient(&line, ui.LinearGradient{Angle: 180, From: tint.Alpha(.22), To: tint.Alpha(.035)})
	}
}
