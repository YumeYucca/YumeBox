// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/features/providers"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/proxy"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) providerCard(c *ui.Context, pal *palette) {
	load := func(names []string) {
		client := a.client
		if client == nil {
			a.problem.Set("请先启动内核、预览节点或连接远程控制器")
			return
		}
		k := providers.Kind(a.providerKind)
		a.run("读取 Provider", func(ctx context.Context) (completion, error) {
			list, err := a.providersSvc.Update(ctx, client, k, names, func(done, total int) {
				a.update(func() {
					if ctx.Err() == nil {
						a.task.Set(fmt.Sprintf("更新 Provider · %d / %d", done, total))
					}
				})
			})
			if list == nil {
				return nil, err
			}
			var snap *proxy.Snapshot
			var readErr error
			if len(names) > 0 {
				snap, readErr = client.Read(ctx)
			}
			return func() {
				if client == a.client {
					if snap != nil {
						a.publish(snap)
					}
					a.providerItems, a.providerLoaded = list, true
				}
			}, errors.Join(err, readErr)
		})
	}
	sectionCard(c, pal, ui.Column(c)).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, "Provider").FontSize(17).FontWeight(700).Grow(1)
			kind := popup(c, "provider-kind", &a.providerKind, []string{"代理", "规则"}, a.tr, 110, pal)
			if kind.Changed() {
				a.providerItems, a.providerLoaded = nil, false
			}
			read := actionBtn(c, "provider-read", a.tr("读取列表"), pal)
			if a.busy.Get() {
				read.Disabled(true)
			}
			if read.Clicked() {
				load(nil)
			}
		})
		if !a.providerLoaded || a.providerItems == nil {
			return
		}
		if len(a.providerItems) == 0 {
			ui.Text(c, a.tr("当前没有此类 Provider")).FontSize(13).TextColor(pal.textMuted)
			return
		}
		var all []string
		for _, item := range a.providerItems {
			item := item
			count := len(item.Proxies)
			if a.providerKind == "规则" {
				count = item.RuleCount
			}
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, item.Name).FontSize(13).Grow(1).SingleLine()
				ui.Text(c, fmt.Sprintf("%s · %d 项", item.VehicleType, count)).FontSize(13).TextColor(pal.textMuted)
				if strings.EqualFold(item.VehicleType, "http") {
					all = append(all, item.Name)
					update := actionBtn(c, "provider-update-"+item.Name, a.tr("更新"), pal)
					if a.busy.Get() {
						update.Disabled(true)
					}
					if update.Clicked() {
						load([]string{item.Name})
					}
				}
			})
		}
		if len(all) > 0 {
			allBtn := actionBtn(c, "provider-update-all", a.tr("更新全部在线项"), pal)
			if a.busy.Get() {
				allBtn.Disabled(true)
			}
			if allBtn.Clicked() {
				load(all)
			}
		}
	})
	_ = model.Provider{}
}
