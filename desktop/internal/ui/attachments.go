// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) attachments(pal *palette, d *draft) {
	workspaceTitle(pal, a.tr("本地 Provider"))
	ui.Row(appCtx).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
		fieldBox("attach-name", &a.attachmentName, a.tr("相对路径，如 nodes.yaml"), 260, pal)
		add := actionBtn("attach-add", a.tr("添加文件"), pal).Disabled(a.busy.Get())
		if add.Clicked() {
			key := strings.TrimSpace(a.attachmentName)
			a.pick("选择 Provider 文件", func(path string) {
				if key == "" {
					key = filepath.Base(path)
				}
				p := d.p
				a.run("加载 Provider", func(ctx context.Context) (completion, error) {
					next, err := profile.Attach(p, key, path)
					if err != nil {
						return nil, err
					}
					if ctx.Err() != nil {
						return nil, ctx.Err()
					}
					return func() {
						if a.form.Peek() == d {
							form := *d
							form.p.Files = next.Files
							a.form.Set(&form)
						}
					}, nil
				})
			})
		}
	})
	for _, key := range slices.Sorted(maps.Keys(d.p.Files)) {
		workspaceRule(pal)
		ui.Row(appCtx).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(appCtx, key).FontSize(fontPx(14)).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(key)
			rm := actionBtn("attach-rm-"+key, a.tr("移除文件"), pal).Disabled(a.busy.Get())
			if rm.Clicked() {
				form := *d
				form.p.Files = maps.Clone(d.p.Files)
				delete(form.p.Files, key)
				a.form.Set(&form)
			}
		})
	}
}
