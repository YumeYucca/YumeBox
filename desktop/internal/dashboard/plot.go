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

package dashboard

import (
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	DotPitch    = 9
	DotDiameter = 5
)

// TrafficPlot renders the last minute in both the desktop and browser dashboards.
func TrafficPlot(metrics ui.Reader[*traffic.Metrics], width func() float32, fontSize float32, title, empty string) {
	view := ui.Current()
	hover := ui.NewSignal(-1)
	// Hover only repaints the highlight, keeping the sampled columns.
	type plot struct {
		values []traffic.Column
		peak   int64
	}
	dots := ui.NewMemo(func() *plot {
		v := metrics.Get().Columns(traffic.PlotSpan, max(2, int(width()/DotPitch+.5)))
		d := &plot{values: v, peak: 1}
		for _, b := range v {
			d.peak = max(d.peak, b.Down+b.Up)
		}
		return d
	})
	grid := ui.Box().Key("traffic-grid").Label(title).Focusable().Style(s.Width(s.Fill), s.Height(func() float32 {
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
		pal := view.Theme()
		rows := max(2, int(r.H/DotPitch+.5))
		dx, dy := (r.W-6)/float32(len(d.values)-1), (r.H-6)/float32(rows-1)
		size := float32(DotDiameter)
		active := hover.Get()
		for x, b := range d.values {
			level := float32(b.Down+b.Up) * float32(rows) / (float32(d.peak) * 1.1)
			for y := range rows {
				fill := min(1, max(0, level-float32(y)))
				tone := pal.Text.Alpha(.09 + fill*(.74-.25*float32(y)/float32(rows)))
				if x == active {
					tone = pal.Success.Alpha(.24 + .76*fill)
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
			label := empty
			if v.Sampled {
				when := metrics.Get().Sampled.Add(-traffic.PlotSpan * time.Duration(len(d.values)-1-i) / time.Duration(len(d.values)))
				label = when.Format("15:04:05") + "   ↓ " + traffic.FormatBytes(v.Down) + "/s   ↑ " + traffic.FormatBytes(v.Up) + "/s"
			}
			font := s.Of(s.FontSize(fontSize), s.FontFeatures("tnum"))
			w := min(width(), ui.Current().ShapeText(label, font, 0).Width+22)
			left := min(width()-w, max(0, width()*float32(i)/float32(len(d.values)-1)-w/2))
			ui.Text(label).Style(font, s.Position(s.Absolute), s.Top(0), s.Left(left), s.Width(w), s.Padding(6, 10), s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText), s.Radius(8), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
}
