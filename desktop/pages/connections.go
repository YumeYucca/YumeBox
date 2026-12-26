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
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type connectionKey struct {
	id, start string
	ordinal   int
}

type connectionRow struct {
	key    connectionKey
	record *connection.Record
}

func connectionRows(records []connection.Record, closed bool, query string, order connection.Order) []connectionRow {
	view := connection.View(records, query, order)
	if len(view) == 0 {
		return nil
	}
	rows := make([]connectionRow, 0, len(view))
	if !closed {
		for _, c := range view {
			rows = append(rows, connectionRow{connectionKey{c.ID, c.Start, 1}, c})
		}
		return rows
	}
	// History is prepended on each poll. Count from the oldest end so keys
	// don't change when duplicates are inserted or a search or sort changes.
	ordinals := make(map[*connection.Record]int, len(records))
	counts := make(map[connectionKey]int, len(records))
	for i := len(records) - 1; i >= 0; i-- {
		c := &records[i]
		key := connectionKey{id: c.ID, start: c.Start}
		counts[key]++
		ordinals[c] = counts[key]
	}
	for _, c := range view {
		rows = append(rows, connectionRow{connectionKey{c.ID, c.Start, ordinals[c]}, c})
	}
	return rows
}

func (a *session) connectionsPage() {
	ctx := a.pageContext()
	kind := ui.NewSignal(0)
	query := ui.NewSignal("")
	order := ui.NewSignal(connection.Order{Column: connection.Download, Desc: true})
	focus := ui.NewSignal(connectionKey{})
	frozen := ui.NewSignal[*traffic.Metrics](nil)
	problem := ui.NewSignal("")
	scroll := ui.NewScrollState()
	records := ui.NewMemoFunc(func() []connection.Record {
		m := frozen.Get()
		if m == nil {
			m = a.metrics.Get()
		}
		if kind.Get() == 1 {
			return m.Closed
		}
		return m.Connections
	}, func(a, b []connection.Record) bool {
		// Polls with no newly closed connections share the immutable history.
		return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
	})
	rows := ui.NewMemoFunc(func() []connectionRow {
		return connectionRows(records.Get(), kind.Get() == 1, query.Get(), order.Get())
	}, slices.Equal)
	selected := ui.NewMemo(func() *connection.Record {
		key := focus.Get()
		if key.ordinal != 0 {
			for _, item := range rows.Get() {
				if item.key == key {
					return item.record
				}
			}
		}
		return nil
	})
	ui.Watch(selected.Get, func(c, _ *connection.Record) {
		if c == nil {
			focus.Set(connectionKey{})
		}
	})
	confirm := ui.NewSignal(false)
	ui.Watch(kind.Get, func(_, _ int) { confirm.Set(false); focus.Set(connectionKey{}); scroll.ScrollTo(0, 0) })
	ui.Watch(query.Get, func(_, _ string) { confirm.Set(false); scroll.ScrollTo(0, 0) })
	ui.Watch(order.Get, func(_, _ connection.Order) { scroll.ScrollTo(0, 0) })

	canClose := func(c *connection.Record) bool {
		if c == nil || c.ID == "" || kind.Get() != 0 || frozen.Get() != nil || a.pollError.Get() != "" || a.busy.Get() {
			return false
		}
		current := a.metrics.Get().Connections
		for i := range current {
			if current[i].ID == c.ID && current[i].Start == c.Start {
				return true
			}
		}
		return false
	}
	closeSelected := func() {
		c := selected.Get()
		if !canClose(c) {
			return
		}
		id := c.ID
		problem.Set("")
		a.write(func(ctx context.Context) error { return a.client.CloseConnection(ctx, id) }, func(err error) {
			if err != nil && ctx.Err() == nil {
				problem.Set(err.Error())
			}
		})
	}

	canBatch := func() bool {
		return kind.Get() == 0 && frozen.Get() == nil && a.pollError.Get() == "" &&
			!a.busy.Get() && selected.Get() == nil && len(rows.Get()) > 0
	}
	ui.Watch(canBatch, func(ok, _ bool) {
		if !ok {
			confirm.Set(false)
		}
	})
	filtered := func() bool { return strings.TrimSpace(query.Get()) != "" }
	var targets map[connectionKey]bool
	beginClose := func() {
		if !canBatch() {
			return
		}
		targets = nil
		if filtered() {
			targets = make(map[connectionKey]bool)
			for _, r := range rows.Get() {
				if r.key.id != "" {
					targets[r.key] = true
				}
			}
		}
		confirm.Set(true)
	}
	closeBatch := func() {
		if !confirm.Peek() || !canBatch() {
			return
		}
		confirm.Set(false)
		problem.Set("")
		all := !filtered()
		var ids []string
		if !all {
			// Only close matches from the original selection that are still
			// active with the same start time. An empty ID means close all.
			for _, r := range rows.Get() {
				if targets[r.key] && r.key.id != "" {
					ids = append(ids, r.key.id)
				}
			}
			if len(ids) == 0 {
				problem.Set("所选连接已结束")
				return
			}
		}
		a.write(func(ctx context.Context) error {
			if all {
				return a.client.CloseConnection(ctx, "")
			}
			ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			for i, id := range ids {
				if err := a.client.CloseConnection(ctx, id); err != nil {
					return fmt.Errorf("已断开 %d/%d 个连接，%w", i, len(ids), err)
				}
			}
			return nil
		}, func(err error) {
			if err != nil && ctx.Err() == nil {
				problem.Set(err.Error())
			}
		})
	}

	ui.Row().Style(row, s.NoShrink(true)).Children(func() {
		ui.Segmented(kind, "活动中", "已关闭").Label("连接状态")
		ui.Button(func() string {
			if frozen.Get() != nil {
				return "恢复"
			}
			return "暂停"
		}).OnClick(func() {
			if frozen.Peek() == nil {
				frozen.Set(a.metrics.Peek())
			} else {
				frozen.Set(nil)
			}
		})
		ui.Show(func() bool { return kind.Get() == 0 && selected.Get() == nil && !confirm.Get() }, func() {
			ui.Button(func() string {
				if filtered() {
					return "断开匹配项"
				}
				return "全部断开"
			}).Disabled(func() bool { return !canBatch() }).OnClick(beginClose)
		})
	})
	ui.Show(confirm, func() {
		ui.Row().Style(row, s.NoShrink(true)).Children(func() {
			label := "断开全部活动连接？"
			if targets != nil {
				label = fmt.Sprintf("断开选中的 %d 个连接？", len(targets))
			}
			ui.Text(label).Style(muted, s.Grow(1))
			ui.Button("取消").OnClick(func() { confirm.Set(false) })
			ui.Button("确认断开").OnClick(closeBatch)
		})
	})
	ui.Show(func() bool { return a.pollError.Get() != "" }, func() {
		ui.Text(a.pollError.Get).Style(muted, s.TextColor(browserStyle.Warning), s.NoShrink(true))
	})
	ui.Show(func() bool { return problem.Get() != "" }, func() {
		ui.Text(problem.Get).Style(muted, s.TextColor(browserStyle.Danger), s.NoShrink(true))
	})
	splitDetails(func() bool { return selected.Get() != nil }, func() {
		ui.Column().Style(body, s.Gap(6)).Children(func() {
			ui.TextInput(query).Label("搜索连接").Placeholder("搜索主机、进程或代理链").Style(s.Width(s.Fill), s.Height(36), s.NoShrink(true))
			connectionTable(rows, scroll, focus, order)
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				ui.Text(func() string {
					switch {
					case len(records.Get()) != 0:
						return "没有匹配的连接"
					case kind.Get() == 1:
						return "暂无已关闭连接"
					default:
						return "暂无活动连接"
					}
				}).Style(muted)
			})
		})
	}, func() {
		ui.Row().Style(row, s.NoShrink(true)).Children(func() {
			ui.Button("返回").OnClick(func() { focus.Set(connectionKey{}) })
			ui.Text("连接详情").Style(heading)
			ui.Show(func() bool { return kind.Get() == 0 }, func() {
				ui.Button("打断连接").Disabled(func() bool { return !canClose(selected.Get()) }).OnClick(closeSelected)
			})
		})
		connectionDetailFields(selected)
	})
}

func connectionTable(rows *ui.Memo[[]connectionRow], scroll *ui.ScrollState, focus *ui.Signal[connectionKey], order *ui.Signal[connection.Order]) {
	fields := ui.NewMemoFunc(func() []panel.ConnectionField {
		width := contentWidth() - 8
		compact := narrow()
		cols := make([]panel.ConnectionField, 0, len(panel.ConnectionFields))
		for _, f := range panel.ConnectionFields {
			if width >= f.MinWidth && (!compact || f.ID == connection.Host || f.Numeric()) {
				cols = append(cols, f)
			}
		}
		return cols
	}, slices.Equal)
	ui.Dynamic(func() {
		cols := fields.Get()
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 4), s.Height(32), s.NoShrink(true), s.Align(s.Stretch)).Children(func() {
			for _, f := range cols {
				align := s.Start
				if f.Numeric() {
					align = s.End
				}
				ui.ButtonBase().Label(f.Title).Style(s.Grow(f.Weight), s.Basis(0), s.MinWidth(0), s.Padding(0, 8),
					s.Align(s.Center), s.Justify(align), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() {
					prev := order.Peek()
					desc := f.Numeric()
					if prev.Column == f.ID {
						desc = !prev.Desc
					}
					order.Set(connection.Order{Column: f.ID, Desc: desc})
				}).Children(func() {
					ui.Text(func() string {
						current := order.Get()
						if current.Column != f.ID {
							return f.Title
						}
						if current.Desc {
							return f.Title + " ↓"
						}
						return f.Title + " ↑"
					}).Style(muted, s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
				})
			}
		})
		ui.Show(func() bool { return len(rows.Get()) != 0 }, func() {
			list := ui.List(rows, func(item connectionRow) connectionKey { return item.key }, func(item connectionRow, _ ui.ListRow) {
				ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Padding(0, 4), s.Align(s.Center)).Children(func() {
					for _, f := range cols {
						panel.ConnectionCell(browserStyle, f, item.record, nil)
					}
				})
			})
			list.RowHeight(36).KeepOffset(true).Select(focus).
				SelectionColor(s.Palette.Accent.Alpha(.14)).SelectionTextColor(s.Palette.Text).
				RowLabel(func(item connectionRow) string { return item.record.Host() })
			list.Element.TrackScroll(scroll).Style(body)
		})
	})
}

func connectionDetailFields(selected ui.Reader[*connection.Record]) {
	fields := ui.NewMemoFunc(func() []panel.Field {
		c := selected.Get()
		if c == nil {
			return nil
		}
		left, right := panel.ConnectionDetails(c, func(chain []string) string { return strings.Join(chain, " → ") })
		all := make([]panel.Field, 0, 3+len(left)+len(right))
		all = append(all,
			panel.Field{Label: "主机", Value: c.Host()},
			panel.Field{Label: "开始时间", Value: panel.DisplayTime(c.Start)},
			panel.Field{Label: "进程", Value: panel.ProcessName(c.Metadata.Process)},
		)
		all = append(all, left...)
		return append(all, right...)
	}, slices.Equal)
	ui.Dynamic(func() {
		for _, field := range fields.Get() {
			if field.Value == "" {
				continue
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
				ui.Text(field.Label).Style(muted, s.Width(82), s.MaxWidth(s.Percent(36)), s.NoShrink(true))
				ui.Text(field.Value).Selectable().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
		}
	})
}
