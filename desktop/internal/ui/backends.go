// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

type backend = model.Backend

func (a *workspace) saveBackend(id, name string, remove bool) {
	previous := *a.backends.Peek()
	list := slices.Clone(previous)
	idx := slices.IndexFunc(list, func(item backend) bool { return item.ID == id })
	if remove {
		if idx < 0 {
			return
		}
		list = slices.Delete(list, idx, idx+1)
	} else {
		c, err := controller.New(a.address.Peek(), "")
		if err != nil {
			a.problem.Set(err.Error())
			return
		}
		name = strings.TrimSpace(name)
		if name == "" {
			name = c.Endpoint()
		}
		if id == "" {
			id = uuid.NewString()
		}
		entry := backend{ID: id, Name: name, Endpoint: c.Endpoint()}
		if idx >= 0 {
			list[idx] = entry
		} else {
			list = append(list, entry)
		}
	}
	a.run(backendTask, "保存外部控制器", func(context.Context) (completion, error) {
		if err := a.db.SaveBackends(previous, list); err != nil {
			return nil, err
		}
		return func() {
			a.backends.Set(&list)
			a.settings.toast.Set("后端列表已保存")
		}, nil
	})
}

func (a *workspace) backendList(pal *palette) {
	list := *a.backends.Get()
	settingsGroup(pal, a.tr("后端"), "", func() {
		if len(list) == 0 {
			settingRow(pal, a.tr("暂无已保存后端"), "", func() {})
		}
		for _, entry := range list {
			entry := entry
			settingRow(pal, entry.Name, entry.Endpoint, func() {
				load := actionBtn("backend-load-"+entry.ID, a.tr("载入"), pal)
				load.OnClick(func() {
					a.backendSelected, a.backendName = entry.ID, entry.Name
					a.address.Set(entry.Endpoint)
					a.secret.Set("")
				})
				del := actionBtn("backend-del-"+entry.ID, a.tr("删除"), pal).Disabled(a.blocked(backendTask))
				del.OnClick(func() {
					a.saveBackend(entry.ID, "", true)
					if a.backendSelected == entry.ID {
						a.backendSelected, a.backendName = "", ""
					}
				})
			})
		}
		settingRow(pal, a.tr("名称"), "", func() {
			textField("backend-name", &a.backendName, a.tr("名称"), 260, pal)
		})
		ui.Row().Style(s.Gap(8), s.Padding(0, 0, 10, 0), s.Wrap(true), s.Justify(s.End), s.Align(s.Center)).Children(func() {
			add := actionBtn("backend-add", a.tr("新增"), pal).Disabled(a.blocked(backendTask))
			add.OnClick(func() {
				a.saveBackend("", a.backendName, false)
			})
			save := actionBtn("backend-save", a.tr("保存修改"), pal).Disabled(a.blocked(backendTask))
			save.OnClick(func() {
				if a.backendSelected == "" {
					a.problem.Set("请先载入后端")
				} else {
					a.saveBackend(a.backendSelected, a.backendName, false)
				}
			})
			check := actionBtn("backend-check", a.tr("检查连接"), pal).Disabled(a.blocked(checkTask))
			check.OnClick(func() {
				client, err := controller.New(a.address.Peek(), a.secret.Peek())
				if err != nil {
					a.problem.Set(err.Error())
				} else {
					a.run(checkTask, "检查后端", func(ctx context.Context) (completion, error) {
						_, err := client.Read(ctx)
						if err != nil {
							return nil, errors.Join(errors.New("检查失败"), err)
						}
						return func() {
							a.settings.toast.Set("后端认证成功")
						}, nil
					})
				}
			})
		})
	})
}
