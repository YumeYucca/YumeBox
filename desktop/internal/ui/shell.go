// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) mountDashboard() {
	a.window = ui.Current()
	a.theme(a.cfg.Peek())
	size := a.window.Size()
	ui.Column().Style(fill, s.Background(surface)).OnFileDrop(func(paths []string) {
		if len(paths) > 0 {
			a.importPath(paths[0])
		}
	}).Children(func() {
		ui.DynamicOn(func() string { return a.cfg.Get().Language }, func(_ string) {
			ui.DynamicOn(func() int {
				w := size.Get().Width
				if w < 800 {
					return 0
				}
				if w < 1100 || a.collapsed.Get() {
					return 1
				}
				return 2
			}, func(width int) {
				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Stretch)).Children(func() {
					a.backdrop()
					if width > 0 {
						a.sidebar(width == 1)
					}
					ui.Column().Style(stretch, s.MinHeight(0), s.Background(surface), s.Overflow(s.Clip)).Children(func() {
						ui.Show(func() bool { return a.page.Get() == "首页" && !a.cfg.Get().Classic }, a.scenery, func() { ui.Show(func() bool { return a.page.Get() != "首页" }, a.pagePaper) })
						a.titleBar(width)
						ui.DynamicOn(a.page.Get, func(page string) {
							if page == "首页" {
								a.home()
								return
							}
							ui.Column().Style(stretch, s.MinHeight(0), s.Padding(2, 24, 22, 24), s.Gap(16), pageIn).Children(func() {
								a.pageHeader(page)
								switch page {
								case "配置":
									a.profiles()
								case "代理":
									a.proxies()
								case "设置":
									a.settings()
								case "连接":
									a.connections()
								case "流量统计":
									a.traffic()
								case "扩展资源":
									a.resourcesPage()
								}
							})
						})
					})
				})
				if width == 0 {
					ui.Row().Style(s.Padding(6, 12), s.Background(sheet), s.Gap(4)).Children(func() {
						for _, item := range sections {
							a.nav(item.label, item.icon, true, true).Style(s.Grow(1))
						}
					})
				}
			})
		})
	})
	a.expireNotices()
	a.ticks()
	a.window.Post(a.startup)
}

func funcLabel(busy bool) string {
	if busy {
		return "取消"
	}
	return "关闭"
}

func (a *workspace) status() string {
	if a.remote.Get() {
		return "外部控制器"
	}
	st := a.local.Get()
	if st.Preview && st.Phase == engine.Running {
		return "节点预览"
	}
	return string(st.Phase)
}
