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
	"strconv"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mainPages = dashboard.PageTitles()

func mainPageIndex(page string) int { return dashboard.PageIndex(page) }

type dashboardLayout = dashboard.Layout

func headerAction(pal *palette, layout ui.Reader[dashboardLayout], key, icon, title string) ui.Element {
	return dashboard.HeaderPill(layout).Key(key).Label(title).Tooltip(title).Style(pal.toolButton()).Children(func() {
		symbol(icon, 16)
		ui.Text(title).Style(dashboard.PageTabFont(), s.MinWidth(0), s.Ellipsis("…"))
	})
}

func (a *workspace) dashboardLayout() ui.Reader[dashboardLayout] {
	return dashboard.HeaderLayout(a.tr, func() (float32, float32) {
		return ui.Current().TitleBar().Get().Left + paneGap - paneInset, headerRight + controlsRoom()
	}, dashboard.MiniTabsWidth(len(routingModes))+compactNetworkWidth+2*toolbarGap)
}

func (d *Dashboard) header(pal *palette, current ui.Reader[*workspace]) {
	colors := dashboard.Colors(pal.dark)
	hint, navigate := d.Tr, d.Page.Set
	var layout ui.Reader[dashboardLayout]
	if a := d.native; a != nil {
		hint, navigate, layout = a.pageHint, a.navigate, a.dashboardLayout()
	} else {
		layout = dashboard.HeaderLayout(d.Tr, nil, monitorMinWidth(len(logTabs), true))
	}
	nav := dashboard.Navigator{
		Page: d.Page, Tr: d.Tr, Hint: hint, Navigate: navigate,
		Profiles: d.Profiles != nil, Overrides: d.Overrides != nil, Settings: d.Settings != nil,
		ShowLogs: d.ShowLogs,
		Toolbar: func() {
			ui.DynamicOn(d.Page.Get, func(page string) {
				switch page {
				case "首页":
					d.HomeTools(layout)
				case "配置":
					if d.ProfileTools != nil {
						d.ProfileTools(layout)
					}
				case "覆写":
					if d.native != nil {
						d.native.overrideToolbar(pal, layout)
					} else if d.OverrideTools != nil {
						d.OverrideTools(layout)
					}
				case "设置":
					ui.Spacer()
					dashboard.Action(colors, "back-home", "house", d.Tr("首页"), colors.ToolIcon, func() bool { return false }, func() { navigate("首页") })
				default:
					ui.DynamicOn(current.Get, func(a *workspace) {
						if a != nil {
							a.monitorToolbar(pal, page, layout)
						}
					})
				}
			})
		},
	}
	nav.Header(colors, layout, d.native != nil)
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
