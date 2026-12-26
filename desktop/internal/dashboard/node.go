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
	showGauge := func() float32 {
		if running() {
			return 1
		}
		return 0
	}
	fade := ui.Animate(&ui.Transition{Opacity: true, Animation: navMotion})
	idle.Style(s.Opacity(func() float32 { return 1 - showGauge() }), fade)
	ui.Box().PassThrough(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Align(s.Center), s.Justify(s.Center), s.Opacity(showGauge), fade,
	).Children(func() { LatencyGauge(running, size) })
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
	left, top := box.X, box.Y
	right, bottom := left+box.W, top+box.H
	// Adjacent virtual rows share an edge, including at fractional DPI.
	scale := p.Scale()
	snap := func(v float32) float32 { return float32(math.Round(float64(v*scale)+1e-3)) / scale }
	top, bottom = snap(top), snap(bottom)
	upper, lower := min(radii[0], (right-left)/3), min(radii[2], (right-left)/3)
	if upper == 0 && lower == 0 && m.OutlinePx == 0 {
		p.Fill(ui.Rect{X: left, Y: top, W: box.W, H: bottom - top}, fill, 0)
		return
	}
	// Each corner extends 1.5 radii along each adjoining edge.
	if span := 1.5 * (upper + lower); span > bottom-top {
		ratio := (bottom - top) / span
		upper, lower = upper*ratio, lower*ratio
	}
	// Center each hairline on the first pixel, even for subpixel widths.
	if m.OutlinePx > 0 {
		inset := float32(.5) / scale
		left, top = snap(left)+inset, top+inset
		right, bottom = snap(right)-inset, bottom-inset
		upper, lower = max(0, upper-inset), max(0, lower-inset)
	}
	var path ui.Path
	// Two mirrored cubics meet on the diagonal. Both controls on each
	// straight edge give the curve zero curvature where it meets that edge.
	corner := func(x, y, dx, dy float32) {
		path.LineTo(x+1.5*dx, y+1.5*dy)
		if dx == 0 && dy == 0 {
			return
		}
		path.CubeTo(x+dx, y+dy, x+.6*dx, y+.6*dy, x+.3*(dx+dy), y+.3*(dy-dx))
		path.CubeTo(x+.6*dy, y-.6*dx, x+dy, y-dx, x+1.5*dy, y-1.5*dx)
	}
	path.MoveTo(left+1.5*upper, top)
	corner(right, top, -upper, 0)
	corner(right, bottom, 0, -lower)
	corner(left, bottom, lower, 0)
	corner(left, top, 0, upper)
	path.Close()
	p.FillPath(&path, fill)
	if m.OutlinePx > 0 {
		p.StrokePath(&path, m.OutlinePx/scale, m.Outline)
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
