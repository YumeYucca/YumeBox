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
	"errors"
	"slices"
	"strconv"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *session) rulesPage() {
	kind := ui.NewSignal(0)
	tabs := ui.TabsBase(kind)
	tabs.List.Label("规则类别").Style(row, s.NoShrink(true)).Children(func() {
		for _, label := range [...]string{"路由规则", "规则集"} {
			tabs.Tab().Label(label).Style(s.Height(34), s.Padding(0, 12), s.Align(s.Center), s.Radius(8), s.Background(s.Palette.Surface),
				s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).Children(func() { ui.Text(label) })
		}
	})
	ui.TabPanels(kind, a.routingRules, a.ruleSets).Style(body, s.Gap(8))
}

func (a *session) routingRules() {
	ctx := a.pageContext()
	rows := ui.NewSignalFunc([]*panel.RuleRow(nil), nil)
	loading := ui.NewSignal(false)
	readErr, writeErr := ui.NewSignal(""), ui.NewSignal("")
	var cancelRead context.CancelFunc
	reload := func() {
		if cancelRead != nil {
			cancelRead()
		}
		req, cancel := context.WithCancel(ctx)
		cancelRead = cancel
		loading.Set(true)
		readErr.Set("")
		var rules []controller.Rule
		a.run(req, func(ctx context.Context) error {
			var err error
			rules, err = a.client.Rules(ctx)
			return err
		}, func(err error) {
			cancel()
			cancelRead = nil
			loading.Set(false)
			if err != nil {
				readErr.Set(err.Error())
				return
			}
			rows.Set(panel.RuleRows(rules))
		})
	}
	ui.Watch(a.inspectionRev.Get, func(_, _ uint64) { reload() })
	ruleStatus(loading.Get, readErr.Get, reload)
	ui.Show(func() bool { return writeErr.Get() != "" }, func() { ui.Text(writeErr.Get).Style(muted) })

	browserRuleTable(rows, false, func(item *panel.RuleRow, clear func()) {
		rule := item.Rule
		if rule.Extra == nil || rule.Index == nil || *rule.Index < 0 {
			return
		}
		enabled := item.EnabledSignal()
		ui.Switch(enabled, "启用规则").Disabled(func() bool {
			return a.busy.Get() || loading.Get() || readErr.Get() != ""
		}).OnChange(func() {
			on := enabled.Peek()
			enabled.Set(!on) // Switch toggles first; wait for the controller's confirmation.
			writeErr.Set("")
			a.write(func(ctx context.Context) error { return a.client.SetRuleDisabled(ctx, *rule, !on) }, func(err error) {
				changed := errors.Is(err, controller.ErrRuleChanged)
				if ctx.Err() == nil {
					if err != nil {
						writeErr.Set(err.Error())
					}
					if changed {
						clear()
					} else if err == nil {
						enabled.Set(on)
					}
				}
				if err == nil || changed {
					a.inspectionRev.Update(func(rev uint64) uint64 { return rev + 1 })
				}
			})
		})
	})
}

func (a *session) ruleSets() {
	ctx := a.pageContext()
	reload := func() { a.loadProviders(ctx, providers.Rules) }
	reload()
	state := func() providerState { return a.providerItems.Get()[providers.Rules] }
	items := ui.NewMemoFunc(func() []model.Provider { return state().Items }, func(left, right []model.Provider) bool {
		return (left == nil) == (right == nil) && len(left) == len(right) && (len(left) == 0 || &left[0] == &right[0])
	})
	rows := ui.NewMemoFunc(func() []*panel.RuleRow {
		if list := items.Get(); list != nil {
			return panel.RuleSetRows(browserStyle, list)
		}
		return nil
	}, nil)
	ruleStatus(func() bool { return state().Loading }, func() string { return state().Err }, reload)
	ui.Show(func() bool {
		current := state()
		return current.Stale && current.Items != nil
	}, func() { ui.Text("规则集列表已过期").Style(muted) })
	browserRuleTable(rows, true, func(item *panel.RuleRow, _ func()) {
		if p := item.Provider; panel.Updatable(*p) {
			ui.Button("更新规则集").Disabled(func() bool {
				current := state()
				return a.busy.Get() || current.Loading || current.Stale
			}).OnClick(func() { a.updateProviders(map[string][]string{providers.Rules: {p.Name}}) })
		}
	})
}

func ruleStatus(loading func() bool, problem func() string, retry func()) {
	ui.Show(loading, func() { ui.Text("正在读取…").Style(muted) })
	ui.Show(func() bool { return problem() != "" }, func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(problem).Style(muted, s.Grow(1), s.MinWidth(0))
			ui.Button("重试").Disabled(loading).OnClick(retry)
		})
	})
}

func browserRuleTable(all ui.Reader[[]*panel.RuleRow], sets bool, action func(*panel.RuleRow, func())) {
	query := ui.NewSignal("")
	order := ui.NewSignal(panel.RuleOrder{})
	selected := ui.NewSignal[*panel.RuleRow](nil)
	scroll := ui.NewScrollState()
	clear := func() { selected.Set(nil) }
	ui.Watch(query.Get, func(_, _ string) { clear(); scroll.ScrollTo(0, 0) })
	ui.Watch(order.Get, func(_, _ panel.RuleOrder) { scroll.ScrollTo(0, 0) })
	ui.WatchFunc(all.Get, func(_, _ []*panel.RuleRow) { clear() }, slices.Equal)

	ui.TextInput(query).Label("搜索规则").Placeholder("搜索规则").Style(s.Width(s.Fill), s.NoShrink(true), s.Height(34))
	rows := ui.NewMemoFunc(func() []*panel.RuleRow { return panel.FilterRules(all.Get(), query.Get(), order.Get()) }, slices.Equal)
	fields := ui.NewMemoFunc(func() []panel.RuleField { return panel.RuleFields(all.Get(), sets) }, slices.Equal)
	visible := ui.NewMemoFunc(func() []panel.RuleField {
		width := contentWidth() - 8
		var cols []panel.RuleField
		for _, field := range fields.Get() {
			if width >= field.MinWidth {
				cols = append(cols, field)
			}
		}
		return cols
	}, slices.Equal)

	splitDetails(func() bool { return selected.Get() != nil }, func() {
		ui.Column().Style(body).Children(func() {
			ui.Dynamic(func() { browserRuleHeader(visible.Get(), order) })
			ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
				list := ui.List(rows, func(item *panel.RuleRow) *panel.RuleRow { return item }, func(item *panel.RuleRow, _ ui.ListRow) {
					ui.Row().Style(s.Width(s.Fill), s.Height(34), s.MinWidth(0), s.Align(s.Center)).Children(func() {
						ui.Dynamic(func() {
							item.Cells(browserStyle, visible.Get(), func() { ui.Text("停").Style(muted, s.NoShrink(true)) })
						})
					})
				})
				list.Style(body).Select(selected).SelectionColor(s.Palette.Accent.Alpha(.14)).SelectionTextColor(s.Palette.Text).
					RowHeight(34).RowStyle(s.Padding(0, 4)).RowLabel(func(item *panel.RuleRow) string { return item.Content })
				list.Element.TrackScroll(scroll)
			}, func() {
				ui.Dynamic(func() {
					if all.Get() == nil {
						return
					}
					message := "暂无规则"
					if sets {
						message = "暂无规则集"
					}
					if len(all.Get()) > 0 {
						message = "没有匹配的规则"
					}
					ui.Text(message).Style(muted)
				})
			})
		})
	}, func() {
		ui.DynamicOn(selected.Get, func(item *panel.RuleRow) {
			if item == nil {
				return
			}
			ui.Row().Style(row).Children(func() {
				ui.Button(func() string {
					if narrow() {
						return "返回"
					}
					return "关闭详情"
				}).OnClick(clear)
				ui.Text("#" + strconv.Itoa(item.Number)).Style(muted)
				action(item, clear)
			})
			ui.Text(item.Content).Style(heading, s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			browserRuleDetails(item, fields.Get())
		})
	})
}

func browserRuleHeader(fields []panel.RuleField, order *ui.Signal[panel.RuleOrder]) {
	ordering := order.Get()
	ui.Row().Style(s.Width(s.Fill), s.Height(34), s.NoShrink(true), s.Padding(0, 4)).Children(func() {
		for _, field := range fields {
			label, align := field.Label, s.Start
			if field.Numeric() {
				align = s.End
			}
			active := ordering.Column == field.Column
			if active {
				if ordering.Desc {
					label += " ↓"
				} else {
					label += " ↑"
				}
			}
			ui.ButtonBase().Label(field.Label).Style(field.Width(browserStyle), s.MinWidth(0), s.Padding(0, 8), s.Align(s.Center), s.Justify(align), s.Radius(6),
				s.Hover(s.Background(s.Palette.Surface))).OnClick(func() {
				desc := field.Column == panel.RuleCount || field.Column == panel.RuleHits || field.Column == panel.RuleUpdated
				if active {
					desc = !ordering.Desc
				}
				order.Set(panel.RuleOrder{Column: field.Column, Desc: desc})
			}).Children(func() {
				ui.Text(label).Style(muted, s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
		}
	})
}

func browserRuleDetails(item *panel.RuleRow, fields []panel.RuleField) {
	detail := func(label, value string) {
		if value != "" {
			ui.Text(label + "：" + value).Style(muted)
		}
	}
	for _, field := range fields {
		if field.Column != panel.RuleNumber && field.Column != panel.RuleContent {
			detail(field.Label, item.Value(field.Column))
		}
	}
	if p := item.Provider; p != nil {
		detail("格式", p.Format)
	} else if extra := item.Rule.Extra; extra != nil {
		detail("最近命中", panel.DisplayTime(extra.HitAt))
		detail("最近未命中", panel.DisplayTime(extra.MissAt))
	}
}
