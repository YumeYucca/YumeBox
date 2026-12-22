// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/profile"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) attachments(pal *palette, d *draft) {
	ui.Text(a.tr("本地 Provider")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
	fieldBox("attach-name", &a.attachmentName, a.tr("相对路径，如 nodes.yaml"), 260, pal)
	add := actionBtn("attach-add", a.tr("添加文件"), pal).Disabled(a.blocked(draftTask | dialogTask))
	add.OnClick(func() {
		key := strings.TrimSpace(a.attachmentName)
		a.pick(draftTask, "选择 Provider 文件", func(path string) {
			if key == "" {
				key = filepath.Base(path)
			}
			p := d.p
			a.run(draftTask, "加载 Provider", func(ctx context.Context) (completion, error) {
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
	})
	for _, key := range slices.Sorted(maps.Keys(d.p.Files)) {
		key := key
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(key).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.Grow(1))
			rm := actionBtn("attach-rm-"+key, a.tr("移除文件"), pal).Disabled(a.blocked(draftTask))
			rm.OnClick(func() {
				form := *d
				form.p.Files = maps.Clone(d.p.Files)
				delete(form.p.Files, key)
				a.form.Set(&form)
			})
		})
	}
}
