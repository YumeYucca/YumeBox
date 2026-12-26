// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package ui

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
)

type providerTarget struct{ kind, name string }

type providerList struct {
	items                      []model.Provider
	proxiesFailed, rulesFailed bool
}

func (a *workspace) refreshProviders(targets []providerTarget) {
	client := a.client
	if client == nil {
		a.problem.Set("请先启动内核、预览节点或连接远程控制器")
		return
	}
	prev := a.providerItems.Peek()
	updated := map[string][]string{}
	for _, target := range targets {
		updated[target.kind] = append(updated[target.kind], target.name)
	}
	scope := providerTask
	if len(targets) > 0 {
		scope |= snapshotTask
	}
	a.run(scope, "刷新资源", func(ctx context.Context) (completion, error) {
		done, total := 0, len(targets)
		// nil means providers have not been read for this controller yet.
		list := providerList{items: []model.Provider{}}
		var errs error
		for _, kind := range []string{providers.Proxies, providers.Rules} {
			names := updated[kind]
			base := done
			part, err := a.providersSvc.Update(ctx, client, kind, names, func(cur, _ int) {
				a.update(func() {
					if ctx.Err() == nil {
						a.progress(ctx, fmt.Sprintf("%s · %d / %d", a.tr("更新"), base+cur, total))
					}
				})
			})
			// An update can fail even though the subsequent listing succeeded.
			if kind == providers.Proxies {
				list.proxiesFailed = part == nil
			} else {
				list.rulesFailed = part == nil
			}
			if a.browser != nil && part == nil {
				for _, item := range prev.items {
					if item.Kind == kind {
						list.items = append(list.items, item)
					}
				}
			}
			list.items = append(list.items, part...)
			errs = errors.Join(errs, err)
			done += len(names)
			if ctx.Err() != nil {
				return nil, errors.Join(errs, ctx.Err())
			}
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
				a.providerItems.Set(list)
				if len(updated[providers.Rules]) > 0 {
					a.refreshInspection()
				}
			}
		}, errors.Join(errs, readErr)
	})
}

func sameProviderRows(a, b providerList) bool {
	if (a.items == nil) != (b.items == nil) || a.proxiesFailed != b.proxiesFailed || a.rulesFailed != b.rulesFailed {
		return false
	}
	return slices.EqualFunc(a.items, b.items, func(x, y model.Provider) bool {
		return x.Name == y.Name && x.Kind == y.Kind && x.VehicleType == y.VehicleType &&
			x.Behavior == y.Behavior && x.Format == y.Format && x.UpdatedAt == y.UpdatedAt &&
			x.RuleCount == y.RuleCount && len(x.Proxies) == len(y.Proxies)
	})
}

func providerUpdateTarget(item model.Provider) (providerTarget, bool) {
	return providerTarget{kind: item.Kind, name: item.Name}, panel.Updatable(item)
}

func (a *workspace) providerGroups(pal *palette, list providerList) []resourceGroup {
	proxies := resourceGroup{key: "proxies", title: a.tr("代理集合"), countLabel: a.tr("节点数量"), failed: list.proxiesFailed}
	rules := resourceGroup{key: "rules", title: a.tr("规则集合"), countLabel: a.tr("规则数量"), failed: list.rulesFailed}
	st := a.panelStyle(pal)
	for _, item := range list.items {
		group := &proxies
		if item.Kind == providers.Rules {
			group = &rules
		}
		entry := resourceEntry{scope: providerTask | snapshotTask, Resource: panel.ProviderResource(st, item)}
		if target, ok := providerUpdateTarget(item); ok && !group.failed {
			entry.update = func() { a.refreshProviders([]providerTarget{target}) }
		}
		group.entries = append(group.entries, entry)
	}
	return slices.DeleteFunc([]resourceGroup{proxies, rules}, func(group resourceGroup) bool {
		return len(group.entries) == 0 && !group.failed
	})
}
