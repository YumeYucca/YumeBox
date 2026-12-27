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
	"fmt"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"math"
	"strings"
)

// Keep the idle icon or reading in the layout while the gauge fades over it.
func LatencyOverlay(idle ui.Element, running func() bool, size float32) {
	fade := ui.Animate(&ui.Transition{Opacity: true, Animation: navMotion})
	idle.Style(s.Opacity(func() float32 {
		if running() {
			return 0
		}
		return 1
	}), fade)
	// Inactive rows need neither a rotating icon nor an animation clock.
	// The absolute overlay leaves the measured label width unchanged.
	ui.Show(running, func() {
		ui.Box().PassThrough(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			s.Align(s.Center), s.Justify(s.Center),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), fade,
		).Children(func() { LatencyGauge(running, size) })
	})
}

type Reading struct {
	Label string
	Tone  LatencyTone
}

func LatencyChip(pal *Palette, group string, member proxy.Member, test string, value ui.Reader[Reading], running func() bool, measure func()) ui.Element {
	node := string(member)
	h := max(18, fontPx(18))
	return ui.ButtonBase().Key(fmt.Sprintf("measure-%q-%q", group, member)).
		Label(func() string { return value.Get().Label + " · " + node }).Tooltip(test+" · "+node).
		Style(s.Height(h), s.Radius(h/2), s.MinWidth(max(42, fontPx(42))), s.Padding(0, 6), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tone := value.Get().Tone
				color := pal.LatencyColor(tone)
				measuring := running()
				if measuring {
					color = pal.Accent
				}
				fill := pal.Panel.Mix(color, .10)
				if !measuring && tone == LatencyPing {
					fill = pal.NodePing
				}
				return s.Of(
					s.TextColor(color), s.Background(fill),
					s.Hover(s.Background(pal.Panel.Mix(color, .16))),
					s.Pressed(s.Background(pal.Panel.Mix(color, .22))),
				)
			}), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
		).Children(func() {
		label := ui.Text(func() string { return value.Get().Label }).
			ContentTransition(ui.ContentTransition{Numeric: true, Animation: navMotion}).Style(
			s.FontSize(fontPx(10.5)), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true))
		LatencyOverlay(label, running, max(12, fontPx(12)))
	}).OnClick(measure)
}

type Surface struct {
	Fill, Hover, Pressed, Outline s.Color
	OutlinePx                     float32
}

func (m Surface) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	fill := m.Fill
	if m.Hover.IsSet() && !p.Disabled() {
		switch {
		case m.Pressed.IsSet() && p.Pressed():
			fill = m.Pressed
		case p.Hovered():
			fill = m.Hover
		}
	}
	scale := p.Scale()
	// Round both edges independently so adjacent virtual rows always meet.
	snap := func(v float32) float32 { return float32(math.Floor(float64(v*scale)+.501)) / scale }
	right, bottom := snap(box.X+box.W), snap(box.Y+box.H)
	box.X, box.Y = snap(box.X), snap(box.Y)
	box.W, box.H = right-box.X, bottom-box.Y
	upper, lower := radii[0], radii[2]
	if m.OutlinePx > 0 {
		// Keep subpixel selection strokes on the first physical pixel.
		paintCard(p, box, upper, lower, fill.Mix(m.Outline, min(1, m.OutlinePx)))
		inset := max(1, m.OutlinePx) / scale
		box.X, box.Y = box.X+inset, box.Y+inset
		box.W, box.H = box.W-2*inset, box.H-2*inset
		upper, lower = max(0, upper-inset), max(0, lower-inset)
	}
	paintCard(p, box, upper, lower, fill)
}

// One mask per corner and pixel size, shared by all cards and colors. A
// full-card path would occupy most of the glyph atlas on high-DPI screens.
// Two mirrored cubics meet on the diagonal, extending 1.5 radii per side.
var corners = func() (out [4]*ui.SVG) {
	for i := range out {
		out[i] = ui.MustParseSVG([]byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 15 15"><path transform="rotate(%d 7.5 7.5)" d="M0 15 C0 10 0 6 3 3 C6 0 10 0 15 0 L15 15 Z"/></svg>`, i*90)))
	}
	return out
}()

func paintCard(p *ui.Painter, box ui.Rect, upper, lower float32, fill s.Color) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	upper, lower = min(1.5*upper, box.W/2), min(1.5*lower, box.W/2)
	if span := upper + lower; span > box.H {
		upper, lower = upper*box.H/span, lower*box.H/span
	}
	// The mask must be square in physical pixels too. Rounding each side
	// of a 76.5 px corner independently can produce a 76×77 px mask.
	scale := p.Scale()
	side := func(v float32) float32 {
		return min(float32(math.Round(float64(v*scale))), float32(math.Floor(float64(box.W*scale)/2+.001))) / scale
	}
	upper = side(upper)
	lower = min(side(lower), box.H-upper)
	band := func(y, side float32, left, right *ui.SVG) {
		if side <= 0 {
			return
		}
		p.Icon(left, ui.Rect{X: box.X, Y: y, W: side, H: side}, fill)
		p.Icon(right, ui.Rect{X: box.X + box.W - side, Y: y, W: side, H: side}, fill)
		if box.W > 2*side {
			p.Fill(ui.Rect{X: box.X + side, Y: y, W: box.W - 2*side, H: side}, fill, 0)
		}
	}
	band(box.Y, upper, corners[0], corners[1])
	band(box.Y+box.H-lower, lower, corners[3], corners[2])
	if box.H > upper+lower {
		p.Fill(ui.Rect{X: box.X, Y: box.Y + upper, W: box.W, H: box.H - upper - lower}, fill, 0)
	}
}

func StyleNode(pal *Palette, card, chip ui.Element, data ui.Reader[*proxy.Snapshot], group, node string) {
	surface := Surface{Fill: pal.Node}
	if strings.EqualFold(data.Peek().Proxies[group].Type, "Selector") {
		surface.Hover, surface.Pressed = pal.NodeHover, pal.NodePressed
	}
	// MyGo also hovers the button's ancestors. Only the chip should react here.
	overChip := ui.NewSignal(false)
	chip.OnHover(overChip.Set)
	card.MaterialFunc(func() ui.Material {
		if snap := data.Get(); snap != nil && snap.Proxies[group].Now == node {
			return Surface{Fill: pal.Node, Outline: pal.Text, OutlinePx: .75}
		}
		if overChip.Get() {
			return Surface{Fill: pal.Node}
		}
		return surface
	})
}
