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
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	workspaceCardRadius = 24
	listCardRadius      = 16
	compactCardRadius   = 12
	workspaceCardGap    = 12
	paneGap             = 8
	paneBorder          = 1
	paneInset           = paneGap + paneBorder
)

// Use the same continuous corners on every platform. Virtualized groups
// can round just the top or bottom edge of a row.
type cardSurface struct {
	fill, hover, pressed, outline s.Color
	outlinePx                     float32
}

func (pal *palette) contentCard() cardSurface {
	return cardSurface{fill: pal.panel}
}

func (pal *palette) interactiveCard() cardSurface {
	return cardSurface{fill: pal.panel, hover: pal.panel.Mix(pal.text, .04), pressed: pal.rowSelected}
}

func (m cardSurface) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	fill := m.fill
	if m.hover.IsSet() && !p.Disabled() {
		switch {
		case m.pressed.IsSet() && p.Pressed():
			fill = m.pressed
		case p.Hovered():
			fill = m.hover
		}
	}
	left, top := box.X, box.Y
	right, bottom := left+box.W, top+box.H
	// Adjacent virtual rows share an edge, including at fractional DPI.
	scale := p.Scale()
	snap := func(v float32) float32 { return float32(math.Round(float64(v*scale)+1e-3)) / scale }
	top, bottom = snap(top), snap(bottom)
	upper, lower := min(radii[0], (right-left)/3), min(radii[2], (right-left)/3)
	if upper == 0 && lower == 0 && m.outlinePx == 0 {
		p.Fill(ui.Rect{X: left, Y: top, W: box.W, H: bottom - top}, fill, 0)
		return
	}
	// Each corner extends 1.5 radii along each adjoining edge.
	if span := 1.5 * (upper + lower); span > bottom-top {
		ratio := (bottom - top) / span
		upper, lower = upper*ratio, lower*ratio
	}
	// Center each hairline on the first pixel, even for subpixel widths.
	if m.outlinePx > 0 {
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
	if m.outlinePx > 0 {
		p.StrokePath(&path, m.outlinePx/scale, m.outline)
	}
}

func workspaceCard(pal *palette) ui.Element {
	return ui.Column().Style(
		s.Radius(workspaceCardRadius), s.MinWidth(0),
		s.Padding(16), s.Gap(workspaceCardGap),
	).Material(pal.contentCard())
}

// Reopening a page keeps its offset. Only a new search starts at the first match.
func cardSearch(input *Signal[string], scroll *ui.ScrollState) ui.Reader[string] {
	query := ui.NewMemo(func() string { return strings.TrimSpace(input.Get()) })
	initial := true
	ui.Watch(query.Get, func(_, _ string) {
		if !initial {
			scroll.ScrollTo(0, 0)
		}
		initial = false
	})
	return query
}

func (a *workspace) noCardMatches(pal *palette, key string, query *Signal[string]) {
	a.emptyStateFill(pal, pal.card, key+"-empty", emptySceneSearch, a.tr("无结果"), "", func() ui.Element {
		return actionBtn("clear-"+key+"-search", a.tr("清空搜索"), pal).OnClick(func() { query.Set("") })
	})
}

func (a *workspace) cardGrid(count int, minWidth float32, render func(int)) {
	ui.DynamicOn(func() bool {
		return a.paneWidth()-2*pageInset >= 2*minWidth+workspaceCardGap
	}, func(wide bool) {
		cols := 1
		if wide {
			cols = 2
		}
		for start := 0; start < count; start += cols {
			ui.Row().Style(s.Gap(workspaceCardGap), s.Align(s.Stretch)).Children(func() {
				for col := range cols {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
						if i := start + col; i < count {
							render(i)
						}
					})
				}
			})
		}
	})
}

func workspaceTitle(pal *palette, title string) ui.Element {
	return ui.Text(title).Style(s.FontSize(fontPx(19)), s.FontWeight(650), s.TextColor(pal.text), s.MinWidth(0))
}

func workspaceRows(pal *palette, title string, rows func()) {
	card := func() {
		ui.Column().Style(
			s.Radius(workspaceCardRadius), s.Padding(4, 16),
		).Material(pal.contentCard()).Children(func() { withGroupRows(rows) })
	}
	if title == "" {
		card()
		return
	}
	ui.Column().Style(s.Gap(8)).Children(func() {
		workspaceTitle(pal, title).Style(s.Padding(0, 4))
		card()
	})
}

func workspaceRule(pal *palette) ui.Element {
	return ui.Divider().Style(s.Background(pal.divider))
}

func groupedRow(pal *palette, key string, text, control func()) {
	groupRows++
	if groupRows > 1 {
		ui.Divider().Style(s.Background(pal.divider))
	}
	ui.Row().Key(key).Style(s.Padding(12, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(text)
		if control != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(control)
		}
	})
}

func scrollArea(key string, scroll *ui.ScrollState, content func()) {
	pageScrollView(key, scroll, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, pageInset, pageInset, pageInset)).Children(content)
	})
}

// Both windows keep one continuous outline around the title bar and body.
// Clip scrolling content and inspectors inside it, never over the border.
func windowPane(pal *palette) ui.Element {
	return ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Margin(paneGap, paneGap, paneGap, 0),
		s.Background(pal.card), s.BorderWidth(paneBorder), s.BorderColor(pal.cardBorder),
		s.Radius(workspaceCardRadius), s.Overflow(s.Clip),
	)
}
