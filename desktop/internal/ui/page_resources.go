// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"os"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) resourcesPage(c *ui.Context, pal *palette) {
	a.tabBar(c, pal, []navigationItem{{"资源库", "globe"}, {"Provider", "package-check"}, {"运行日志", "activity"}}, a.resourcesTab, func(i int) { a.resourcesTab = i })
	ui.Scroll(c).Grow(1).MinHeight(0).Gap(16).Children(func() {
		switch a.resourcesTab {
		case 0:
			a.catalogPage(c, pal)
		case 1:
			a.providerCard(c, pal)
		case 2:
			a.eventCard(c, pal)
			a.coreLogCard(c, pal)
		}
	})
}

func (a *workspace) catalogPage(c *ui.Context, pal *palette) {
	sectionCard(c, pal, ui.Column(c)).Children(func() {
		a.sectionHeading(c, pal, "globe", "地理数据", mint)
		manager := geo.Manager{Root: a.root, Assets: a.core.Assets}
		_ = a.geoRev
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
					return func() { a.geoRev++; a.notice.Set(name + " 已更新，重新启动内核后生效") }, nil
				})
			}
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, name).FontSize(13).Grow(1).SingleLine()
				ui.Text(c, a.tr(source)+" · "+a.tr(size)).FontSize(13).TextColor(pal.textMuted)
				if local {
					b := actionBtn(c, "geo-reset-"+name, a.tr("恢复内置"), pal)
					if a.busy.Get() {
						b.Disabled(true)
					}
					if b.Clicked() {
						change(true)
					}
				}
				b := actionBtn(c, "geo-update-"+name, a.tr("更新"), pal)
				if a.busy.Get() {
					b.Disabled(true)
				}
				if b.Clicked() {
					change(false)
				}
			})
		}
	})
	sectionCard(c, pal, ui.Column(c)).Children(func() {
		a.sectionHeading(c, pal, "folder", "数据目录", violet)
		ui.Text(c, a.root).FontSize(13).TextColor(pal.textMuted)
		open := actionBtn(c, "open-data-dir", a.tr("打开数据目录"), pal)
		if open.Clicked() {
			mygo.Shell.OpenPath(a.root)
		}
	})
}
