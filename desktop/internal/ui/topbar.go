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
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mainPages = dashboard.PageTitles()

func mainPageIndex(page string) int { return dashboard.PageIndex(page) }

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
	for i, title := range mainPages {
		widths[i] = dashboard.PageTabWidth(a.tr(title))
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

func (a *workspace) mainHeader(pal *palette, layout ui.Reader[dashboardLayout]) {
	nav := dashboard.Navigator{Page: a.page, Tr: a.tr, Hint: a.pageHint, Navigate: a.navigate, Toolbar: func() {
		ui.DynamicOn(a.page.Get, func(page string) {
			switch page {
			case "首页":
				a.homeToolbar(pal, layout)
			case "配置":
				a.profileToolbar(pal, layout)
			default:
				a.monitorToolbar(pal, page, layout)
			}
		})
	}}
	nav.Header(dashboard.Colors(pal.dark), ui.NewMemo(func() dashboard.Layout {
		d := layout.Get()
		return dashboard.Layout{Left: d.left, Right: d.right, Tab: d.tab, Tools: d.tools, PageWidths: d.pageWidths}
	}), true)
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
