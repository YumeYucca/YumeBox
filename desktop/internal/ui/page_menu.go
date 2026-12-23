// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	pageTabGap        = 6
	pageStripMinWidth = float32(len(mainPages) * (toolbarH + pageTabGap))
)

func (a *workspace) pageMenu(pal *palette, layout ui.Reader[dashboardLayout], open *ui.Signal[bool], reveal *ui.Animated) {
	trigger := headerPill(pal, layout).Key("page-menu").Expanded(open).
		Label(func() string { return a.tr(a.page.Get()) }).Tooltip(func() string { return a.pageHint(a.page.Get()) }).
		Style(s.NoShrink(true), s.When(open, s.Background(pal.rowSelected))).
		OnClick(func() { open.Set(!open.Peek()) })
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
		n := 0
		for _, item := range mainPages {
			if item.title != current {
				items[n] = item
				n++
			}
		}
		items[n] = navigationItem{"设置", "settings"}
		// Decide which labels fit at rest, never from the animated width.
		var widths [len(items)]float32
		for i, item := range items[:n] {
			text := ui.Current().ShapeText(a.tr(item.title), pageTabFont(), 0)
			widths[i] = tabChrome + float32(math.Ceil(float64(text.Width))) + 2
		}
		type stripLayout struct {
			width  float32
			labels int
		}
		strip := ui.NewMemo(func() stripLayout {
			d := stripLayout{width: pageStripMinWidth}
			room := layout.Get().tools + dragGap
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
						s.Height(toolbarH), s.Radius(toolbarH/2), s.Gap(5), s.Align(s.Center), s.Justify(s.Center),
						s.Background(pal.chip), s.TextColor(pal.text), s.Hover(s.Background(pal.rowSelected)),
						s.Pressed(s.Background(pal.text.Alpha(.14))), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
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
