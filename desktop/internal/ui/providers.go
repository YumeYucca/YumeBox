// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"
	"github.com/YumeYucca/YumeBox-Desktop/internal/proxy"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) providerCard() {
	kind := ui.NewSignal("代理")
	items := ui.NewSignal[*[]controller.Provider](nil)
	load := func(names []string) {
		c := a.client
		if c == nil {
			a.problem.Set("请先启动内核、预览节点或连接远程控制器")
			return
		}
		k := "proxies"
		if kind.Peek() == "规则" {
			k = "rules"
		}
		a.run("读取 Provider", func(ctx context.Context) (completion, error) {
			var failed error
			for i, name := range names {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				a.window.Post(func() {
					if ctx.Err() == nil {
						a.task.Set(fmt.Sprintf("更新 Provider · %d / %d", i+1, len(names)))
					}
				})
				if err := c.UpdateProvider(ctx, k, name); err != nil {
					failed = errors.Join(failed, fmt.Errorf("%s · %w", name, err))
				}
			}
			list, err := c.Providers(ctx, k)
			if err != nil {
				return nil, errors.Join(failed, err)
			}
			var snap *proxy.Snapshot
			if len(names) > 0 {
				snap, err = c.Read(ctx)
			}
			return func() {
				if c == a.client {
					if snap != nil {
						a.publish(snap)
					}
					items.Set(&list)
				}
			}, errors.Join(failed, err)
		})
	}
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("Provider").Style(sectionTitle, stretch)
			ui.SelectNamed(kind, []string{"代理", "规则"}, a.tr).Style(s.Width(90)).Disabled(a.busy)
			action(a.tr("读取列表"), func() { load(nil) }).Disabled(a.busy)
		})
		ui.DynamicOn(kind.Get, func(_ string) { items.Set(nil) })
		ui.DynamicOn(a.remote.Get, func(_ bool) { items.Set(nil) })
		ui.DynamicOn(a.local.Get, func(_ engine.State) { items.Set(nil) })
		ui.DynamicOn(items.Get, func(list *[]controller.Provider) {
			if list == nil {
				return
			}
			if len(*list) == 0 {
				ui.Text(a.tr("当前没有此类 Provider")).Style(muted)
				return
			}
			var all []string
			for _, item := range *list {
				count := len(item.Proxies)
				if kind.Peek() == "规则" {
					count = item.RuleCount
				}
				ui.Row().Style(row).Children(func() {
					ui.Text(item.Name).Style(stretch, s.SingleLine(true))
					ui.Text(fmt.Sprintf("%s · %d 项", item.VehicleType, count)).Style(muted)
					if strings.EqualFold(item.VehicleType, "http") {
						all = append(all, item.Name)
						action(a.tr("更新"), func() { load([]string{item.Name}) }).Disabled(a.busy)
					}
				})
			}
			if len(all) > 0 {
				action(a.tr("更新全部在线项"), func() { load(all) }).Disabled(a.busy)
			}
		})
	})
}
