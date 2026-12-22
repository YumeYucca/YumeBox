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

type providerTarget struct{ kind, name string }

func (a *workspace) refreshProviders(targets []providerTarget) {
	client := a.client
	if client == nil {
		a.problem.Set("请先启动内核、预览节点或连接远程控制器")
		return
	}
	updated := map[string][]string{}
	for _, target := range targets {
		updated[target.kind] = append(updated[target.kind], target.name)
	}
	a.run("读取 Provider", func(ctx context.Context) (completion, error) {
		done, total := 0, len(targets)
		var list []model.Provider
		var errs error
		for _, kind := range []string{providers.Proxies, providers.Rules} {
			names := updated[kind]
			base := done
			part, err := a.providersSvc.Update(ctx, client, kind, names, func(cur, _ int) {
				a.update(func() {
					if ctx.Err() == nil {
						a.task.Set(fmt.Sprintf("更新 Provider · %d / %d", base+cur, total))
					}
				})
			})
			if part != nil {
				list = append(list, part...)
			}
			errs = errors.Join(errs, err)
			done += len(names)
			if ctx.Err() != nil {
				return nil, errors.Join(errs, ctx.Err())
			}
		}
		if len(list) == 0 && errs != nil {
			return nil, errs
		}
		var snap *proxy.Snapshot
		var readErr error
		if len(targets) > 0 {
			snap, readErr = client.Read(ctx)
		}
		return func() {
			if client == a.client {
				if snap != nil {
					a.publish(snap)
				}
				a.providerItems = list
				if len(updated[providers.Rules]) > 0 {
					a.refreshInspection()
				}
			}
		}, errors.Join(errs, readErr)
	})
}

func (a *workspace) providerCard(pal *palette) {
	if len(a.providerItems) == 0 {
		return
	}
	workspaceCard(pal).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			workspaceTitle(pal, a.tr("外部资源")).Style(s.Grow(1))
			read := primaryBtn("provider-read", a.tr("刷新"), pal).Disabled(a.busy.Get())
			read.OnClick(func() { a.refreshProviders(nil) })
		})
		workspaceRule(pal)
		var all []providerTarget
		ui.Column().Children(func() {
			withGroupRows(func() {
				for _, item := range a.providerItems {
					item := item
					count := len(item.Proxies)
					if item.Kind == providers.Rules {
						count = item.RuleCount
					}
					var update func()
					target := providerTarget{kind: item.Kind, name: item.Name}
					if strings.EqualFold(item.VehicleType, "http") {
						all = append(all, target)
						update = func() {
							b := actionBtn("provider-update-"+item.Kind+"-"+item.Name, a.tr("更新"), pal).Disabled(a.busy.Get())
							b.OnClick(func() { a.refreshProviders([]providerTarget{target}) })
						}
					}
					kindLabel := a.tr("代理")
					if item.Kind == providers.Rules {
						kindLabel = a.tr("规则")
					}
					groupedRow(pal, "provider-"+item.Kind+"-"+item.Name, func() {
						ui.Text(item.Name).Style(s.FontSize(fontPx(15)), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…")).Tooltip(item.Name)
						ui.Text(fmt.Sprintf("%s · %s · %d", kindLabel, item.VehicleType, count)).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.FontFeatures("tnum"))
					}, update)
				}
			})
		})
		if len(all) > 0 {
			ui.Row().Children(func() {
				b := actionBtn("provider-update-all", a.tr("更新全部在线项"), pal).Disabled(a.busy.Get())
				b.OnClick(func() { a.refreshProviders(all) })
			})
		}
	})
}
