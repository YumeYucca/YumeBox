// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/backup"
	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

// Endpoints are persistent. The user can explicitly save credentials in the OS vault.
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
		if err := a.db.Save("backends", list); err != nil {
			return nil, err
		}
		return func() { a.backends.Set(&list); a.notice.Set("后端列表已保存") }, nil
	})
}

func (a *workspace) backendList() {
	selected := ui.NewSignal("")
	name := ui.NewSignal("")
	ui.DynamicOn(a.backends.Get, func(list *[]backend) {
		for _, entry := range *list {
			ui.Row().Style(row).Children(func() {
				ui.Text(entry.Name).Style(stretch, s.SingleLine(true))
				action(a.tr("载入"), func() { selected.Set(entry.ID); name.Set(entry.Name); a.address.Set(entry.Endpoint); a.secret.Set("") }).Disabled(a.busy)
				action(a.tr("删除"), func() {
					a.saveBackend(entry.ID, "", true)
					if selected.Peek() == entry.ID {
						selected.Set("")
						name.Set("")
					}
				}).Disabled(a.busy)
			})
		}
	})
	ui.Row().Style(row).Children(func() {
		ui.TextInput(name).Placeholder(a.tr("后端名称")).Style(stretch)
		action(a.tr("新增"), func() { a.saveBackend("", name.Peek(), false) }).Disabled(a.busy)
		action(a.tr("保存修改"), func() {
			if selected.Peek() == "" {
				a.problem.Set("请先载入后端")
				return
			}
			a.saveBackend(selected.Peek(), name.Peek(), false)
		}).Disabled(a.busy)
		action(a.tr("检查连接"), func() {
			client, err := controller.New(a.address.Peek(), a.secret.Peek())
			if err != nil {
				a.problem.Set(err.Error())
				return
			}
			a.run("检查后端", func(ctx context.Context) (completion, error) {
				_, err := client.Read(ctx)
				if err != nil {
					return nil, errors.Join(errors.New("检查失败"), err)
				}
				return func() { a.notice.Set("后端认证成功") }, nil
			})
		}).Disabled(a.busy)
	})
}
