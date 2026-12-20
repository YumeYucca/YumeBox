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

func (a *workspace) attachments(c *ui.Context, pal *palette, d *draft) {
	ui.Text(c, a.tr("本地 Provider")).FontSize(13).TextColor(pal.textMuted)
	fieldBox(c, "attach-name", &a.attachmentName, a.tr("相对路径，如 nodes.yaml"), 260, pal)
	add := actionBtn(c, "attach-add", a.tr("添加文件"), pal)
	if a.busy.Get() {
		add.Disabled(true)
	}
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
	for _, key := range slices.Sorted(maps.Keys(d.p.Files)) {
		key := key
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, key).FontSize(13).TextColor(pal.textMuted).Grow(1)
			rm := actionBtn(c, "attach-rm-"+key, a.tr("移除文件"), pal)
			if a.busy.Get() {
				rm.Disabled(true)
			}
			if rm.Clicked() {
				form := *d
				form.p.Files = maps.Clone(d.p.Files)
				delete(form.p.Files, key)
				a.form.Set(&form)
			}
		})
	}
}
