// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"os"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) resourcesPage(pal *palette) {
	a.tabBar(pal, []navigationItem{{"资源库", "globe"}, {"Provider", "package-check"}, {"运行日志", "activity"}}, a.resourcesTab, func(i int) { a.resourcesTab = i })
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(16)).Children(func() {
		switch a.resourcesTab {
		case 0:
			a.catalogPage(pal)
		case 1:
			a.providerCard(pal)
		case 2:
			a.eventCard(pal)
			a.coreLogCard(pal)
		}
	})
}

func (a *workspace) catalogPage(pal *palette) {
	sectionCard(pal, ui.Column()).Children(func() {
		a.sectionHeading(pal, "globe", "地理数据", mint)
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
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(name).Style(s.FontSize(fontPx(13)), s.Grow(1), s.SingleLine(true))
				ui.Text(a.tr(source)+" · "+a.tr(size)).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
				if local {
					b := actionBtn("geo-reset-"+name, a.tr("恢复内置"), pal).Disabled(a.busy)
					b.OnClick(func() {
						change(true)
					})
				}
				b := actionBtn("geo-update-"+name, a.tr("更新"), pal).Disabled(a.busy)
				b.OnClick(func() {
					change(false)
				})
			})
		}
	})
	sectionCard(pal, ui.Column()).Children(func() {
		a.sectionHeading(pal, "folder", "数据目录", violet)
		ui.Text(a.root).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		open := actionBtn("open-data-dir", a.tr("打开数据目录"), pal)
		open.OnClick(func() {
			mygo.Shell.OpenPath(a.root)
		})
	})
}
