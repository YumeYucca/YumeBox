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
	"slices"
	"strconv"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var ruleTabs = []navigationItem{{title: "路由规则", icon: "list"}, {title: "规则集", icon: "database"}}

func (a *workspace) rulesPage(pal *palette, tab int, selected *ui.Signal[*panel.RuleRow]) {
	ui.Dynamic(func() {
		_ = a.inspectionRev.Get()
		if a.client == nil {
			title, detail := a.tr("请先启动内核、预览节点或连接远程控制器"), ""
			var action func() ui.Element
			switch {
			case a.remote.Get():
				title, detail = a.tr("未连接"), a.tr(a.controllerError.Get())
				action = func() ui.Element {
					return actionBtn("rules-controller", a.tr("控制器"), pal).OnClick(func() { a.openSettings("controller") })
				}
			case a.library.Get().Active != "":
				action = func() ui.Element {
					return primaryBtn("rules-start", a.tr("启动"), pal).Disabled(a.blocked(runtimeChange)).OnClick(a.start)
				}
			}
			a.emptyStateFill(pal, pal.card, "rules-offline", emptySceneOffline, title, detail, action)
			return
		}
		if tab == 0 {
			inspectController(a, pal, func(ctx context.Context, c *controller.Client) ([]*panel.RuleRow, error) {
				rules, err := c.Rules(ctx)
				if err != nil {
					return nil, err
				}
				return panel.RuleRows(rules), nil
			}, func(rows []*panel.RuleRow) { a.ruleTable(pal, rows, false, selected) })
			return
		}
		inspectController(a, pal, func(ctx context.Context, c *controller.Client) ([]*panel.RuleRow, error) {
			list, err := c.Providers(ctx, providers.Rules)
			if err != nil {
				return nil, err
			}
			return panel.RuleSetRows(a.panelStyle(pal), list), nil
		}, func(rows []*panel.RuleRow) { a.ruleTable(pal, rows, true, selected) })
	})
}

func (a *workspace) ruleTable(pal *palette, all []*panel.RuleRow, sets bool, selected *ui.Signal[*panel.RuleRow]) {
	st := a.panelStyle(pal)
	// The lower pane lives outside the page, but its selection belongs to this snapshot.
	ui.OnCleanup(func() { selected.Set(nil) })
	order, scrollKey := a.ruleOrder, "规则"
	if sets {
		order, scrollKey = a.ruleSetOrder, "规则集"
	}
	rows := ui.NewMemoFunc(func() []*panel.RuleRow {
		return panel.FilterRules(all, a.ruleQuery.Get(), order.Get())
	}, slices.Equal)
	scroll := a.scrolls.forPage(scrollKey)
	ui.Watch(a.ruleQuery.Get, func(_, _ string) {
		selected.Set(nil)
		scroll.ScrollTo(0, 0)
	})
	ui.Watch(order.Get, func(_, _ panel.RuleOrder) { scroll.ScrollTo(0, 0) })
	fields := panel.RuleFields(all, sets)
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		table := ui.Column().Key("rules-table").Style(s.Grow(1), s.Basis(0), s.MinHeight(0))
		size := table.Size()
		visible := ui.NewMemoFunc(func() []panel.RuleField {
			width := size.Get().Width - 2*tableInset
			var cols []panel.RuleField
			for _, field := range fields {
				if width >= st.Px(field.MinWidth) {
					cols = append(cols, field)
				}
			}
			return cols
		}, slices.Equal)
		height := max(33, fontPx(28))
		table.Children(func() {
			ui.Dynamic(func() {
				ordering := order.Get()
				ui.Row().Style(s.Height(height), s.NoShrink(true), s.Padding(0, tableInset+4), s.Align(s.Center)).Children(func() {
					for _, f := range visible.Get() {
						active := ordering.Column == f.Column
						a.sortButton(pal, f.Label, f.Numeric(), active, ordering.Desc).Style(f.Width(st)).OnClick(func() {
							desc := f.Column == panel.RuleCount || f.Column == panel.RuleHits || f.Column == panel.RuleUpdated
							if active {
								desc = !ordering.Desc
							}
							order.Set(panel.RuleOrder{Column: f.Column, Desc: desc})
						})
					}
				})
			})
			ui.Show(func() bool { return len(rows.Get()) != 0 }, func() {
				scrollViewport(scroll, func() ui.Element {
					list := ui.List(rows, func(row *panel.RuleRow) *panel.RuleRow { return row }, func(row *panel.RuleRow, state ui.ListRow) {
						ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, 4), s.Align(s.Center), s.Radius(8), tableRowStyle(pal, state)).Children(func() {
							ui.Dynamic(func() {
								row.Cells(st, visible.Get(), func() {
									symbol("pause", 12).Style(s.NoShrink(true), s.TextColor(st.Muted))
								})
							})
						})
					})
					list.Select(selected).SelectionColor(s.Transparent).SelectionTextColor(pal.text).RowHeight(height).RowStyle(s.Padding(0, tableInset)).RowLabel(func(row *panel.RuleRow) string { return row.Content })
					keepSelectionVisible(list, rows, selected, scroll, height)
					return list.Element.Key("rule-list")
				})
			})
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				a.emptyStateFill(pal, pal.card, "rules-empty", emptySceneSearch, a.tr("没有匹配的规则"), "", nil)
			})
		})
	})
}

func (a *workspace) rulePanel(pal *palette, selected *ui.Signal[*panel.RuleRow]) {
	closePanel := func() { selected.Set(nil) }
	ui.Show(func() bool { return selected.Get() != nil }, func() {
		title := "规则详情"
		if selected.Peek().Provider != nil {
			title = "规则集详情"
		}
		a.detailPane(pal, "rule", title, 56+fontPx(96), closePanel, func() {
			ui.DynamicOn(selected.Get, func(row *panel.RuleRow) {
				if row == nil {
					return
				}
				a.detailHeader(pal, title, closePanel, func() {
					ui.Text("#"+strconv.Itoa(row.Number)).Style(s.NoShrink(true), s.FontSize(fontPx(12)), s.FontFeatures("tnum"), s.TextColor(pal.textMuted))
				}, func() {
					a.ruleAction(pal, row)
				})
				pageScrollView("rule-details", ui.NewScrollState(), func() {
					a.ruleDetails(pal, row)
				})
			})
		})
	})
}

func (a *workspace) ruleDetails(pal *palette, row *panel.RuleRow) {
	var metrics func()
	if row.Provider != nil {
		metrics = func() { a.detailMetric(pal, "规则数量", row.Value(panel.RuleCount), row.Updated, "更新时间") }
	} else if extra := row.Rule.Extra; extra != nil {
		metrics = func() {
			a.detailMetric(pal, "命中次数", strconv.FormatUint(row.Hits, 10), panel.DisplayTime(extra.HitAt), "最近命中")
			metricDivider(pal)
			a.detailMetric(pal, "未命中次数", strconv.FormatUint(row.Misses, 10), panel.DisplayTime(extra.MissAt), "最近未命中")
		}
	}
	detailSummary(pal, func() { detailHeading(pal, row.Content) }, func() {
		if p := row.Provider; p != nil {
			a.detail(pal, "行为", p.Behavior)
			a.detail(pal, "来源", row.Target)
			a.detail(pal, "格式", p.Format)
			return
		}
		r := row.Rule
		if r.Payload != "" {
			a.detail(pal, "类型", r.Type)
		}
		a.detail(pal, "策略", r.Proxy)
		ui.DynamicOn(func() string {
			if snap := a.data.Get(); snap != nil {
				return snap.Proxies[r.Proxy].Now
			}
			return ""
		}, func(node string) { a.detail(pal, "当前节点", node) })
		a.detail(pal, "规则数量", row.Value(panel.RuleCount))
	}, metrics)
}

func (a *workspace) ruleAction(pal *palette, row *panel.RuleRow) {
	if p := row.Provider; p != nil {
		if panel.Updatable(*p) {
			actionBtn("update-rule-provider", a.tr("更新"), pal).Disabled(a.blocked(providerTask | snapshotTask)).OnClick(func() { a.refreshProviders([]providerTarget{{providers.Rules, p.Name}}) })
		}
		return
	}
	r := row.Rule
	if r.Extra == nil || r.Index == nil || *r.Index < 0 {
		return
	}
	label := a.tr("启用规则")
	ui.Text(label).Style(s.NoShrink(true), s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
	enabled := row.EnabledSignal()
	delete(a.switches, "toggle-rule")
	sw := a.switchSignal("toggle-rule", enabled, label+" · "+row.Content, func(on bool) {
		// SwitchBase toggles first; publish only the controller-confirmed state.
		enabled.Set(!on)
		client := a.client
		if client == nil {
			return
		}
		action := "禁用规则"
		if on {
			action = "启用规则"
		}
		a.run(ruleTask, action, func(ctx context.Context) (completion, error) {
			err := client.SetRuleDisabled(ctx, *r, !on)
			if errors.Is(err, controller.ErrRuleChanged) {
				// Never replay a write against a different rule at the same index.
				return a.refreshInspection, err
			}
			if err != nil {
				return nil, err
			}
			return func() {
				enabled.Set(on)
				if a.browser != nil {
					a.refreshInspection()
				}
			}, nil
		})
	})
	sw.Disabled(a.blocked(ruleTask))
	ui.Watch(enabled.Get, func(_, _ bool) { sw.Repaint() })
}
