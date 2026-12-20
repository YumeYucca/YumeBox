// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/backup"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"

	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

type backend = backup.Backend

func (a *workspace) saveBackend(id, name string, remove bool) {
	list := slices.Clone(*a.backends.Peek())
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
	a.run("保存外部控制器", func(context.Context) (completion, error) {
		if err := a.db.SaveBackends(list); err != nil {
			return nil, err
		}
		return func() {
			a.backends.Set(&list)
			a.settings.toast = "后端列表已保存"
			a.invalidate()
		}, nil
	})
}

func (a *workspace) backendList(c *ui.Context, pal *palette) {
	list := *a.backends.Get()
	settingsGroup(c, pal, a.tr("已保存后端"), "", func() {
		if len(list) == 0 {
			settingRow(c, pal, a.tr("暂无已保存后端"), "", func() {})
		}
		for _, entry := range list {
			entry := entry
			settingRow(c, pal, entry.Name, entry.Endpoint, func() {
				load := actionBtn(c, "backend-load-"+entry.ID, a.tr("载入"), pal).Disabled(a.busy.Get())
				if load.Clicked() {
					a.backendSelected, a.backendName = entry.ID, entry.Name
					a.address.Set(entry.Endpoint)
					a.secret.Set("")
				}
				del := actionBtn(c, "backend-del-"+entry.ID, a.tr("删除"), pal).Disabled(a.busy.Get())
				if del.Clicked() {
					a.saveBackend(entry.ID, "", true)
					if a.backendSelected == entry.ID {
						a.backendSelected, a.backendName = "", ""
					}
				}
			})
		}
		settingRow(c, pal, a.tr("后端名称"), a.tr("保存当前地址或修改选中的后端"), func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				textField(c, "backend-name", &a.backendName, a.tr("后端名称"), 180, pal)
				add := actionBtn(c, "backend-add", a.tr("新增"), pal).Disabled(a.busy.Get())
				if add.Clicked() {
					a.saveBackend("", a.backendName, false)
				}
				save := actionBtn(c, "backend-save", a.tr("保存修改"), pal).Disabled(a.busy.Get())
				if save.Clicked() {
					if a.backendSelected == "" {
						a.problem.Set("请先载入后端")
					} else {
						a.saveBackend(a.backendSelected, a.backendName, false)
					}
				}
				check := actionBtn(c, "backend-check", a.tr("检查连接"), pal).Disabled(a.busy.Get())
				if check.Clicked() {
					client, err := controller.New(a.address.Peek(), a.secret.Peek())
					if err != nil {
						a.problem.Set(err.Error())
					} else {
						a.run("检查后端", func(ctx context.Context) (completion, error) {
							_, err := client.Read(ctx)
							if err != nil {
								return nil, errors.Join(errors.New("检查失败"), err)
							}
							return func() {
								a.settings.toast = "后端认证成功"
								a.invalidate()
							}, nil
						})
					}
				}
			})
		})
	})
}
