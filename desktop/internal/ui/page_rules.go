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
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var ruleTabs = []navigationItem{{title: "路由规则", icon: "list"}, {title: "规则集", icon: "database"}}

type ruleRow struct {
	number                      int
	kind, content, target, stat string
	updated                     string
	count                       int
	hits, misses                uint64
	rule                        *controller.Rule
	enabled                     *Signal[bool]
	provider                    *model.Provider
}

func (a *workspace) rulesPage(pal *palette, tab int, selected *ui.Signal[*ruleRow]) {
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
			inspectController(a, pal, func(ctx context.Context, c *controller.Client) ([]*ruleRow, error) {
				rules, err := c.Rules(ctx)
				if err != nil {
					return nil, err
				}
				rows := make([]*ruleRow, len(rules))
				for i := range rules {
					r := &rules[i]
					row := &ruleRow{number: i + 1, kind: r.Type, content: r.Payload, target: r.Proxy, rule: r, count: r.Size}
					if row.content == "" {
						row.content = r.Type
					}
					if extra := r.Extra; extra != nil {
						row.hits, row.misses = extra.HitCount, extra.MissCount
						row.stat = strconv.FormatUint(extra.HitCount, 10) + " / " + strconv.FormatUint(extra.MissCount, 10)
					}
					rows[i] = row
				}
				return rows, nil
			}, func(rows []*ruleRow) { a.ruleTable(pal, rows, false, selected) })
			return
		}
		inspectController(a, pal, func(ctx context.Context, c *controller.Client) ([]*ruleRow, error) {
			list, err := c.Providers(ctx, providers.Rules)
			if err != nil {
				return nil, err
			}
			rows := make([]*ruleRow, len(list))
			for i := range list {
				p := &list[i]
				rows[i] = &ruleRow{number: i + 1, kind: p.Behavior, content: p.Name, target: a.vehicleLabel(p.VehicleType), count: p.RuleCount, updated: displayTime(p.UpdatedAt), provider: p}
			}
			return rows, nil
		}, func(rows []*ruleRow) { a.ruleTable(pal, rows, true, selected) })
	})
}

type ruleColumn int

const (
	ruleNumber ruleColumn = iota
	ruleKind
	ruleContent
	ruleTarget
	ruleCount
	ruleHits
	ruleUpdated
)

type ruleField struct {
	column           ruleColumn
	label            string
	weight, minWidth float32
}

func (f ruleField) numeric() bool {
	return f.column == ruleNumber || f.column == ruleCount || f.column == ruleHits
}
func (f ruleField) width() s.Attr {
	if f.column == ruleNumber {
		return s.Of(s.Width(max(66, fontPx(62)+10)), s.NoShrink(true))
	}
	return s.Of(s.Basis(0), s.Grow(f.weight))
}

func (row *ruleRow) value(column ruleColumn) string {
	switch column {
	case ruleNumber:
		return strconv.Itoa(row.number)
	case ruleKind:
		return row.kind
	case ruleContent:
		return row.content
	case ruleTarget:
		return row.target
	case ruleHits:
		return row.stat
	case ruleUpdated:
		return row.updated
	case ruleCount:
		if row.count > 0 || row.provider != nil {
			return strconv.Itoa(row.count)
		}
	}
	return ""
}

type ruleOrder struct {
	column ruleColumn
	desc   bool
}

func (order ruleOrder) compare(left, right *ruleRow) int {
	if order.desc {
		left, right = right, left
	}
	switch order.column {
	case ruleNumber:
		return cmp.Compare(left.number, right.number)
	case ruleCount:
		return cmp.Compare(left.count, right.count)
	case ruleHits:
		return cmp.Or(cmp.Compare(left.hits, right.hits), cmp.Compare(left.misses, right.misses))
	}
	return strings.Compare(left.value(order.column), right.value(order.column))
}

func (a *workspace) ruleTable(pal *palette, all []*ruleRow, sets bool, selected *ui.Signal[*ruleRow]) {
	// The lower pane lives outside the page, but its selection belongs to this snapshot.
	ui.OnCleanup(func() { selected.Set(nil) })
	order, scrollKey := a.ruleOrder, "规则"
	if sets {
		order, scrollKey = a.ruleSetOrder, "规则集"
	}
	rows := ui.NewMemoFunc(func() []*ruleRow {
		query := strings.TrimSpace(a.ruleQuery.Get())
		ordering := order.Get()
		if query == "" && ordering == (ruleOrder{}) {
			return all
		}
		filtered := make([]*ruleRow, 0)
		for _, row := range all {
			if query == "" || containsFold(row.kind+" "+row.content+" "+row.target, query) {
				filtered = append(filtered, row)
			}
		}
		if ordering != (ruleOrder{}) {
			slices.SortStableFunc(filtered, ordering.compare)
		}
		return filtered
	}, slices.Equal)
	scroll := a.scrolls.forPage(scrollKey)
	ui.Watch(a.ruleQuery.Get, func(_, _ string) {
		selected.Set(nil)
		scroll.ScrollTo(0, 0)
	})
	ui.Watch(order.Get, func(_, _ ruleOrder) { scroll.ScrollTo(0, 0) })
	fields := []ruleField{{ruleNumber, "#", 0, 0}}
	if sets {
		fields = append(fields,
			ruleField{ruleContent, "名称", 2.1, 0},
			ruleField{ruleCount, "规则数量", 1, 0},
			ruleField{ruleKind, "行为", 1, 400},
			ruleField{ruleTarget, "来源", 1, 520},
			ruleField{ruleUpdated, "更新时间", 1.8, 730},
		)
	} else {
		fields = append(fields,
			ruleField{ruleKind, "类型", 1.3, 420},
			ruleField{ruleContent, "内容", 2.35, 0},
			ruleField{ruleTarget, "策略", 1.35, 0},
		)
		if slices.ContainsFunc(all, func(r *ruleRow) bool { return r.count > 0 }) {
			fields = append(fields, ruleField{ruleCount, "规则数量", 1.05, 815})
		}
		if slices.ContainsFunc(all, func(r *ruleRow) bool { return r.rule.Extra != nil }) {
			fields = append(fields, ruleField{ruleHits, "命中 / 未命中", 1.45, 610})
		}
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		table := ui.Column().Key("rules-table").Style(s.Grow(1), s.Basis(0), s.MinHeight(0))
		size := table.Size()
		visible := ui.NewMemoFunc(func() []ruleField {
			width := size.Get().Width - 2*tableInset
			var cols []ruleField
			for _, field := range fields {
				if width >= fontPx(field.minWidth) {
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
						active := ordering.column == f.column
						a.sortButton(pal, f.label, f.numeric(), active, ordering.desc).Style(f.width()).OnClick(func() {
							desc := f.column == ruleCount || f.column == ruleHits || f.column == ruleUpdated
							if active {
								desc = !ordering.desc
							}
							order.Set(ruleOrder{f.column, desc})
						})
					}
				})
			})
			ui.Show(func() bool { return len(rows.Get()) != 0 }, func() {
				scrollViewport(scroll, func() ui.Element {
					list := ui.List(rows, func(row *ruleRow) *ruleRow { return row }, func(row *ruleRow, state ui.ListRow) {
						ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, 4), s.Align(s.Center), s.Radius(8), tableRowStyle(pal, state)).Children(func() {
							ui.Dynamic(func() { row.cells(pal, visible.Get(), height) })
						})
					})
					list.Select(selected).SelectionColor(s.Transparent).SelectionTextColor(pal.text).RowHeight(height).RowStyle(s.Padding(0, tableInset)).RowLabel(func(row *ruleRow) string { return row.content })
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

// Only materialized rows need a live binding between the list and the switch.
func (row *ruleRow) enabledSignal() *Signal[bool] {
	if row.enabled == nil {
		row.enabled = NewSignal(!row.rule.Extra.Disabled)
	}
	return row.enabled
}

func (row *ruleRow) cells(pal *palette, fields []ruleField, height float32) {
	disabled := row.rule != nil && row.rule.Extra != nil && !row.enabledSignal().Get()
	for _, f := range fields {
		text := row.value(f.column)
		if text == "" {
			text = "—"
		}
		fg, align := pal.text, s.Start
		if disabled || f.column == ruleNumber {
			fg = pal.textMuted
		}
		if f.numeric() {
			align = s.End
		}
		if f.column == ruleNumber && disabled {
			ui.Row().Style(f.width(), s.Padding(0, 8, 0, 5), s.Gap(3), s.Align(s.Center)).Children(func() {
				symbol("pause", 12).Style(s.NoShrink(true), s.TextColor(pal.textMuted))
				ui.Text(text).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(13)), s.TextColor(fg), s.TextAlign(align), s.SingleLine(true), s.Ellipsis("…"), s.FontFeatures("tnum")).TooltipTruncated()
			})
			continue
		}
		ui.Text(text).Style(f.width(), s.MinWidth(0), s.Padding(0, 8), s.FontSize(fontPx(13)), s.TextColor(fg), s.TextAlign(align), s.SingleLine(true), s.Ellipsis("…"), s.FontFeatures("tnum")).TooltipTruncated()
	}
}

func (a *workspace) rulePanel(pal *palette, selected *ui.Signal[*ruleRow]) {
	closePanel := func() { selected.Set(nil) }
	ui.Show(func() bool { return selected.Get() != nil }, func() {
		title := "规则详情"
		if selected.Peek().provider != nil {
			title = "规则集详情"
		}
		a.detailPane(pal, "rule", title, 56+fontPx(96), closePanel, func() {
			ui.DynamicOn(selected.Get, func(row *ruleRow) {
				if row == nil {
					return
				}
				a.detailHeader(pal, title, closePanel, func() {
					ui.Text("#"+strconv.Itoa(row.number)).Style(s.NoShrink(true), s.FontSize(fontPx(12)), s.FontFeatures("tnum"), s.TextColor(pal.textMuted))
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

func (a *workspace) ruleDetails(pal *palette, row *ruleRow) {
	var metrics func()
	if row.provider != nil {
		metrics = func() { a.detailMetric(pal, "规则数量", row.value(ruleCount), row.updated, "更新时间") }
	} else if extra := row.rule.Extra; extra != nil {
		metrics = func() {
			a.detailMetric(pal, "命中次数", strconv.FormatUint(row.hits, 10), displayTime(extra.HitAt), "最近命中")
			metricDivider(pal)
			a.detailMetric(pal, "未命中次数", strconv.FormatUint(row.misses, 10), displayTime(extra.MissAt), "最近未命中")
		}
	}
	detailSummary(pal, func() { detailHeading(pal, row.content) }, func() {
		if p := row.provider; p != nil {
			a.detail(pal, "行为", p.Behavior)
			a.detail(pal, "来源", a.vehicleLabel(p.VehicleType))
			a.detail(pal, "格式", p.Format)
			return
		}
		r := row.rule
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
		a.detail(pal, "规则数量", row.value(ruleCount))
	}, metrics)
}

func (a *workspace) ruleAction(pal *palette, row *ruleRow) {
	if p := row.provider; p != nil {
		if strings.EqualFold(p.VehicleType, "http") {
			actionBtn("update-rule-provider", a.tr("更新"), pal).Disabled(a.blocked(providerTask | snapshotTask)).OnClick(func() { a.refreshProviders([]providerTarget{{providers.Rules, p.Name}}) })
		}
		return
	}
	r := row.rule
	if r.Extra == nil || r.Index == nil || *r.Index < 0 {
		return
	}
	label := a.tr("启用规则")
	ui.Text(label).Style(s.NoShrink(true), s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
	enabled := row.enabledSignal()
	delete(a.switches, "toggle-rule")
	sw := a.switchSignal("toggle-rule", enabled, label, func(on bool) {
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
			return func() { enabled.Set(on) }, nil
		})
	})
	sw.Disabled(a.blocked(ruleTask))
	ui.Watch(enabled.Get, func(_, _ bool) { sw.Repaint() })
}
