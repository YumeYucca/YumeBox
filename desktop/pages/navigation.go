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

package pages

import (
	"context"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	desktop "github.com/YumeYucca/YumeBox/desktop/internal/ui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var body = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0))

func paneWidth() float32    { return min(1200, ui.Current().Size().Get().Width-18) }
func contentWidth() float32 { return paneWidth() - 36 }
func narrow() bool          { return contentWidth() < 560 }

func scrollPage(content func()) {
	desktop.ScrollPage(content, body, s.Gap(14))
}

func header(pal *dashboard.Palette, tr func(string) string, page *ui.Signal[string], current ui.Reader[*session], data ui.Reader[*proxy.Snapshot], busy func() bool, configure, connect, disconnect func(), router *routerView) {
	tabs := dashboard.Tabs{Tr: tr}
	titles := dashboard.PageTitles()
	var widths [len(titles)]float32
	for i, label := range titles {
		widths[i] = dashboard.PageTabWidth(tr(label))
	}
	compact := func() bool { return paneWidth() < 482 }
	layout := ui.NewMemo(func() dashboard.Layout {
		inset := 14 + max(0, (ui.Current().Size().Get().Width-18-1200)/2)
		return dashboard.Layout{Left: inset, Right: inset, Tab: 96, Tools: paneWidth() - 28 - 96 - 68 - 24, PageWidths: &widths}
	})
	networkToolbar := func() {
		ui.Spacer()
		ui.Row().Style(s.Align(s.Center), s.NoShrink(true), s.Gap(10)).Children(func() {
			ui.Show(func() bool { return !compact() || paneWidth() >= 356 }, func() {
				tabs.Modes(pal, func() float32 {
					if compact() {
						return 92
					}
					if router != nil {
						return layout.Get().Tools - 184
					}
					return layout.Get().Tools - 164
				}, data.Get, busy, func(mode string) {
					if a := current.Get(); a != nil {
						a.refresh(func(ctx context.Context) error { return a.client.SetMode(ctx, mode) })
					}
				})
			})
			if router != nil {
				router.toolbar(pal, configure)
				return
			}
			ui.DynamicOn(current.Get, func(a *session) {
				if a == nil {
					dashboard.Action(pal, "configure", "server-cog", "配置", pal.ToolIcon, func() bool { return paneWidth() < 560 }, configure)
					dashboard.Action(pal, "connect", "power", "连接", pal.ToolActive, func() bool { return paneWidth() < 560 }, connect).Disabled(busy)
				} else {
					dashboard.Action(pal, "configure", "settings", "配置", pal.ToolIcon, func() bool { return paneWidth() < 560 }, configure)
					dashboard.Action(pal, "disconnect", "square", "断开", pal.Danger, func() bool { return paneWidth() < 560 }, disconnect)
				}
			})
		})
	}
	toolbar := func() {
		ui.DynamicOn(page.Get, func(name string) {
			switch name {
			case "首页":
				networkToolbar()
			case "配置":
				if router == nil {
					networkToolbar()
					return
				}
				router.profileToolbar(pal, tr, func() float32 {
					if compact() {
						return paneWidth() - 134
					}
					return layout.Get().Tools
				})
			case "设置":
				ui.Spacer()
				dashboard.Action(pal, "back-home", "house", "首页", pal.ToolIcon, func() bool { return false }, func() { page.Set("首页") })
			default:
				ui.DynamicOn(current.Get, func(a *session) {
					if a == nil {
						ui.Spacer()
						return
					}
					a.monitor.Toolbar(name, func() float32 {
						if compact() {
							return paneWidth() - 134
						}
						return layout.Get().Tools
					})
				})
			}
		})
	}
	nav := dashboard.Navigator{Page: page, Tr: tr, Hint: tr, Navigate: func(title string) {
		if title == "设置" && router == nil {
			configure()
			return
		}
		page.Set(title)
	}, Toolbar: toolbar}
	ui.Show(compact, func() {
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(46), s.Align(s.Center), s.Padding(0, 10)).Children(func() {
			options := titles[:]
			if router != nil {
				options = append(options, "设置")
			}
			ui.Select(page, options).Label("页面").Style(s.Width(96), s.MinWidth(96), s.Height(32))
			toolbar()
		})
	}, func() { nav.Header(pal, layout, false) })
}
