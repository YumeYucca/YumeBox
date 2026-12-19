// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) attachments(d *draft) {
	name := ui.NewSignal("")
	ui.Text(a.tr("本地 Provider")).Style(muted)
	ui.TextInput(name).Placeholder(a.tr("相对路径，如 nodes.yaml"))
	action(a.tr("添加文件"), func() {
		key := strings.TrimSpace(name.Peek())
		a.pick("选择 Provider 文件", func(path string) {
			if key == "" {
				key = filepath.Base(path)
			}
			p := d.p
			a.run("加载 Provider", func(ctx context.Context) (completion, error) {
				next, err := p.Attach(key, path)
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
	}).Disabled(a.busy)
	for _, key := range slices.Sorted(maps.Keys(d.p.Files)) {
		ui.Text(key).Style(muted)
		action(a.tr("移除文件"), func() { form := *d; form.p.Files = maps.Clone(d.p.Files); delete(form.p.Files, key); a.form.Set(&form) }).Disabled(a.busy)
	}
}
