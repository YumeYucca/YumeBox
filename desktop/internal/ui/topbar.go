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
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

const (
	pageArrowW = 30
	pageGap    = 4
	dragGap    = 24
	tabInset   = 11
	tabIconGap = 6
)

type dashboardLayout struct {
	left, right, tab, tools float32
	pageWidths              *[len(mainPages)]float32
}

func pageTabFont() s.Attr {
	return s.Of(s.FontSize(fontPx(13)), s.FontWeight(550), s.SingleLine(true))
}

func pageTabWidth(label string) float32 {
	text := ui.Current().ShapeText(label, pageTabFont(), 0)
	return 2*tabInset + 16 + tabIconGap + float32(math.Ceil(float64(text.Width)))
}

func headerPill(layout ui.Reader[dashboardLayout]) ui.Element {
	return ui.ButtonBase().Style(
		s.Width(func() float32 { return layout.Get().tab }), s.Height(toolbarH), s.Radius(toolbarH/2),
		s.Gap(5), s.Padding(0, 8),
	)
}

func headerAction(pal *palette, layout ui.Reader[dashboardLayout], key, icon, title string) ui.Element {
	return headerPill(layout).Key(key).Label(title).Tooltip(title).Style(pal.toolButton()).Children(func() {
		symbol(icon, 16)
		ui.Text(title).Style(pageTabFont(), s.MinWidth(0), s.Ellipsis("…"))
	})
}

// Keep both arrows under the pointer when stepping through different page names.
func (a *workspace) dashboardLayout() ui.Reader[dashboardLayout] {
	const arrows = 2 * (pageArrowW + pageGap)
	// Keep the collapsed pill wide even when every page has a short name.
	tabWidth := float32(96)
	var widths [len(mainPages)]float32
	for i, item := range mainPages {
		widths[i] = pageTabWidth(a.tr(item.title))
		tabWidth = max(tabWidth, widths[i])
	}
	// The page and power buttons share the room left by the compact controls.
	minControls := miniTabsWidth(len(routingModes)) + compactNetworkWidth + 2*toolbarGap
	return ui.NewMemo(func() dashboardLayout {
		pane := ui.Current().Size().Get().Width - 2*paneInset
		inset := headerRight + max(0, (pane-pageMaxWidth)/2)
		left := max(inset, ui.Current().TitleBar().Get().Left+8-paneInset)
		right := max(inset, headerRight+controlsRoom())
		room := max(0, pane-left-right-dragGap)
		tab := max(48, min(tabWidth, (room-arrows-minControls)/2))
		nav := arrows + tab
		return dashboardLayout{left: left, right: right, tab: tab, tools: max(0, room-nav), pageWidths: &widths}
	})
}

const headerFadeWidth = 24

// Keep the clip edge opaque, narrowing the fade to zero as the last button settles.
func headerFade(pal *palette, edge s.Attr, angle float32, travel func() float32) {
	ui.Box().PassThrough(true).Style(
		s.Position(s.Absolute), edge, s.Top(0), s.Bottom(0), s.ZIndex(1),
		s.Width(func() float32 { return min(headerFadeWidth, travel()) }),
		ui.GradientFill(ui.LinearGradient{Angle: angle, From: pal.card, To: pal.card.Alpha(0)}),
	)
}

func (a *workspace) mainHeader(pal *palette, layout ui.Reader[dashboardLayout]) {
	open := ui.NewSignal(false)
	reveal := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(.3, 0, .15, 1)})
	ui.Row().Key("main-header").Style(
		s.Height(headerH), s.NoShrink(true), s.Align(s.Center), s.ZIndex(1),
		s.Padding(func() s.Edges { d := layout.Get(); return s.Pad(0, d.right, 0, d.left) }),
	).DragWindow().Children(func() {
		// Clip at the window controls, not at the moving edge of the navigation.
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(headerH), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
			a.pageSwitcher(pal, layout, open, reveal)
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(headerH), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
				ui.Row().Style(s.Width(func() float32 { return layout.Get().tools }), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					ui.DynamicOn(a.page.Get, func(page string) { a.monitorToolbar(pal, page, layout) })
				})
				headerFade(pal, s.Right(0), 270, func() float32 {
					return pageStripMinWidth * reveal.Get()
				})
			})
		})
	})
}

func (a *workspace) pageHint(page string) string {
	label := a.tr(page)
	switch page {
	case "配置":
		return label + " · " + strconv.Itoa(len(a.library.Get().Profiles))
	case "连接":
		return label + " · " + strconv.Itoa(len(a.metrics.Get().Connections))
	case "日志":
		return label + " · " + strconv.Itoa(len(a.coreLogs.Get())+len(a.events.Get()))
	}
	return label
}

func adjacentPage(page string, step int) string {
	return mainPages[(mainPageIndex(page)+step+len(mainPages))%len(mainPages)].title
}

func (a *workspace) pageSwitcher(pal *palette, layout ui.Reader[dashboardLayout], open *ui.Signal[bool], reveal *ui.Animated) {
	closeTabs := func() { open.Set(false) }
	move := func(step int) {
		closeTabs()
		a.navigate(adjacentPage(a.page.Peek(), step))
	}
	arrow := func(key string, icon *ui.SVG, step int) {
		target := func() string { return adjacentPage(a.page.Get(), step) }
		ui.ButtonBase().Key(key).Label(func() string { return a.tr(target()) }).
			Tooltip(func() string { return a.pageHint(target()) }).Style(
			s.Width(pageArrowW), s.Height(pageArrowW), s.Radius(pageArrowW/2), s.NoShrink(true),
			s.TextColor(pal.textMuted), s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
			s.Pressed(s.Background(pal.rowPressed)), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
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
		arrow("previous-page", chevronLeftIcon, -1)
		ui.Row().FocusGroup(ui.Horizontal).Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
			a.pageMenu(pal, layout, open, reveal)
		})
		arrow("next-page", symbols["right"], 1)
	})
}
