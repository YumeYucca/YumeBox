// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/features/providers"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/proxy"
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
	scope := providerTask
	if len(targets) > 0 {
		scope |= snapshotTask
	}
	a.run(scope, "刷新外部资源", func(ctx context.Context) (completion, error) {
		done, total := 0, len(targets)
		// nil means providers have not been read for this controller yet.
		list := []model.Provider{}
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
				a.providerItems.Set(list)
				if len(updated[providers.Rules]) > 0 {
					a.refreshInspection()
				}
			}
		}, errors.Join(errs, readErr)
	})
}

func sameProviderRows(a, b []model.Provider) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	return slices.EqualFunc(a, b, func(x, y model.Provider) bool {
		return x.Name == y.Name && x.Kind == y.Kind && x.VehicleType == y.VehicleType &&
			x.Behavior == y.Behavior && x.UpdatedAt == y.UpdatedAt &&
			x.RuleCount == y.RuleCount && len(x.Proxies) == len(y.Proxies)
	})
}

func providerUpdateTarget(item model.Provider) (providerTarget, bool) {
	return providerTarget{kind: item.Kind, name: item.Name}, strings.EqualFold(item.VehicleType, "http")
}

func (a *workspace) providerGroups(items []model.Provider) []resourceGroup {
	proxies := resourceGroup{icon: "server", title: a.tr("代理集合")}
	rules := resourceGroup{icon: "list", title: a.tr("规则集合")}
	for _, item := range items {
		group, count := &proxies, len(item.Proxies)
		detail := item.VehicleType
		if item.Kind == providers.Rules {
			group, count = &rules, item.RuleCount
			if item.Behavior != "" {
				detail += " · " + item.Behavior
			}
		}
		if updated := displayTime(item.UpdatedAt); updated != "" {
			detail += " · " + updated
		}
		entry := resourceEntry{
			scope: providerTask | snapshotTask, key: "provider-" + item.Kind + "-" + item.Name, name: item.Name,
			badge: strconv.Itoa(count), detail: detail,
		}
		if target, ok := providerUpdateTarget(item); ok {
			entry.update = func() { a.refreshProviders([]providerTarget{target}) }
		}
		group.entries = append(group.entries, entry)
	}
	return []resourceGroup{proxies, rules}
}
