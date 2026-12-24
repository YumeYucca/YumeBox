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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) homeDashboard(pal *palette, width func() float32) {
	ui.Column().Key("traffic").Style(s.MinWidth(0), s.Gap(homeSectionGap), s.Padding(homeSectionPadding, 0, 0, 0)).Children(func() {
		a.trafficStats(pal)
		a.trafficPlot(pal, width)
	})
}

func (a *workspace) trafficStats(pal *palette) {
	number := homeMetricStyle(pal)
	reading := ui.ContentTransition{Numeric: true, Animation: navMotion}
	// Reserve the download rate's widest normal reading so upload stays put.
	rateWidth := ui.Current().ShapeText("1024.0 MiB/s", number, 0).Width
	homeSectionHeader().Style(s.Wrap(true)).Children(func() {
		for _, down := range []bool{true, false} {
			trafficReading(pal, down, func() string {
				total := "累计上传"
				m := a.metrics.Get()
				value := m.UploadTotal
				if down {
					total = "累计下载"
					value = m.DownloadTotal
				}
				return a.tr(total) + "  " + formatBytes(value)
			}, func() {
				rate := ui.Text(func() string {
					m := a.metrics.Get()
					if down {
						return formatBytes(m.Down) + "/s"
					}
					return formatBytes(m.Up) + "/s"
				}).ContentTransition(reading).Style(number)
				if down {
					rate.Style(s.MinWidth(rateWidth))
				}
			})
		}
		today := ui.NewMemo(func() [2]int64 {
			history := a.metrics.Get().History
			if len(history) == 0 || history[0].Day != a.clock.Get().Format(time.DateOnly) {
				return [2]int64{}
			}
			return [2]int64{history[0].Down, history[0].Up}
		})
		ui.Text(func() string {
			v := today.Get()
			return a.tr("今日") + "  " + formatBytes(v[0]+v[1])
		}).ContentTransition(reading).Style(homeSummaryStyle(pal), s.MarginLeft(s.AutoMargin)).Tooltip(func() string {
			v := today.Get()
			return a.tr("下载") + " " + formatBytes(v[0]) + " · " + a.tr("上传") + " " + formatBytes(v[1])
		})
	})
}

func trafficReading(pal *palette, down bool, hint func() string, content func()) ui.Element {
	icon, tone := "up", pal.textMuted
	if down {
		icon, tone = "down", pal.success
	}
	row := ui.Row().Style(s.Gap(4), s.Align(s.Center)).Tooltip(hint)
	row.Children(func() {
		symbol(icon, 18).Style(s.TextColor(tone), s.NoShrink(true))
		content()
	})
	return row
}

func (a *workspace) trafficPlot(pal *palette, width func() float32) {
	hover := ui.NewSignal(-1)
	// Hover only repaints the highlight, keeping the sampled columns.
	type plot struct {
		values []traffic.Column
		peak   int64
	}
	dots := ui.NewMemo(func() *plot {
		v := a.metrics.Get().Columns(traffic.PlotSpan, max(2, int(width()/homeDotPitch+.5)))
		d := &plot{values: v, peak: 1}
		for _, b := range v {
			d.peak = max(d.peak, b.Down+b.Up)
		}
		return d
	})
	grid := ui.Box().Key("traffic-grid").Label(a.tr("实时流量")).Focusable().Style(s.Width(s.Fill), s.Height(func() float32 {
		return min(175, max(84, ui.Current().Size().Get().Height*.15))
	}))
	reset := func(in bool) {
		if !in {
			hover.Set(-1)
		}
	}
	grid.OnHover(reset).OnFocus(reset).OnPointerMove(func(x, y float32) {
		last := len(dots.Get().values) - 1
		hover.Set(min(last, max(0, int(x/width()*float32(last)+.5))))
	}).OnKey(func(k ui.KeyEvent) bool {
		last, i := len(dots.Get().values)-1, hover.Peek()
		switch k.Key {
		case ui.KeyEscape:
			hover.Set(-1)
		case ui.KeyLeft, ui.KeyRight:
			if i < 0 {
				i = last
			} else if k.Key == ui.KeyLeft {
				i--
			} else {
				i++
			}
			hover.Set(min(last, max(0, i)))
		default:
			return false
		}
		return true
	})
	ui.Effect(func() {
		_ = dots.Get()
		_ = hover.Get()
		grid.Repaint()
	})
	grid.Draw(func(p *ui.Painter, r ui.Rect) {
		d := dots.Get()
		if r.W < 8 || r.H < 8 {
			return
		}
		rows := max(2, int(r.H/homeDotPitch+.5))
		dx, dy := (r.W-6)/float32(len(d.values)-1), (r.H-6)/float32(rows-1)
		size := float32(homeDotDiameter)
		active := hover.Get()
		for x, b := range d.values {
			level := float32(b.Down+b.Up) * float32(rows) / (float32(d.peak) * 1.1)
			for y := range rows {
				fill := min(1, max(0, level-float32(y)))
				tone := pal.text.Alpha(.09 + fill*(.74-.25*float32(y)/float32(rows)))
				if x == active {
					tone = pal.success.Alpha(.24 + .76*fill)
				}
				p.Fill(ui.Rect{X: r.X + 3 + float32(x)*dx - size/2, Y: r.Y + r.H - 3 - float32(y)*dy - size/2, W: size, H: size}, tone, size/2)
			}
		}
	})
	grid.Children(func() {
		ui.Dynamic(func() {
			i, d := hover.Get(), dots.Get()
			if i < 0 || i >= len(d.values) {
				return
			}
			v := d.values[i]
			label := a.tr("暂无流量数据")
			if v.Sampled {
				when := a.metrics.Get().Sampled.Add(-traffic.PlotSpan * time.Duration(len(d.values)-1-i) / time.Duration(len(d.values)))
				label = when.Format("15:04:05") + "   ↓ " + formatBytes(v.Down) + "/s   ↑ " + formatBytes(v.Up) + "/s"
			}
			font := s.Of(s.FontSize(fontPx(12)), s.FontFeatures("tnum"))
			w := min(width(), ui.Current().ShapeText(label, font, 0).Width+22)
			left := min(width()-w, max(0, width()*float32(i)/float32(len(d.values)-1)-w/2))
			ui.Text(label).Style(font, s.Position(s.Absolute), s.Top(0), s.Left(left), s.Width(w), s.Padding(6, 10), s.Background(pal.text), s.TextColor(pal.card), s.Radius(8), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
}
