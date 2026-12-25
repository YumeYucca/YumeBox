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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	pageTabGap        = 6
	pageStripMinWidth = float32(len(mainPages) * (toolbarH + pageTabGap))
)

func (a *workspace) pageMenu(pal *palette, layout ui.Reader[dashboardLayout], open *ui.Signal[bool], reveal *ui.Animated) {
	// Keep the opening page's width through dismissal, even after selection changes.
	expandedWidth := ui.NewSignal(float32(0))
	triggerWidth := func() float32 {
		fixed := layout.Get().tab
		return fixed + (min(fixed, expandedWidth.Get())-fixed)*reveal.Get()
	}
	trigger := headerPill(layout).Key("page-menu").Expanded(open).
		Label(func() string { return a.tr(a.page.Get()) }).Tooltip(func() string { return a.pageHint(a.page.Get()) }).
		Style(s.Width(triggerWidth), s.Gap(tabIconGap), s.Justify(s.Center), s.NoShrink(true),
			pal.toolButton(), s.TextColor(pal.text), s.When(open, s.Background(pal.rowSelected))).
		OnClick(func() {
			if !open.Peek() {
				expandedWidth.Set(layout.Get().pageWidths[mainPageIndex(a.page.Peek())])
			}
			open.Set(!open.Peek())
		})
	trigger.Children(func() {
		ui.DynamicOn(a.page.Get, func(page string) {
			symbol(mainPages[mainPageIndex(page)].icon, 16)
		})
		ui.Text(func() string { return a.tr(a.page.Get()) }).ContentTransition(ui.ContentTransition{Animation: navMotion}).
			Style(pageTabFont(), s.MinWidth(0), s.Ellipsis("…"))
	})

	// Keep the outgoing strip intact until it has slid back behind the trigger.
	ui.Show(func() bool { return open.Get() || reveal.Get() > 0 }, func() {
		current := a.page.Peek()
		var items [len(mainPages)]navigationItem
		var widths [len(items)]float32
		pageWidths := ui.Untrack(func() *[len(mainPages)]float32 { return layout.Get().pageWidths })
		n := 0
		for i, item := range mainPages {
			if item.title != current {
				items[n] = item
				widths[n] = pageWidths[i]
				n++
			}
		}
		items[n] = navigationItem{"设置", "settings"}
		// Decide which labels fit at rest, never from the animated width.
		type stripLayout struct {
			width  float32
			labels int
		}
		strip := ui.NewMemo(func() stripLayout {
			d := stripLayout{width: pageStripMinWidth}
			bar := layout.Get()
			room := bar.tools + dragGap + max(0, bar.tab-expandedWidth.Get())
			for _, width := range widths[:n] {
				if d.width+width-toolbarH > room {
					break
				}
				d.width += width - toolbarH
				d.labels++
			}
			return d
		})
		ui.Row().Style(
			s.Width(func() float32 { return strip.Get().width * reveal.Get() }), s.Height(toolbarH),
			s.NoShrink(true), s.MinWidth(0), s.Overflow(s.Clip), s.Align(s.Center),
		).Children(func() {
			ui.Row().Style(
				s.Width(func() float32 { return strip.Get().width }), s.NoShrink(true),
				s.X(func() float32 { return strip.Get().width * (reveal.Get() - 1) }),
				s.PaddingLeft(pageTabGap), s.Gap(pageTabGap), s.Align(s.Center),
			).Children(func() {
				for i, item := range items {
					label := a.tr(item.title)
					showLabel := func() bool { return i < strip.Get().labels }
					pill := ui.ButtonBase().Key("nav-"+item.title).Label(label).Style(
						s.Width(toolbarH), s.When(showLabel, s.Width(widths[i])), s.NoShrink(true),
						s.Height(toolbarH), s.Radius(toolbarH/2), s.Gap(tabIconGap), s.Align(s.Center), s.Justify(s.Center),
						pal.toolButton(), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
					).OnClick(func() {
						open.Set(false)
						trigger.Focus()
						a.navigate(item.title)
					})
					if i == n {
						pill.KeyShortcuts(ui.Cmd, ui.KeyComma).Tooltip(label + " · " + ui.ShortcutText(ui.Cmd, ui.KeyComma))
					} else {
						pill.Tooltip(func() string { return a.pageHint(item.title) })
					}
					pill.Children(func() {
						symbol(item.icon, 16)
						ui.Show(showLabel, func() { ui.Text(label).Style(pageTabFont()) })
					})
				}
			})
			headerFade(pal, s.Left(0), 90, func() float32 {
				return strip.Get().width * (1 - reveal.Get())
			})
		})
	})
}
