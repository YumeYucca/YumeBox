// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"os"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"
)

func (a *workspace) resourcesPage(pal *palette, page string) {
	switch page {
	case "连接":
		contentColumn(920).Grow(1).MinHeight(0).Gap(workspaceCardGap).Children(func() { a.connections(pal) })
		return
	case "运行日志":
		a.logsPage(pal)
		return
	}
	scrollArea(page, nil, func() {
		contentColumn(880).Gap(workspaceSectionGap).Children(func() {
			if page == "外部资源" {
				a.catalogPage(pal)
				a.providerCard(pal)
			}
		})
	}).Grow(1).MinHeight(0)
}

func (a *workspace) catalogPage(pal *palette) {
	workspaceRows(pal, a.tr("地理数据"), func() {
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
			settingRow(pal, name, a.tr(source)+" · "+a.tr(size), func() {
				if local {
					b := actionBtn("geo-reset-"+name, a.tr("恢复内置"), pal).Disabled(a.busy.Get())
					if b.Clicked() {
						change(true)
					}
				}
				b := actionBtn("geo-update-"+name, a.tr("更新"), pal).Disabled(a.busy.Get())
				if b.Clicked() {
					change(false)
				}
			})
		}
	})
}
