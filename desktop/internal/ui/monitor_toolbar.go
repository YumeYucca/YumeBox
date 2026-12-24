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
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	toolbarH   = 32
	toolbarGap = 12
	pauseWidth = 38
	miniTabW   = 29
)

func miniTabsWidth(count int) float32 { return 4 + miniTabW*float32(count) }

var routingModes = [...]struct{ id, key, icon string }{
	{"rule", "规则", "list"}, {"global", "全局", "globe"}, {"direct", "直连", "arrow-up-right"},
}

type toolbarTabWidths struct{ full, tight float32 }

func (a *workspace) measureToolbarTabs(items []navigationItem) toolbarTabWidths {
	text := float32(4)
	font := tabFont()
	for _, item := range items {
		text += ui.Current().ShapeText(a.tr(item.title), font, 0).Width + 2
	}
	n := float32(len(items))
	return toolbarTabWidths{full: text + 24*n, tight: text + 12*n}
}

func (w toolbarTabWidths) layout(available float32) tabLayout {
	switch {
	case available >= w.full:
		return tabFull
	case available >= w.tight:
		return tabTight
	default:
		return tabMini
	}
}

func (a *workspace) routingControl(pal *palette, available func() float32) {
	var items [len(routingModes)]navigationItem
	for i, mode := range routingModes {
		items[i] = navigationItem{title: mode.key, icon: mode.icon}
	}
	widths := a.measureToolbarTabs(items[:])
	layout := ui.NewMemo(func() tabLayout { return widths.layout(available()) })
	confirmed := func() int {
		if snap := a.data.Get(); snap != nil {
			for i, mode := range routingModes {
				if strings.EqualFold(mode.id, snap.Mode) {
					return i
				}
			}
		}
		return -1
	}
	selected := ui.NewSignal(-1)
	ui.Watch(confirmed, func(i, _ int) { selected.Set(i) })
	ui.Dynamic(func() {
		bar := a.tabBar(pal, "运行模式", items[:], selected, layout.Get())
		bar.Disabled(func() bool { return a.data.Get() == nil || a.running(snapshotTask) })
		bar.Tooltip(func() string {
			if a.data.Get() == nil {
				return a.tr("请先启动内核、预览节点或连接远程控制器")
			}
			return ""
		})
		// TabsBase writes the user's choice before OnChange. Keep the thumb
		// on the confirmed mode until the controller publishes its response.
		bar.OnChange(func() {
			requested := selected.Peek()
			selected.Set(confirmed())
			a.mode(routingModes[requested].id)
		})
	})
}

func (a *workspace) monitorToolbar(pal *palette, page string, dashboard ui.Reader[dashboardLayout]) {
	var items []navigationItem
	var active *Signal[int]
	var query *Signal[string]
	var hint string
	switch page {
	case "首页":
		a.homeToolbar(pal, dashboard)
		return
	case "代理":
		a.proxyToolbar(pal, dashboard)
		return
	case "配置":
		a.profileToolbar(pal, dashboard)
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
	}
	width := func() float32 { return dashboard.Get().tools }
	var fixed float32
	if page == "连接" || page == "日志" {
		fixed = pauseWidth + toolbarH + 2*toolbarGap
	}
	minimum := fixed + toolbarH + toolbarGap + miniTabsWidth(len(items))
	widths := a.measureToolbarTabs(items)
	// Search has priority over full-size filters. Keep its input mounted while
	// the window resizes; only crossing the compact breakpoint changes focus.
	searchRoom := func() float32 { return width() - fixed - widths.full - toolbarGap }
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
		return widths.layout(max(minimum, width()) - fixed - toolbarH - toolbarGap)
	})
	slot := ui.Row().Key("monitor-toolbar").Style(s.Grow(1), s.Basis(0), s.MinWidth(minimum), s.Height(toolbarH), s.Align(s.Center), s.Justify(s.End), s.Gap(toolbarGap))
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
			toolbarAction(pal, "conn-close-all", "x", a.tr("关闭全部")).Disabled(func() bool {
				return a.connKind.Get() != 0 || a.running(connectionTask) || a.connFrozen.Get() != nil || len(a.metrics.Get().Connections) == 0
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

type toolbarInputOptions struct {
	icon                      *ui.SVG
	placeholder, short, clear string
	popover                   *Signal[bool]
	submit                    func()
}

func (a *workspace) searchInput(pal *palette, key string, value *Signal[string], placeholder string, width func() float32, height float32, popover *Signal[bool]) ui.Element {
	return toolbarInput(pal, key, value, width, height, toolbarInputOptions{
		icon: searchIcon, placeholder: placeholder, short: a.tr("搜索"), clear: a.tr("清空搜索"), popover: popover,
	})
}

func toolbarInput(pal *palette, key string, value *Signal[string], width func() float32, height float32, opts toolbarInputOptions) ui.Element {
	frame := ui.Row().Key(key).Style(s.Height(height), s.Padding(0, 8, 0, 10), s.Gap(6),
		s.Align(s.Center), s.Radius(height/2), s.Cursor(s.CursorText), s.NoShrink(true))
	if width != nil {
		frame.Style(s.Width(width))
	}
	fieldFrame(frame, pal, s.Of(s.Background(pal.track), s.BorderColor(s.Transparent)))
	var input ui.Element
	frame.Children(func() {
		ui.Icon(opts.icon).Style(s.Width(15), s.Height(15), s.NoShrink(true), fieldFeedback, s.TextColor(func() s.Color {
			if frame.FocusWithin() {
				return pal.text
			}
			return pal.trackMuted
		}))
		field := ui.TextInputBase(value).OnSubmit(opts.submit)
		textWidth := ui.Current().ShapeText(opts.placeholder, s.FontSize(fontPx(13)), 0).Width
		size := field.Size()
		field.Placeholder(func() string {
			if size.Get().Width < textWidth+4 {
				return opts.short
			}
			return opts.placeholder
		}).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEscape {
				return false
			}
			if value.Peek() != "" {
				value.Set("")
				return true
			}
			if opts.popover != nil {
				opts.popover.Set(false)
				return true
			}
			return false
		})
		input = field.Key("in").Label(opts.placeholder).FocusRing(false).Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.FontSize(fontPx(13)), s.PlaceholderColor(pal.trackMuted))
		ui.Box().Style(s.Width(18), s.Height(18), s.NoShrink(true)).Children(func() {
			ui.Show(func() bool { return value.Get() != "" }, func() {
				roundAction(pal, "clear-query", "x", opts.clear).Style(s.Width(18), s.Height(18), s.Radius(9)).OnClick(func() { value.Set(""); input.Focus() })
			})
		})
	})
	frame.OnClick(func() { input.Focus() })
	return input
}
