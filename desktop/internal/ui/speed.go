// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/traffic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) speedPane(pal *palette, cfg model.Settings, narrow bool) {
	weight := float32(1.5)
	if narrow {
		weight = 1.28
	}
	pane := frostedPane(cfg, pal, ui.Column()).Style(s.Grow(weight), s.Basis(0), s.Cursor(s.CursorPointer), s.Hover(s.Background(pal.card)))
	pane.Children(func() {
		ui.Column().Style(s.Padding(16, 17, 0, 17), s.Gap(12)).Children(func() {
			paneHeader("activity", a.tr("实时速率"), mint)
			ui.Row().Style(s.Gap(5)).Children(func() {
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
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
						ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
							ui.Icon(symbols[arrow]).Style(s.Width(16), s.Height(16), s.TextColor(color))
							parts := strings.Fields(value())
							ui.Text(parts[0]).Style(s.FontSize(fontPx(23)), s.FontWeight(700), s.SingleLine(true))
						})
						parts := strings.Fields(value())
						unit := "/s"
						if len(parts) > 1 {
							unit = parts[1] + "/s"
						}
						ui.Text(unit).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.Margin(0, 0, 0, 20))
					})
				}
			})
		})
		a.rateChart(pal, false)
	})
	pane.OnClick(func() {
		a.navigate("流量统计")
	})
}

func (a *workspace) rateChart(pal *palette, grid bool) {
	series := a.metrics.Get().Rates
	chart := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	if !grid {
		chart.Style(s.Height(30), s.NoShrink(true))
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

func drawRates(p *ui.Painter, r ui.Rect, series [traffic.SampleCount]traffic.Rate, mint, violet s.Color) {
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
