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

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) providerCard(pal *palette) {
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
	sectionCard(pal, ui.Column()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text("Provider").Style(s.FontSize(fontPx(17)), s.FontWeight(700), s.Grow(1))
			popup("provider-kind", &a.providerKind, []string{"代理", "规则"}, a.tr, 110, pal)
			read := actionBtn("provider-read", a.tr("读取列表"), pal).Disabled(a.busy)
			read.OnClick(func() {
				load(nil)
			})
		})
		if !a.providerLoaded || a.providerItems == nil {
			return
		}
		if len(a.providerItems) == 0 {
			a.emptyState(pal, pal.chip, "providers-empty", emptySceneInbox, a.tr("当前没有此类 Provider"), "", nil)
			return
		}
		var all []string
		for _, item := range a.providerItems {
			item := item
			count := len(item.Proxies)
			if a.providerKind == "规则" {
				count = item.RuleCount
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(item.Name).Style(s.FontSize(fontPx(13)), s.Grow(1), s.SingleLine(true))
				ui.Textf("%s · %d 项", item.VehicleType, count).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
				if strings.EqualFold(item.VehicleType, "http") {
					all = append(all, item.Name)
					update := actionBtn("provider-update-"+item.Name, a.tr("更新"), pal).Disabled(a.busy)
					update.OnClick(func() {
						load([]string{item.Name})
					})
				}
			})
		}
		if len(all) > 0 {
			allBtn := actionBtn("provider-update-all", a.tr("更新全部在线项"), pal).Disabled(a.busy)
			allBtn.OnClick(func() {
				load(all)
			})
		}
	})
	_ = model.Provider{}
}
