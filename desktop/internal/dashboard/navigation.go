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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"math"
	"time"
)

type navigationItem struct{ title, icon string }
type Navigator struct {
	Page     *ui.Signal[string]
	Tr       func(string) string
	Navigate func(string)
	Hint     func(string) string
	Toolbar  func()
}

const (
	toolbarH = 32
	headerH  = 42
)

var backIcon = glyph("lucide-chevron-left")
var mainPages = [...]navigationItem{
	{"首页", "house"}, {"代理", "rocket"}, {"配置", "package-check"},
	{"资源", "database"}, {"规则", "pencil-ruler"}, {"连接", "link-horizontal"}, {"日志", "clipboard-clock"},
}

func mainPageIndex(page string) int {
	for i, item := range mainPages {
		if item.title == page {
			return i
		}
	}
	return 0
}

func PageTitles() [len(mainPages)]string {
	var titles [len(mainPages)]string
	for i, item := range mainPages {
		titles[i] = item.title
	}
	return titles
}
func PageIndex(page string) int { return mainPageIndex(page) }

const (
	pageArrowW = 30
	pageGap    = 4
	dragGap    = 24
	tabInset   = 11
	tabIconGap = 6
)

type Layout struct {
	Left, Right, Tab, Tools float32
	PageWidths              *[len(mainPages)]float32
}

func pageTabFont() s.Attr {
	return s.Of(s.FontSize(fontPx(13)), s.FontWeight(550), s.SingleLine(true))
}

func PageTabWidth(label string) float32 {
	text := ui.Current().ShapeText(label, pageTabFont(), 0)
	return 2*tabInset + 16 + tabIconGap + float32(math.Ceil(float64(text.Width)))
}

func headerPill(layout ui.Reader[Layout]) ui.Element {
	return ui.ButtonBase().Style(
		s.Width(func() float32 { return layout.Get().Tab }), s.Height(toolbarH), s.Radius(toolbarH/2),
		s.Gap(5), s.Padding(0, 8),
	)
}

const headerFadeWidth = 24

// Keep the clip edge opaque, narrowing the fade to zero as the last button settles.
func headerFade(pal *Palette, edge s.Attr, angle float32, travel func() float32) {
	ui.Box().PassThrough(true).Style(
		s.Position(s.Absolute), edge, s.Top(0), s.Bottom(0), s.ZIndex(1),
		s.Width(func() float32 { return min(headerFadeWidth, travel()) }),
		ui.GradientFill(ui.LinearGradient{Angle: angle, From: pal.Card, To: pal.Card.Alpha(0)}),
	)
}

func (a *Navigator) Header(pal *Palette, layout ui.Reader[Layout], draggable bool) {
	open := ui.NewSignal(false)
	reveal := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(.3, 0, .15, 1)})
	row := ui.Row().Key("main-header").Style(
		s.Height(headerH), s.NoShrink(true), s.Align(s.Center), s.ZIndex(1),
		s.Padding(func() s.Edges { d := layout.Get(); return s.Pad(0, d.Right, 0, d.Left) }),
	)
	if draggable {
		row.DragWindow()
	}
	row.Children(func() {
		// Clip at the window controls, not at the moving edge of the navigation.
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(headerH), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
			a.pageSwitcher(pal, layout, open, reveal)
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(headerH), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
				ui.Row().Style(s.Width(func() float32 { return layout.Get().Tools }), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					a.Toolbar()
				})
				headerFade(pal, s.Right(0), 270, func() float32 {
					return pageStripMinWidth * reveal.Get()
				})
			})
		})
	})
}

func Action(pal *Palette, key, icon, label string, tone s.Color, compact func() bool, click func()) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		pal.toolButton(), s.Height(toolbarH), s.Radius(toolbarH/2), s.Gap(5), s.NoShrink(true), s.Padding(0, 10), s.TextColor(pal.Text),
		ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
	).OnClick(click).Children(func() {
		Symbol(icon, 16).Style(s.TextColor(tone))
		ui.Show(func() bool { return !compact() }, func() { ui.Text(label).Style(pageTabFont()) })
	})
}

func adjacentPage(page string, step int) string {
	if page == "设置" && step > 0 {
		return mainPages[0].title
	}
	return mainPages[(mainPageIndex(page)+step+len(mainPages))%len(mainPages)].title
}

func (a *Navigator) pageSwitcher(pal *Palette, layout ui.Reader[Layout], open *ui.Signal[bool], reveal *ui.Animated) {
	closeTabs := func() { open.Set(false) }
	move := func(step int) {
		closeTabs()
		a.Navigate(adjacentPage(a.Page.Peek(), step))
	}
	arrow := func(key string, icon *ui.SVG, step int) {
		target := func() string { return adjacentPage(a.Page.Get(), step) }
		ui.ButtonBase().Key(key).Label(func() string { return a.Tr(target()) }).
			Tooltip(func() string { return a.Hint(target()) }).Style(
			s.Width(pageArrowW), s.Height(pageArrowW), s.Radius(pageArrowW/2), s.NoShrink(true),
			s.TextColor(pal.TextMuted), s.Hover(s.Background(pal.RowHover), s.TextColor(pal.Text)),
			s.Pressed(s.Background(pal.RowPressed)), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(17), s.Height(17))
		}).OnClick(func() { move(step) })
	}
	ui.Row().Key("page-switcher").Style(
		s.NoShrink(true), s.MarginRight(dragGap),
		s.Gap(pageGap), s.Align(s.Center),
	).OnPressOutside(closeTabs).OnFocusLeave(closeTabs).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		if open.Peek() {
			if k.Key == ui.KeyEscape {
				closeTabs()
				return true
			}
			return false
		}
		switch k.Key {
		case ui.KeyLeft:
			move(-1)
		case ui.KeyRight:
			move(1)
		default:
			return false
		}
		return true
	}).Children(func() {
		arrow("previous-page", backIcon, -1)
		ui.Row().FocusGroup(ui.Horizontal).Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
			a.pageMenu(pal, layout, open, reveal)
		})
		arrow("next-page", Symbols["right"], 1)
	})
}

const (
	pageTabGap        = 6
	pageStripMinWidth = float32(len(mainPages) * (toolbarH + pageTabGap))
)

func (a *Navigator) pageMenu(pal *Palette, layout ui.Reader[Layout], open *ui.Signal[bool], reveal *ui.Animated) {
	// Keep the opening page's width through dismissal, even after selection changes.
	expandedWidth := ui.NewSignal(float32(0))
	triggerWidth := func() float32 {
		fixed := layout.Get().Tab
		return fixed + (min(fixed, expandedWidth.Get())-fixed)*reveal.Get()
	}
	trigger := headerPill(layout).Key("page-menu").Expanded(open).
		Label(func() string { return a.Tr(a.Page.Get()) }).Tooltip(func() string { return a.Hint(a.Page.Get()) }).
		Style(s.Width(triggerWidth), s.Gap(tabIconGap), s.Justify(s.Center), s.NoShrink(true),
			pal.toolButton(), s.TextColor(pal.Text), s.When(open, s.Background(pal.RowSelected))).
		OnClick(func() {
			if !open.Peek() {
				expandedWidth.Set(layout.Get().PageWidths[mainPageIndex(a.Page.Peek())])
			}
			open.Set(!open.Peek())
		})
	trigger.Children(func() {
		ui.DynamicOn(a.Page.Get, func(page string) {
			if page == "设置" {
				Symbol("settings", 16)
				return
			}
			Symbol(mainPages[mainPageIndex(page)].icon, 16)
		})
		ui.Text(func() string { return a.Tr(a.Page.Get()) }).ContentTransition(ui.ContentTransition{Animation: navMotion}).
			Style(pageTabFont(), s.MinWidth(0), s.Ellipsis("…"))
	})

	// Keep the outgoing strip intact until it has slid back behind the trigger.
	ui.Show(func() bool { return open.Get() || reveal.Get() > 0 }, func() {
		current := a.Page.Peek()
		var items [len(mainPages)]navigationItem
		var widths [len(items)]float32
		pageWidths := ui.Untrack(func() *[len(mainPages)]float32 { return layout.Get().PageWidths })
		n := 0
		for i, item := range mainPages {
			if item.title != current {
				items[n] = item
				widths[n] = pageWidths[i]
				n++
			}
		}
		if n < len(items) {
			items[n] = navigationItem{"设置", "settings"}
		}
		// Decide which labels fit at rest, never from the animated width.
		type stripLayout struct {
			width  float32
			labels int
		}
		strip := ui.NewMemo(func() stripLayout {
			d := stripLayout{width: pageStripMinWidth}
			bar := layout.Get()
			room := bar.Tools + dragGap + max(0, bar.Tab-expandedWidth.Get())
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
					label := a.Tr(item.title)
					showLabel := func() bool { return i < strip.Get().labels }
					pill := ui.ButtonBase().Key("nav-"+item.title).Label(label).Style(
						s.Width(toolbarH), s.When(showLabel, s.Width(widths[i])), s.NoShrink(true),
						s.Height(toolbarH), s.Radius(toolbarH/2), s.Gap(tabIconGap), s.Align(s.Center), s.Justify(s.Center),
						pal.toolButton(), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
					).OnClick(func() {
						open.Set(false)
						trigger.Focus()
						a.Navigate(item.title)
					})
					if item.title == "设置" {
						pill.KeyShortcuts(ui.Cmd, ui.KeyComma).Tooltip(label + " · " + ui.ShortcutText(ui.Cmd, ui.KeyComma))
					} else {
						pill.Tooltip(func() string { return a.Hint(item.title) })
					}
					pill.Children(func() {
						Symbol(item.icon, 16)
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
