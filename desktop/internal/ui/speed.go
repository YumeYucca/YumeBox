// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/YumeYucca/YumeBox-Desktop/internal/traffic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) speedPane(cfg storage.Settings, narrow bool) {
	weight := 1.5
	if narrow {
		weight = 1.28
	}
	pane := frosted(ui.Column(), cfg).Style(stretch, s.Grow(float32(weight)), s.Basis(0), s.Cursor(s.CursorPointer), s.Hover(s.Background(sheet)))
	pane.OnClick(func() { a.navigate("流量统计") }).Children(func() {
		glassSurface(cfg)
		ui.Column().Style(s.Padding(16, 17, 0, 17), s.Gap(12)).Children(func() {
			paneHeader("activity", a.tr("实时速率"), mint)
			ui.Row().Style(row, s.Gap(5)).Children(func() {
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
					ui.Column().Style(stretch, s.Basis(0), s.Gap(2)).Children(func() {
						ui.Row().Style(row, s.Gap(4)).Children(func() {
							ui.Icon(symbols[arrow]).Style(s.Width(16), s.Height(16), s.TextColor(color))
							ui.Text(func() string { return strings.Fields(value())[0] }).Style(s.FontSize(23), s.FontWeight(s.Bold), s.SingleLine(true))
						})
						ui.Text(func() string { return strings.Fields(value())[1] + "/s" }).Style(s.Margin(0, 0, 0, 20), muted)
					})
				}
			})
		})
		a.rateChart(false)
	})
}

// Bind the series to the view. Changes to values read inside Draw alone do
// not invalidate the cached drawing in every MyGo renderer.
func (a *workspace) rateChart(grid bool) {
	ui.DynamicOn(func() [traffic.SampleCount]traffic.Rate { return a.metrics.Get().Rates }, func(series [traffic.SampleCount]traffic.Rate) {
		chart := ui.Box().Style(stretch, s.MinHeight(0), s.Width(s.Fill))
		if !grid {
			chart.Style(s.Height(30), s.NoShrink(true))
		}
		chart.Draw(func(p *ui.Painter, r ui.Rect) {
			if grid {
				for i := range 4 {
					y := r.Y + float32(i)*(r.H-3)/3
					p.Line(r.X, y, r.X+r.W, y, 1, p.Theme().Resolve(divider))
				}
			}
			drawRates(p, r, series)
		})
	})
}

func drawRates(p *ui.Painter, r ui.Rect, series [traffic.SampleCount]traffic.Rate) {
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
		tint := p.Theme().Resolve(mint)
		if !down {
			tint = p.Theme().Resolve(violet)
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
				// Each pair of quadratics hits both samples with horizontal tangents.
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
