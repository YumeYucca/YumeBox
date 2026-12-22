// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/features/providers"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"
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
	provider                    *model.Provider
}

func (a *workspace) rulesPage(pal *palette, tab int) {
	ui.Dynamic(func() {
		_ = a.inspectionRev.Get()
		if a.client == nil {
			a.emptyStateFill(pal, pal.card, "rules-offline", emptySceneOffline, a.tr("请先启动内核、预览节点或连接远程控制器"), "", nil)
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
			}, func(rows []*ruleRow) { a.ruleTable(pal, rows, false) })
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
				rows[i] = &ruleRow{number: i + 1, kind: p.Behavior, content: p.Name, target: p.VehicleType, count: p.RuleCount, updated: displayTime(p.UpdatedAt), provider: p}
			}
			return rows, nil
		}, func(rows []*ruleRow) { a.ruleTable(pal, rows, true) })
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
		return s.Of(s.Width(fontPx(62)), s.NoShrink(true))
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

func (a *workspace) ruleTable(pal *palette, all []*ruleRow, sets bool) {
	order := ui.NewSignal(ruleOrder{})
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
	selected := ui.NewSignal[*ruleRow](nil)
	scroll := ui.NewScrollState()
	ui.Watch(a.ruleQuery.Get, func(_, _ string) {
		selected.Set(nil)
		scroll.ScrollTo(0, 0)
	})
	ui.Watch(order.Get, func(_, _ ruleOrder) { scroll.ScrollTo(0, 0) })
	title := "规则详情"
	fields := []ruleField{{ruleNumber, "#", 0, 0}}
	if sets {
		title = "规则集详情"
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
	a.withInspector(pal, title, func() bool { return selected.Get() != nil }, func() { selected.Set(nil) }, func() {
		table := ui.Column().Key("rules-table").Style(s.Grow(1), s.MinHeight(0))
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
					return list.Element.Key("rule-list")
				})
			})
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				a.emptyStateFill(pal, pal.card, "rules-empty", emptySceneSearch, a.tr("没有匹配的规则"), "", nil)
			})
		})
	}, func() {
		ui.Dynamic(func() {
			row := selected.Get()
			if row == nil {
				return
			}
			if r := row.rule; r != nil {
				a.ruleDetails(pal, r)
				return
			}
			p := row.provider
			a.detail(pal, "名称", p.Name)
			a.detail(pal, "规则数量", row.value(ruleCount))
			a.detail(pal, "行为", p.Behavior)
			a.detail(pal, "来源", p.VehicleType)
			a.detail(pal, "格式", p.Format)
			a.detail(pal, "更新时间", row.updated)
			if strings.EqualFold(p.VehicleType, "http") {
				actionBtn("update-rule-provider", a.tr("更新"), pal).Disabled(a.blocked(providerTask | snapshotTask)).OnClick(func() { a.refreshProviders([]providerTarget{{providers.Rules, p.Name}}) })
			}
		})
	})
}

func (row *ruleRow) cells(pal *palette, fields []ruleField, height float32) {
	disabled := row.rule != nil && row.rule.Extra != nil && row.rule.Extra.Disabled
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
			symbol("pause", 12).Style(s.Position(s.Absolute), s.Left(5), s.Top((height-12)/2), s.TextColor(pal.textMuted))
		}
		ui.Text(text).Style(f.width(), s.MinWidth(0), s.Padding(0, 8), s.FontSize(fontPx(13)), s.TextColor(fg), s.TextAlign(align), s.SingleLine(true), s.Ellipsis("…"), s.FontFeatures("tnum")).TooltipTruncated()
	}
}

func (a *workspace) ruleDetails(pal *palette, r *controller.Rule) {
	a.detail(pal, "类型", r.Type)
	a.detail(pal, "内容", r.Payload)
	a.detail(pal, "策略", r.Proxy)
	if snap := a.data.Get(); snap != nil {
		a.detail(pal, "当前节点", snap.Proxies[r.Proxy].Now)
	}
	if r.Size > 0 {
		a.detail(pal, "规则数量", strconv.Itoa(r.Size))
	}
	extra := r.Extra
	if extra == nil {
		return
	}
	a.detail(pal, "命中次数", strconv.FormatUint(extra.HitCount, 10))
	a.detail(pal, "最近命中", displayTime(extra.HitAt))
	a.detail(pal, "未命中次数", strconv.FormatUint(extra.MissCount, 10))
	a.detail(pal, "最近未命中", displayTime(extra.MissAt))
	if r.Index == nil {
		return
	}
	label := "禁用规则"
	if extra.Disabled {
		label = "启用规则"
	}
	actionBtn("toggle-rule", a.tr(label), pal).Disabled(a.blocked(ruleTask)).OnClick(func() {
		client := a.client
		if client == nil {
			return
		}
		a.run(ruleTask, label, func(ctx context.Context) (completion, error) {
			err := client.SetRuleDisabled(ctx, *r, !extra.Disabled)
			if err != nil && !errors.Is(err, controller.ErrRuleChanged) {
				return nil, err
			}
			// Reload stale rows without replaying a write against a new rule index.
			return func() {
				if a.client == client {
					a.refreshInspection()
				}
			}, err
		})
	})
}
