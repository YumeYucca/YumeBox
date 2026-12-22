// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"os"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) resourcesPage(pal *palette) {
	scrollArea("外部资源", func() {
		ui.Column().Style(s.Gap(workspaceSectionGap)).Children(func() {
			a.catalogPage(pal)
			a.providerCard(pal)
		})
	})
}

func (a *workspace) catalogPage(pal *palette) {
	manager := geo.Manager{Root: a.root, Assets: a.core.Assets}
	type asset struct {
		name, size string
		local      bool
	}
	files := ui.NewAsync(a.geoRev.Get, func(ctx context.Context, _ int) ([]asset, error) {
		entries := make([]asset, 0, len(geo.Names))
		for _, name := range geo.Names {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			path, local := manager.Source(name)
			size := "缺失"
			if f, err := os.Stat(path); err == nil {
				size = formatBytes(f.Size())
			}
			entries = append(entries, asset{name, size, local})
		}
		return entries, nil
	})
	ui.Dynamic(func() {
		entries := files.Get()
		workspaceRows(pal, a.tr("地理数据"), func() {
			for _, file := range entries {
				name, local, size := file.name, file.local, file.size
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
						return func() {
							a.geoRev.Update(func(i int) int { return i + 1 })
							a.notice.Set(name + " 已更新，重新启动内核后生效")
						}, nil
					})
				}
				settingRow(pal, name, a.tr(source)+" · "+a.tr(size), func() {
					if local {
						b := actionBtn("geo-reset-"+name, a.tr("恢复内置"), pal).Disabled(a.busy.Get())
						b.OnClick(func() { change(true) })
					}
					b := actionBtn("geo-update-"+name, a.tr("更新"), pal).Disabled(a.busy.Get())
					b.OnClick(func() { change(false) })
				})
			}
		})
	})
}
