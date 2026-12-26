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

package pages

import (
	"context"
	"maps"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type providerState struct {
	Items          []model.Provider
	Loading, Stale bool
	Err            string
}

var providerKinds = [...]string{providers.Proxies, providers.Rules}

func (a *session) cancelProviderRead(kind string) {
	if cancel := a.providerReads[kind]; cancel != nil {
		cancel()
		delete(a.providerReads, kind)
	}
}

func (a *session) loadProviders(ctx context.Context, kind string) {
	if ctx.Err() != nil || a.providerWrites[kind] {
		return
	}
	a.cancelProviderRead(kind)
	ctx, cancel := context.WithCancel(ctx)
	a.providerReads[kind] = cancel
	states := maps.Clone(a.providerItems.Peek())
	state := states[kind]
	state.Loading = true
	states[kind] = state
	a.providerItems.Set(states)

	var items []model.Provider
	a.run(ctx, func(ctx context.Context) error {
		var err error
		items, err = providers.New().Update(ctx, a.client, kind, nil, nil)
		return err
	}, func(err error) {
		a.cancelProviderRead(kind)
		states := maps.Clone(a.providerItems.Peek())
		states[kind] = providerResult(states[kind], items, err, "读取失败")
		a.providerItems.Set(states)
	})
}

func providerResult(previous providerState, items []model.Provider, err error, action string) providerState {
	state := providerState{Items: items, Stale: items == nil}
	if items == nil {
		state.Items = previous.Items
	}
	if err != nil {
		state.Err = action + " · " + err.Error()
	}
	return state
}

func (a *session) updateProviders(targets map[string][]string) {
	if a.busy.Peek() || a.ctx.Err() != nil {
		return
	}
	states := a.providerItems.Peek()
	any := false
	for _, kind := range providerKinds {
		if names := targets[kind]; len(names) > 0 {
			if !providerTargetsValid(states[kind], names) {
				return
			}
			any = true
		}
	}
	if !any {
		return
	}
	for _, kind := range providerKinds {
		if len(targets[kind]) > 0 {
			a.cancelProviderRead(kind)
			a.providerWrites[kind] = true
		}
	}

	var results [len(providerKinds)]struct {
		items []model.Provider
		err   error
	}
	var snapshot *proxy.Snapshot
	a.write(func(ctx context.Context) error {
		svc := providers.New()
		for i, kind := range providerKinds {
			if names := targets[kind]; len(names) > 0 {
				results[i].items, results[i].err = svc.Update(ctx, a.client, kind, names, nil)
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		var err error
		snapshot, err = a.client.Read(ctx)
		return err
	}, func(err error) {
		states := maps.Clone(a.providerItems.Peek())
		for i, kind := range providerKinds {
			if len(targets[kind]) > 0 {
				delete(a.providerWrites, kind)
				res := results[i]
				states[kind] = providerResult(states[kind], res.items, res.err, "更新失败")
			}
		}
		a.providerItems.Set(states)
		if err != nil {
			a.err.Set(err.Error())
		} else {
			a.data.Set(snapshot)
		}
		if len(targets[providers.Rules]) > 0 {
			a.inspectionRev.Update(func(rev uint64) uint64 { return rev + 1 })
		}
	})
}

func providerTargetsValid(state providerState, names []string) bool {
	if state.Stale || state.Items == nil {
		return false
	}
	missing := make(map[string]struct{}, len(names))
	for _, name := range names {
		missing[name] = struct{}{}
	}
	if len(missing) != len(names) {
		return false
	}
	for _, item := range state.Items {
		if panel.Updatable(item) {
			delete(missing, item.Name)
		}
	}
	return len(missing) == 0
}

func allProviderTargets(states map[string]providerState) map[string][]string {
	for _, kind := range providerKinds {
		state := states[kind]
		if state.Items == nil || state.Stale || state.Loading {
			return nil
		}
	}
	var targets map[string][]string
	for _, kind := range providerKinds {
		for _, item := range states[kind].Items {
			if panel.Updatable(item) {
				if targets == nil {
					targets = make(map[string][]string, len(providerKinds))
				}
				targets[kind] = append(targets[kind], item.Name)
			}
		}
	}
	return targets
}

func providerCategory(kind string) string {
	if kind == providers.Rules {
		return "规则集合"
	}
	return "代理集合"
}

type providerResourceRow struct {
	item      panel.Resource
	kind      string
	updatable bool
}

func (a *session) resourcesPage() {
	ctx := a.pageContext()
	for _, kind := range providerKinds {
		a.loadProviders(ctx, kind)
	}
	query := ui.NewSignal("")
	all := ui.NewMemoFunc(func() map[string][]string { return allProviderTargets(a.providerItems.Get()) }, nil)
	rows := ui.NewMemoFunc(func() []providerResourceRow {
		term := strings.ToLower(strings.TrimSpace(query.Get()))
		states := a.providerItems.Get()
		var rows []providerResourceRow
		for _, kind := range providerKinds {
			category := providerCategory(kind)
			all := strings.Contains(strings.ToLower(category), term)
			for _, item := range states[kind].Items {
				resource := panel.ProviderResource(browserStyle, item)
				if all || providerResourceMatches(resource, term) {
					rows = append(rows, providerResourceRow{resource, kind, panel.Updatable(item)})
				}
			}
		}
		return rows
	}, nil)

	ui.Column().Style(body, s.Gap(8)).Children(func() {
		ui.Row().Style(row, s.NoShrink(true)).Children(func() {
			ui.TextInput(query).Label("搜索资源").Placeholder("搜索资源").Style(s.Grow(1), s.MinWidth(120), s.Height(38))
			ui.Button("更新全部在线集合").Disabled(func() bool { return a.busy.Get() || all.Get() == nil }).OnClick(func() {
				a.updateProviders(all.Peek())
			})
		})
		for _, kind := range providerKinds {
			a.providerStatus(ctx, kind)
		}
		ui.Show(func() bool {
			states := a.providerItems.Get()
			return strings.TrimSpace(query.Get()) != "" && len(rows.Get()) == 0 &&
				(len(states[providers.Proxies].Items) > 0 || len(states[providers.Rules].Items) > 0)
		}, func() { ui.Text("没有匹配的资源").Style(muted) })
		wide := func() bool { return contentWidth()-8 >= 750 }
		list := ui.List(rows, func(r providerResourceRow) string { return r.item.Key }, func(r providerResourceRow, _ ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 4),
				s.Height(func() float32 {
					if wide() {
						return 42
					}
					return 54
				}), s.Background(s.Palette.Surface), s.Radius(8)).Children(func() {
				ui.DynamicOn(wide, func(w bool) { panel.ResourceCells(browserStyle, r.item, providerCategory(r.kind), w) })
				if r.updatable {
					ui.Button("更新").Label("更新 · "+providerCategory(r.kind)+" · "+r.item.Name).
						Style(s.Width(60), s.NoShrink(true)).Disabled(func() bool {
						state := a.providerItems.Get()[r.kind]
						return a.busy.Get() || state.Stale || state.Loading
					}).OnClick(func() { a.updateProviders(map[string][]string{r.kind: {r.item.Name}}) })
				} else {
					ui.Box().Style(s.Width(60), s.NoShrink(true))
				}
			})
		})
		list.Style(body, s.Gap(4)).KeepOffset(true).EstimatedRowHeight(54)
		ui.Watch(query.Get, func(_, _ string) { list.ScrollTo(0, s.Start) })
	})
}

func (a *session) providerStatus(ctx context.Context, kind string) {
	ui.Dynamic(func() {
		state := a.providerItems.Get()[kind]
		category := providerCategory(kind)
		switch {
		case state.Loading:
			ui.Text(category + " · 加载中…").Style(muted)
		case state.Err != "":
			message := category + " · " + state.Err
			if state.Stale && state.Items != nil {
				message += " · 列表已过期"
			}
			ui.Row().Style(row, s.NoShrink(true)).Children(func() {
				ui.Text(message).Style(s.Grow(1), s.MinWidth(0), s.TextColor(s.Palette.Danger))
				if state.Stale {
					ui.Button("重试").Label("重试 · " + category).Disabled(a.busy).OnClick(func() { a.loadProviders(ctx, kind) })
				}
			})
		case state.Items != nil && len(state.Items) == 0:
			ui.Text("暂无" + category).Style(muted)
		}
	})
}

func providerResourceMatches(item panel.Resource, term string) bool {
	for _, text := range [...]string{item.Name, item.Vehicle, item.Detail, item.Value, item.Note} {
		if strings.Contains(strings.ToLower(text), term) {
			return true
		}
	}
	return false
}
