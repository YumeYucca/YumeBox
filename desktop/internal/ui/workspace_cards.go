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
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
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
	dashboard.Surface{Fill: m.fill, Hover: m.hover, Pressed: m.pressed, Outline: m.outline, OutlinePx: m.outlinePx}.PaintMaterial(p, box, radii)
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
	return dashboard.WindowPane(dashboard.Colors(pal.dark)).Style(s.Margin(paneGap, paneGap, paneGap, 0))
}
