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
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var connectionTabs = []navigationItem{{title: "活动中", icon: "activity"}, {title: "已关闭", icon: "clock"}}

func connectionChain(names []string) string {
	if len(names) == 1 {
		return proxyGroupLabel(names[0])
	}
	var chain strings.Builder
	for i, name := range names {
		if i > 0 {
			chain.WriteString(" → ")
		}
		chain.WriteString(proxyGroupLabel(name))
	}
	return chain.String()
}

func (a *workspace) connectionData() *traffic.Metrics {
	if frozen := a.connFrozen.Get(); frozen != nil {
		return frozen
	}
	return a.metrics.Get()
}

// A controller may reuse an ID. Count closed rows from the oldest end so
// prepending new history cannot change the selection of an older duplicate.
type connectionKey struct {
	id, start string
	ordinal   int
}

func closedConnectionKeys(records []connection.Record) map[*connection.Record]connectionKey {
	keys := make(map[*connection.Record]connectionKey, len(records))
	counts := map[connectionKey]int{}
	for i := len(records) - 1; i >= 0; i-- {
		c := &records[i]
		key := connectionKey{id: c.ID, start: c.Start}
		counts[key]++
		key.ordinal = counts[key]
		keys[c] = key
	}
	return keys
}

func (a *workspace) connectionsStale() bool {
	return a.browser != nil && a.browser.stale.Get() != ""
}

func (a *workspace) connections(pal *palette, tab int) {
	st := a.panelStyle(pal)
	records := func() []connection.Record {
		m := a.connectionData()
		if tab == 1 {
			return m.Closed
		}
		return m.Connections
	}
	// Active IDs are already validated as unique by the controller. Don't
	// allocate another full index every second just to key visible rows.
	key := func(c *connection.Record) connectionKey {
		return connectionKey{id: c.ID, start: c.Start, ordinal: 1}
	}
	if tab == 1 {
		keys := ui.NewMemoFunc(func() map[*connection.Record]connectionKey { return closedConnectionKeys(records()) }, nil)
		key = func(c *connection.Record) connectionKey { return keys.Peek()[c] }
	}
	rows := ui.NewMemoFunc(func() []*connection.Record { return connection.View(records(), a.connQuery.Get(), a.connOrder.Get()) }, slices.Equal)
	// Keep the virtual list mounted on rate-only changes. Selection and
	// details always read the new snapshot, even when its layout is equal.
	items := rows
	if tab == 0 {
		items = ui.NewMemoFunc(rows.Get, panel.SameConnectionRows)
	}
	ui.OnCleanup(func() { a.connSelected.Set(nil) })
	ui.Watch(func() *connection.Record {
		id := a.connFocus.Get()
		if id.ordinal != 0 {
			for _, c := range rows.Get() {
				if key(c) == id {
					return c
				}
			}
		}
		return nil
	}, func(c, _ *connection.Record) {
		a.connSelected.Set(c)
		if c == nil && a.connFocus.Peek().ordinal != 0 {
			a.connFocus.Set(connectionKey{})
		}
	})
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		table := ui.Column().Key("connections").Style(s.Grow(1), s.MinHeight(0))
		size := table.Size()
		compact := ui.NewMemo(func() bool { return size.Get().Width < fontPx(460) })
		showIcon := ui.NewMemo(func() bool { return size.Get().Width >= fontPx(340) })
		columns := ui.NewMemoFunc(func() []panel.ConnectionField {
			width := size.Get().Width - 2*tableInset
			cols := make([]panel.ConnectionField, 0, len(panel.ConnectionFields))
			for _, field := range panel.ConnectionFields {
				if width >= fontPx(field.MinWidth) {
					cols = append(cols, field)
				}
			}
			return cols
		}, slices.Equal)
		scrollKey := "连接"
		if tab == 1 {
			scrollKey = "连接-已关闭"
		}
		scroll := a.scrolls.forPage(scrollKey)
		type connFilters struct {
			order connection.Order
			query string
		}
		ui.Watch(func() connFilters {
			return connFilters{a.connOrder.Get(), a.connQuery.Get()}
		}, func(_, _ connFilters) {
			scroll.ScrollTo(0, 0)
		})
		table.Children(func() {
			ui.Dynamic(func() {
				cols, tight, icons := columns.Get(), compact.Get(), showIcon.Get()
				cells := make([]panel.ConnectionColumn, len(cols))
				for i, field := range cols {
					cells[i] = field.Column(st, tight)
				}
				header := max(33, fontPx(28))
				ui.Dynamic(func() { a.connectionHeader(pal, cols, header, tight, icons) })
				ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
					height := max(34, fontPx(28))
					scrollViewport(scroll, func() ui.Element {
						list := ui.List(items, key, func(c *connection.Record, r ui.ListRow) {
							current := func() *connection.Record {
								// During a reorder the old row can still be mounted
								// until the next layout. Never borrow its neighbor's data.
								if tab == 0 {
									list, i := rows.Get(), r.Index()
									if i >= 0 && i < len(list) && list[i].ID == c.ID && list[i].Start == c.Start {
										return list[i]
									}
								}
								return c
							}
							a.tableRow(pal, r, height, c.Host(), func() { a.connFocus.Set(key(c)) }, func() {
								var glyph func()
								if icons {
									glyph = func() { a.processGlyph(pal, c.Metadata.ProcessPath, max(16, fontPx(15))) }
								}
								for _, cell := range cells {
									cell.Render(c, current, glyph)
								}
							})
						})
						list.KeepOffset(true).RowHeight(height).Select(a.connFocus).SelectionColor(s.Transparent).SelectionTextColor(pal.text).RowLabel(func(c *connection.Record) string { return c.Host() }).RowStyle(s.Padding(0))
						keepSelectionVisible(list, rows, a.connSelected, scroll, height)
						return list.Element.Key("connection-list")
					})
				})
				ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
					ui.Dynamic(func() {
						title, detail, scene := "暂无活动连接", "当前没有活动连接。", emptySceneInbox
						switch {
						case strings.TrimSpace(a.connQuery.Get()) != "":
							title, detail, scene = "没有匹配的连接", "尝试更换主机、进程或代理链关键词。", emptySceneSearch
						case tab == 1:
							title, detail, scene = "暂无已关闭连接", "关闭连接后，记录会显示在这里。", emptySceneDone
						case a.browser != nil && a.client != nil && a.client.IsLuCI():
							detail = "当前没有活动连接。"
						case a.remote.Get():
							detail = "外部控制器当前没有活动连接。"
						case a.local.Get().Phase != engine.Running:
							detail = "启动内核后，活动连接会显示在这里。"
						}
						a.emptyStateFill(pal, pal.card, "connections-empty", scene, a.tr(title), a.tr(detail), nil)
					})
				})
			})
		})
	})
}

func (a *workspace) connectionHeader(pal *palette, cols []panel.ConnectionField, height float32, compact, icons bool) {
	st := a.panelStyle(pal)
	order := a.connOrder.Get()
	ui.Row().Style(s.Height(height), s.NoShrink(true), s.Padding(0, tableInset+4), s.Align(s.Center)).Children(func() {
		for _, f := range cols {
			b := a.sortButton(pal, f.Title, f.Numeric(), order.Column == f.ID, order.Desc).Style(f.Layout(st, compact))
			if icons && f.ID == connection.Process {
				b.Style(s.PaddingLeft(panel.ConnectionPadding(compact) + max(16, fontPx(15)) + 7))
			}
			b.OnClick(func() {
				desc := f.Numeric()
				if order.Column == f.ID {
					desc = !order.Desc
				}
				a.connOrder.Set(connection.Order{Column: f.ID, Desc: desc})
			})
		}
	})
}

// The detail pane follows live metadata, but a rate-only poll must not
// recreate selectable text or take the reader back to the top.
type connectionDetails struct {
	id, start, process, path, host string
	active, compact                bool
	left, right                    panel.ConnectionSection
}

func (a *workspace) connectionPanel(pal *palette) {
	closePanel := func() { a.connFocus.Set(connectionKey{}) }
	ui.Show(func() bool { return a.connSelected.Get() != nil }, func() {
		compact := ui.NewMemo(func() bool { return a.paneWidth() < fontPx(600) })
		bodyHeight := 20 + 7*(10+fontPx(16))
		a.detailPane(pal, "connection", "连接详情", bodyHeight, closePanel, func() {
			ui.DynamicOn(func() connectionDetails {
				c := a.connSelected.Get()
				if c == nil {
					return connectionDetails{}
				}
				left, right := panel.ConnectionDetails(c, connectionChain)
				return connectionDetails{
					id: c.ID, start: c.Start, process: panel.ProcessName(c.Metadata.Process),
					path: c.Metadata.ProcessPath, host: c.Host(), active: a.connKind.Get() == 0,
					compact: compact.Get(), left: left, right: right,
				}
			}, func(details connectionDetails) {
				if a.connSelected.Peek() == nil {
					return
				}
				a.connectionSummary(pal, details, closePanel)
			})
		}).Style(s.When(compact, s.Height(s.Fill)))
	})
}

func (a *workspace) connectionSummary(pal *palette, d connectionDetails, closePanel func()) {
	started := func() {
		if when := panel.DisplayTime(d.start); when != "" {
			ui.Text(when).Style(s.MinWidth(0), s.FontSize(fontPx(12)), s.FontFeatures("tnum"),
				s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).
				Tooltip(a.tr("开始时间") + " · " + when)
		}
	}
	a.detailHeader(pal, "连接详情", closePanel, func() {
		if !d.compact {
			started()
		}
	}, func() {
		if !d.compact {
			a.connectionTraffic(pal, d.active, false)
		}
		if !d.active {
			return
		}
		label := a.tr("打断连接")
		button := toolbarControl(pal, "conn-close", label).Style(s.Width(s.Auto), s.Padding(0, 12), s.NoShrink(true))
		tabContent(pal, button, label, "", tabFull).Disabled(func() bool {
			return d.id == "" || a.connectionsStale() || a.running(connectionTask) || a.connFrozen.Get() != nil
		}).OnClick(func() {
			if c := a.connSelected.Peek(); c != nil && c.ID == d.id && c.Start == d.start && c.ID != "" {
				a.closeConnection(d.id)
			}
		})
	})
	if d.compact {
		scrollArea("connection-details", ui.NewScrollState(), func() {
			ui.Column().Style(s.Gap(10), s.Padding(0, detailTextInset-pageInset)).Children(func() {
				started()
				a.connectionTraffic(pal, d.active, true)
				workspaceRule(pal)
				a.connectionFields(pal, d)
			})
		})
		return
	}
	a.connectionFields(pal, d)
}

func (a *workspace) connectionFields(pal *palette, d connectionDetails) {
	// Reserve the same six lines for every selection. At the window height
	// limit, tighten only the gaps, never the user's type size.
	spacing := ui.NewMemo(func() float32 {
		room := detailPaneLimit() - detailHeaderHeight() - 2*paneBorder - 1.3*fontPx(18+6*13)
		return min(1, max(0, room/(4+10+5*7+pageInset)))
	})
	line := s.Of(s.SingleLine(true), s.Ellipsis("…"))
	if d.compact {
		line = s.BreakAll(true)
	}
	labelStyle := s.Of(detailLabelStyle(pal), line)
	valueStyle := s.Of(detailValueStyle(pal), line)
	var labelWidth float32
	for _, fields := range [][]panel.Field{d.left[:], d.right[:]} {
		for i := range fields {
			f := &fields[i]
			if f.Value == "" {
				continue
			}
			f.Label = a.tr(f.Label)
			labelWidth = max(labelWidth, ui.Current().ShapeText(f.Label, labelStyle, 0).Width)
		}
	}
	group := func(title string, glyph func(), fields []panel.Field) {
		column := ui.Column().Style(s.MinWidth(0), s.Gap(func() float32 { return 10 * spacing.Get() }))
		if !d.compact {
			column.Style(s.Grow(1), s.Basis(0))
		}
		column.Children(func() {
			ui.Row().Style(s.MinWidth(0), s.MinHeight(max(20, fontPx(18)*1.3)), s.Align(s.Center), s.Gap(8)).Children(func() {
				if title == "" {
					return
				}
				glyph()
				ui.Text(title).Selectable().Style(detailHeadingStyle(pal), line).TooltipTruncated()
			})
			ui.Column().Style(s.Gap(func() float32 { return 7 * spacing.Get() })).Children(func() {
				for _, f := range fields {
					if f.Value == "" {
						continue
					}
					ui.Row().Style(s.Gap(15), s.Align(s.Center)).Children(func() {
						ui.Text(f.Label).Style(labelStyle, s.Width(labelWidth), s.MaxWidth(s.Percent(36)), s.NoShrink(true)).TooltipTruncated()
						ui.Text(f.Value).Selectable().Style(valueStyle).TooltipTruncated()
					})
				}
			})
		})
	}
	if d.host == "" {
		d.host = a.tr("主机")
	}
	sections := func() {
		group(d.process, func() { a.processGlyph(pal, d.path, 20) }, d.left[:])
		if d.compact {
			workspaceRule(pal)
		} else {
			metricDivider(pal)
		}
		group(d.host, func() {
			symbol("globe", 20).Style(s.NoShrink(true), s.TextColor(pal.textMuted))
		}, d.right[:])
	}
	if d.compact {
		sections()
		return
	}
	ui.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch), s.Gap(18),
		s.Padding(func() s.Edges {
			k := spacing.Get()
			return s.Pad(4*k, detailTextInset, pageInset*k, detailTextInset)
		})).Children(sections)
}

func (a *workspace) connectionTraffic(pal *palette, active, compact bool) {
	number := s.Of(s.FontSize(fontPx(13)), s.FontFeatures("tnum"), s.TextColor(pal.textMuted),
		s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	// Reserve both readings so a rate change never shifts the process title.
	width := 2*(22+ui.Current().ShapeText("1024.0 MiB/s", number, 0).Width) + 12
	limit := float32(40)
	if compact {
		limit = 100
	}
	ui.Row().Style(s.Width(width), s.MaxWidth(s.Percent(limit)), s.NoShrink(true), s.Gap(12)).Children(func() {
		for _, down := range []bool{true, false} {
			value := func(rate bool) string {
				c := a.connSelected.Get()
				if c == nil {
					return ""
				}
				total, speed := c.Upload, c.UploadRate
				if down {
					total, speed = c.Download, c.DownloadRate
				}
				if rate {
					return traffic.FormatBytes(speed) + "/s"
				}
				return traffic.FormatBytes(total)
			}
			label := "累计上传"
			if down {
				label = "累计下载"
			}
			trafficReading(pal, down, func() string {
				return a.tr(label) + "  " + value(false)
			}, func() {
				ui.Text(func() string { return value(active) }).Style(number).TooltipTruncated()
			}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		}
	})
}

func (a *workspace) confirmCloseAll() {
	c := a.client
	if a.browser != nil && strings.TrimSpace(a.connQuery.Peek()) != "" {
		a.confirmMatchingConnections()
		return
	}
	a.confirm = &confirmation{open: true, title: a.tr("关闭全部"), detail: a.tr("关闭所有活动连接，包括未显示的连接？"), action: a.tr("确认关闭"), run: func() {
		if c != nil && c == a.client {
			a.closeConnection("")
		}
	}}
	a.invalidate()
}

func (a *workspace) confirmMatchingConnections() {
	query := a.connQuery.Peek()
	current := func() []*connection.Record {
		return connection.View(a.metrics.Peek().Connections, query, a.connOrder.Peek())
	}
	selected := map[connectionKey]bool{}
	for _, c := range current() {
		if c.ID != "" {
			selected[connectionKey{id: c.ID, start: c.Start}] = true
		}
	}
	if len(selected) == 0 {
		return
	}
	client := a.client
	a.confirm = &confirmation{open: true, title: a.tr("断开匹配项"), detail: fmt.Sprintf(a.tr("断开选中的 %d 个连接？"), len(selected)), action: a.tr("确认关闭"), run: func() {
		if client == nil || a.client != client || a.connectionsStale() || a.connFrozen.Peek() != nil || a.connKind.Peek() != 0 || query != a.connQuery.Peek() {
			return
		}
		var ids []string
		for _, c := range current() {
			if selected[connectionKey{id: c.ID, start: c.Start}] {
				ids = append(ids, c.ID)
			}
		}
		if len(ids) == 0 {
			a.problem.Set(a.tr("所选连接已结束"))
			return
		}
		failure := a.tr("已断开 %d/%d 个连接，%w")
		a.run(connectionTask, "断开匹配项", func(ctx context.Context) (completion, error) {
			ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			for i, id := range ids {
				if err := client.CloseConnection(ctx, id); err != nil {
					return nil, fmt.Errorf(failure, i, len(ids), err)
				}
			}
			return nil, nil
		})
	}}
	a.invalidate()
}
