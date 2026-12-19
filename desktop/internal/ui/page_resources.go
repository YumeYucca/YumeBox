// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"os"

	"github.com/YumeYucca/YumeBox-Desktop/internal/geo"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) resourcesPage() {
	tab := ui.NewSignal(0)
	a.tabBar([]navigationItem{{"资源库", "globe"}, {"Provider", "package-check"}, {"Sub-Store", "folder"}, {"运行日志", "activity"}}, tab.Get, tab.Set)
	ui.DynamicOn(tab.Get, func(which int) {
		ui.ScrollView().Style(stretch, s.Gap(16), pageIn).Children(func() {
			switch which {
			case 0:
				a.catalogPage()
			case 1:
				a.providerCard()
			case 2:
				a.substoreCard()
			case 3:
				a.eventCard()
			}
		})
	})
}

func (a *workspace) catalogPage() {
	ui.Column().Style(card).Children(func() {
		a.sectionHeading("globe", "地理数据", mint)
		manager := geo.Manager{Root: a.db.Root, Assets: a.core.Assets}
		revision := ui.NewSignal(0)
		ui.DynamicOn(revision.Get, func(v int) {
			for _, name := range geo.Names {
				path, local := manager.Source(name)
				size := "缺失"
				if f, err := os.Stat(path); err == nil {
					size = formatBytes(f.Size())
				}
				source := "内置"
				if local {
					source = "本地更新"
				}
				change := func(reset bool) {
					a.run("处理 "+name, func(ctx context.Context) (completion, error) {
						var err error
						if reset {
							err = manager.Reset(name)
						} else {
							err = manager.Update(ctx, name)
						}
						if err != nil {
							return nil, err
						}
						return func() { revision.Set(v + 1); a.notice.Set(name + " 已更新，重新启动内核后生效") }, nil
					})
				}
				ui.Row().Style(row).Children(func() {
					ui.Text(name).Style(stretch, s.SingleLine(true))
					ui.Text(a.tr(source) + " · " + a.tr(size)).Style(muted)
					if local {
						action(a.tr("恢复内置"), func() { change(true) }).Disabled(a.busy)
					}
					action(a.tr("更新"), func() { change(false) }).Disabled(a.busy)
				})
			}
		})
	})
	ui.Column().Style(card).Children(func() {
		browser := ui.NewSignal(false)
		ui.Row().Style(row).Children(func() {
			symbol("zashboard", 19)
			ui.Text(a.tr("控制面板")).Style(sectionTitle, stretch)
			ui.Switch(browser, a.tr("用系统浏览器打开"))
		})
		ui.Row().Style(row).Children(func() {
			for _, item := range []struct{ name, link string }{{"Zashboard", "https://board.zash.run.place/"}, {"MetaCubeXD", "https://metacubex.github.io/metacubexd/"}, {"Yacd", "https://yacd.metacubex.one/"}} {
				action(item.name, func() {
					if browser.Peek() {
						a.externalPage(item.link)
					} else {
						a.openPanel(item.name, item.link)
					}
				})
			}
		})
	})
	ui.Column().Style(card).Children(func() {
		a.sectionHeading("folder", "数据目录", violet)
		ui.Text(a.db.Root).Style(muted)
		action(a.tr("打开数据目录"), func() { mygo.Shell.OpenPath(a.db.Root) })
	})
}
