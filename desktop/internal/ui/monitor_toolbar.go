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

	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	toolbarH   = dashboard.ToolbarHeight
	toolbarGap = dashboard.ToolbarGap
	pauseWidth = 38
)

var routingModes = dashboard.RoutingModes

func monitorMinWidth(count int, actions bool) float32 {
	width := float32(toolbarH+toolbarGap) + dashboard.MiniTabsWidth(count)
	if actions {
		width += pauseWidth + toolbarH + 2*toolbarGap
	}
	return width
}

func (a *workspace) monitorToolbar(pal *palette, page string, dashboard ui.Reader[dashboardLayout]) {
	var items []navigationItem
	var active *Signal[int]
	var query *Signal[string]
	var hint string
	switch page {
	case "代理":
		a.proxyToolbar(pal, dashboard)
		return
	case "资源":
		a.resourceToolbar(pal, dashboard)
		return
	case "规则":
		items, active = ruleTabs, a.ruleKind
		query, hint = a.ruleQuery, a.tr("搜索规则或策略")
	case "连接":
		items, active = connectionTabs, a.connKind
		query, hint = a.connQuery, a.tr("搜索主机、进程或代理链")
	case "日志":
		items, active = logTabs, a.logsSource
		query, hint = a.logsQuery, a.tr("搜索日志")
	default:
		return
	}
	width := func() float32 { return dashboard.Get().Tools }
	var fixed float32
	if page == "连接" || page == "日志" {
		fixed = pauseWidth + toolbarH + 2*toolbarGap
	}
	minimum := monitorMinWidth(len(items), fixed != 0)
	// Preserve all actions on small screens by taking the shortfall out
	// of the gaps before shrinking the buttons.
	gap := func() float32 {
		gaps := float32(1)
		if fixed != 0 {
			gaps = 3
		}
		return max(2, toolbarGap-max(0, minimum-width())/gaps)
	}
	widths := a.tabs().Measure(tabItems(items))
	// Search has priority over full-size filters. Keep its input mounted while
	// the window resizes; only crossing the compact breakpoint changes focus.
	searchRoom := func() float32 { return width() - fixed - widths.Full - toolbarGap }
	expanded := ui.NewMemo(func() bool { return searchRoom() >= max(128, fontPx(100)) })
	wideFilters := ui.NewMemo(func() bool {
		return page == "日志" && searchRoom() >= logFilterWidth()+toolbarGap+max(180, fontPx(100))
	})
	searchWidth := func() float32 {
		w := searchRoom()
		if wideFilters.Get() {
			w -= logFilterWidth() + toolbarGap
		}
		return min(248, w)
	}
	layout := ui.NewMemo(func() tabLayout {
		return widths.Fit(max(minimum, width()) - fixed - toolbarH - toolbarGap)
	})
	slot := ui.Row().Key("monitor-toolbar").Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(toolbarH), s.Align(s.Center), s.Justify(s.End), s.Gap(gap))
	slot.Children(func() {
		ui.Dynamic(func() {
			if expanded.Get() {
				input := a.searchInput(pal, "monitor-search", query, hint, searchWidth, toolbarH, nil)
				ui.Shortcut(ui.Cmd, ui.KeyF, func() { input.Focus() })
			} else {
				a.searchPopover(pal, query, hint)
			}
		})
		ui.Dynamic(func() { a.tabBar(pal, page, items, active, layout.Get()) })
		switch page {
		case "连接":
			toolbarAction(pal, "conn-close-all", "x", a.tr("关闭全部")).Label(func() string {
				if a.browser != nil && strings.TrimSpace(a.connQuery.Get()) != "" {
					return a.tr("断开匹配项")
				}
				return a.tr("关闭全部")
			}).Disabled(func() bool {
				return a.connectionsStale() || a.connKind.Get() != 0 || a.running(connectionTask) || a.connFrozen.Get() != nil || len(a.metrics.Get().Connections) == 0
			}).OnClick(a.confirmCloseAll)
			ui.Dynamic(func() { a.pauseMetrics(pal, a.connFrozen) })
		case "日志":
			ui.Dynamic(func() { a.logFilters(pal, wideFilters.Get()) })
			ui.Dynamic(func() { a.pauseLogs(pal) })
		}
	})
}

func (a *workspace) toolbarSearch(pal *palette, key string, query *Signal[string], hint string, width func() float32) {
	ui.DynamicOn(func() bool { return width() < 120 }, func(compact bool) {
		if compact {
			a.searchPopover(pal, query, hint)
			return
		}
		field := a.searchInput(pal, key, query, hint, width, toolbarH, nil)
		ui.Shortcut(ui.Cmd, ui.KeyF, func() { field.Focus() })
	})
}

func (a *workspace) searchPopover(pal *palette, query *Signal[string], hint string) {
	open := NewSignal(false)
	anchor := toolbarAction(pal, "show-search", "search", hint).Style(
		s.When(func() bool { return query.Get() != "" || open.Get() }, s.TextColor(pal.toolActive)),
	)
	anchor.OnClick(func() { open.Set(!open.Peek()) })
	ui.Shortcut(ui.Cmd, ui.KeyF, func() { open.Set(true) })
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		menuPanel(panel, pal).Style(s.Width(284), s.Padding(10), s.Radius(16))
		a.searchInput(pal, "monitor-search", query, hint, nil, toolbarH, open).AutoFocus()
	}, popupPlacement(s.Start))
}

func (a *workspace) pauseMetrics(pal *palette, frozen *Signal[*traffic.Metrics]) {
	a.pauseButton(pal, frozen.Get() != nil, func() {
		if frozen.Peek() == nil {
			frozen.Set(a.metrics.Peek())
		} else {
			frozen.Set(nil)
		}
	})
}

func (a *workspace) pauseButton(pal *palette, paused bool, click func()) {
	icon, title := "pause", "暂停"
	if paused {
		icon, title = "play", "继续"
	}
	toolbarAction(pal, "pause", icon, a.tr(title)).Style(s.Width(pauseWidth), s.When(paused, s.TextColor(pal.toolActive))).OnClick(click)
}

func (a *workspace) searchInput(pal *palette, key string, value *Signal[string], placeholder string, width func() float32, height float32, popover *Signal[bool]) ui.Element {
	return dashboard.ToolbarInput(dashboard.Colors(pal.dark), key, value, width, height, dashboard.InputOptions{
		Icon: searchIcon, Placeholder: placeholder, Short: a.tr("搜索"), Clear: a.tr("清空搜索"), Popover: popover,
	})
}
