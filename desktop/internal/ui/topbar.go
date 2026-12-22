// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mainPages = [...]navigationItem{
	{"首页", "house"}, {"代理", "rocket"}, {"配置", "scroll-text"},
	{"外部资源", "database"}, {"规则", "list"}, {"连接", "link"}, {"运行日志", "clipboard-clock"},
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
)

type dashboardLayout struct {
	left, right, tab, tools float32
}

func pageTabFont() s.Attr {
	return s.Of(s.FontSize(fontPx(13)), s.FontWeight(550), s.SingleLine(true))
}

func headerPill(pal *palette, layout ui.Reader[dashboardLayout]) ui.Element {
	return ui.ButtonBase().Style(
		s.Width(func() float32 { return layout.Get().tab }), s.Height(toolbarH), s.Radius(toolbarH/2),
		s.Gap(5), s.Padding(0, 8), s.Background(pal.chip), s.TextColor(pal.text),
		s.Hover(s.Background(pal.rowSelected)), s.Pressed(s.Background(pal.text.Alpha(.14))),
		ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
	)
}

func headerAction(pal *palette, layout ui.Reader[dashboardLayout], key, icon, title string) ui.Element {
	return headerPill(pal, layout).Key(key).Label(title).Tooltip(title).Children(func() {
		symbol(icon, 16)
		ui.Text(title).Style(pageTabFont(), s.MinWidth(0), s.Ellipsis("…"))
	})
}

// Keep both arrows under the pointer when stepping through different page names.
func (a *workspace) dashboardLayout() ui.Reader[dashboardLayout] {
	const arrows = 2 * (pageArrowW + pageGap)
	const tabChrome = 2*8 + 16 + 13 + 2*5 // padding, icon, chevron and gaps
	var widest float32
	font := pageTabFont()
	for _, item := range mainPages {
		widest = max(widest, ui.Current().ShapeText(a.tr(item.title), font, 0).Width)
	}
	tabWidth := tabChrome + float32(math.Ceil(float64(widest))) + 2
	// The page and power buttons share the room left by the compact controls.
	minControls := miniTabsWidth(len(routingModes)) + compactNetworkWidth + 2*toolbarGap
	return ui.NewMemo(func() dashboardLayout {
		pane := ui.Current().Size().Get().Width - 2*paneInset
		inset := headerRight + max(0, (pane-pageMaxWidth)/2)
		left := max(inset, ui.Current().TitleBar().Get().Left+8-paneInset)
		right := max(inset, headerRight+controlsRoom())
		room := pane - left - right - dragGap
		tab := min(tabWidth, (room-arrows-minControls)/2)
		nav := arrows + tab
		return dashboardLayout{left: left, right: right, tab: tab, tools: room - nav}
	})
}

func (a *workspace) mainHeader(pal *palette, layout ui.Reader[dashboardLayout]) {
	ui.Row().Key("main-header").Style(
		s.Height(headerH), s.NoShrink(true), s.Align(s.Center), s.ZIndex(1),
		s.Padding(func() s.Edges { d := layout.Get(); return s.Pad(0, d.right, 0, d.left) }),
	).DragWindow().Children(func() {
		a.pageSwitcher(pal, layout)
		ui.DynamicOn(a.page.Get, func(page string) {
			ui.Row().Style(
				s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center),
				s.Enter(s.Opacity(.32)), ui.Animate(&ui.Transition{Opacity: true, Animation: navMotion}),
			).Children(func() {
				a.monitorToolbar(pal, page, layout)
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
	case "运行日志":
		return label + " · " + strconv.Itoa(len(a.coreLogs.Get())+len(a.events.Get()))
	}
	return label
}

func adjacentPage(page string, step int) string {
	return mainPages[(mainPageIndex(page)+step+len(mainPages))%len(mainPages)].title
}

func (a *workspace) pageSwitcher(pal *palette, layout ui.Reader[dashboardLayout]) {
	move := func(step int) { a.navigate(adjacentPage(a.page.Peek(), step)) }
	arrow := func(key string, icon *ui.SVG, step int) {
		target := func() string { return adjacentPage(a.page.Get(), step) }
		ui.ButtonBase().Key(key).Label(func() string { return a.tr(target()) }).
			Tooltip(func() string { return a.pageHint(target()) }).Style(
			s.Width(pageArrowW), s.Height(pageArrowW), s.Radius(pageArrowW/2), s.NoShrink(true),
			s.TextColor(pal.textMuted), s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
			s.Pressed(s.Background(pal.rowSelected)), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(17), s.Height(17))
		}).OnClick(func() { move(step) })
	}
	ui.Row().Key("page-switcher").Style(
		s.NoShrink(true), s.MarginRight(dragGap),
		s.Gap(pageGap), s.Align(s.Center),
	).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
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
		a.pageMenu(pal, layout)
		arrow("next-page", symbols["right"], 1)
	})
}

func (a *workspace) pageMenu(pal *palette, layout ui.Reader[dashboardLayout]) {
	trigger := headerPill(pal, layout).Key("page-menu").Label(func() string { return a.tr(a.page.Get()) }).
		Tooltip(func() string { return a.pageHint(a.page.Get()) })
	trigger.Children(func() {
		ui.DynamicOn(a.page.Get, func(page string) {
			symbol(mainPages[mainPageIndex(page)].icon, 16)
		})
		ui.Text(func() string { return a.tr(a.page.Get()) }).ContentTransition(ui.ContentTransition{Animation: navMotion}).
			Style(pageTabFont(), s.MinWidth(0), s.Ellipsis("…"))
		ui.Icon(chevronDownIcon).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(pal.textMuted))
	})
	actionMenu(trigger, pal, s.Start, max(220, fontPx(188)), func(m *ui.MenuParts) {
		add := func(item navigationItem, shortcut string) {
			label := a.tr(item.title)
			row := m.Item().Key("nav-"+item.title).Label(label).Style(navRow(pal), s.Focused(s.Background(pal.rowHover)))
			row.Children(func() {
				symbol(item.icon, 16)
				ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(13)), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				if shortcut != "" {
					ui.Text(shortcut).Style(s.NoShrink(true), s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
				} else if a.page.Peek() == item.title {
					symbol("check", 15)
				}
			})
			row.OnClick(func() {
				if a.page.Peek() != item.title {
					a.navigate(item.title)
				}
			})
		}
		for _, item := range mainPages {
			add(item, "")
		}
		workspaceRule(pal).Style(s.Margin(3, 8))
		add(navigationItem{"设置", "settings"}, ui.ShortcutText(ui.Cmd, ui.KeyComma))
	})
}
