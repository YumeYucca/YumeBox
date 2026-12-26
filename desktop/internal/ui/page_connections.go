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
	"net"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var connectionTabs = []navigationItem{{title: "活动中", icon: "activity"}, {title: "已关闭", icon: "clock"}}

type connectionField struct {
	id               connection.Column
	title            string
	weight, minWidth float32
}

var connectionFields = []connectionField{
	{connection.Process, "进程", 1.65, 0},
	{connection.Host, "主机", 2.25, 0},
	{connection.Network, "协议", .85, 750},
	{connection.Chain, "代理链路", 1.7, 560},
	{connection.Rule, "规则", 1.25, 920},
	{connection.Upload, "上传", 1.12, 0},
	{connection.Download, "下载", 1.12, 0},
}

func (f connectionField) numeric() bool {
	return f.id == connection.Upload || f.id == connection.Download
}
func (f connectionField) value(c *connection.Record) string {
	switch f.id {
	case connection.Host:
		return c.Host()
	case connection.Process:
		return processName(c.Metadata.Process)
	case connection.Network:
		return strings.ToUpper(c.Metadata.Network)
	case connection.Chain:
		return strings.Join(c.Chains, " → ")
	case connection.Rule:
		return c.Rule
	case connection.Upload:
		return traffic.FormatBytes(c.Upload)
	default:
		return traffic.FormatBytes(c.Download)
	}
}

func processName(name string) string {
	if len(name) > 4 && strings.EqualFold(name[len(name)-4:], ".exe") {
		return name[:len(name)-4]
	}
	return name
}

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

func (a *workspace) connections(pal *palette, tab int) {
	records := func() []connection.Record {
		m := a.connectionData()
		if tab == 1 {
			return m.Closed
		}
		return m.Connections
	}
	rows := ui.NewMemoFunc(func() []*connection.Record { return connection.View(records(), a.connQuery.Get(), a.connOrder.Get()) }, slices.Equal)
	ui.OnCleanup(func() { a.connSelected.Set(nil) })
	ui.Watch(func() *connection.Record {
		id := a.connFocus.Get()
		if id != "" {
			for _, c := range rows.Get() {
				if c.ID == id {
					return c
				}
			}
		}
		return nil
	}, func(c, _ *connection.Record) {
		a.connSelected.Set(c)
		if c == nil && a.connFocus.Peek() != "" {
			a.connFocus.Set("")
		}
	})
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		table := ui.Column().Key("connections").Style(s.Grow(1), s.MinHeight(0))
		size := table.Size()
		columns := ui.NewMemoFunc(func() []connectionField {
			width := size.Get().Width - 2*tableInset
			cols := make([]connectionField, 0, len(connectionFields))
			for _, field := range connectionFields {
				if width >= fontPx(field.minWidth) {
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
				cols := columns.Get()
				header := max(33, fontPx(28))
				ui.Dynamic(func() { a.connectionHeader(pal, cols, header) })
				ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
					height := max(34, fontPx(28))
					scrollViewport(scroll, func() ui.Element {
						list := ui.List(rows, func(c *connection.Record) string { return c.ID }, func(c *connection.Record, r ui.ListRow) {
							ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, 4), s.Align(s.Center), s.Radius(8), tableRowStyle(pal, r)).Children(func() {
								for _, f := range cols {
									a.connectionCell(pal, f, c)
								}
							})
						})
						list.KeepOffset(true).RowHeight(height).Select(a.connFocus).SelectionColor(s.Transparent).SelectionTextColor(pal.text).RowLabel(func(c *connection.Record) string { return c.Host() }).RowStyle(s.Padding(0, tableInset))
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

func (a *workspace) connectionCell(pal *palette, f connectionField, c *connection.Record) {
	value := f.value(c)
	cell := s.Of(s.Basis(0), s.Grow(f.weight), s.MinWidth(0), s.Padding(0, 8))
	text := s.Of(s.FontSize(fontPx(13)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
	if f.id == connection.Process {
		if value == "" {
			ui.Box().Style(cell)
			return
		}
		m := &c.Metadata
		ui.Row().Style(cell, s.Align(s.Center), s.Gap(7)).Children(func() {
			a.processGlyph(pal, m.ProcessPath, max(16, fontPx(15)))
			name := ui.Text(value).Style(text, s.FontWeight(500))
			if m.ProcessPath != "" {
				name.Tooltip(m.ProcessPath)
			} else {
				name.TooltipTruncated()
			}
		})
		return
	}
	if value == "" {
		value = "—"
	}
	label := ui.Text(value).Style(cell, text).TooltipTruncated()
	if f.numeric() {
		label.Style(s.TextAlign(s.End), s.FontFeatures("tnum"))
	} else if f.id != connection.Host {
		label.Style(s.TextColor(pal.textMuted))
	}
}

func (a *workspace) connectionHeader(pal *palette, cols []connectionField, height float32) {
	order := a.connOrder.Get()
	ui.Row().Style(s.Height(height), s.NoShrink(true), s.Padding(0, tableInset+4), s.Align(s.Center)).Children(func() {
		for _, f := range cols {
			b := a.sortButton(pal, f.title, f.numeric(), order.Column == f.id, order.Desc).Style(s.Grow(f.weight), s.Basis(0))
			if f.id == connection.Process {
				b.Style(s.PaddingLeft(8 + max(16, fontPx(15)) + 7))
			}
			b.OnClick(func() {
				desc := f.numeric()
				if order.Column == f.id {
					desc = !order.Desc
				}
				a.connOrder.Set(connection.Order{Column: f.id, Desc: desc})
			})
		}
	})
}

func (a *workspace) connectionPanel(pal *palette) {
	closePanel := func() { a.connFocus.Set("") }
	ui.Show(func() bool { return a.connSelected.Get() != nil }, func() {
		bodyHeight := 20 + 7*(10+fontPx(16))
		a.detailPane(pal, "connection", "连接详情", bodyHeight, closePanel, func() {
			type identity struct {
				id, start, process, path, host string
				active                         bool
			}
			ui.DynamicOn(func() identity {
				if c := a.connSelected.Get(); c != nil {
					return identity{c.ID, c.Start, c.Metadata.Process, c.Metadata.ProcessPath, c.Host(), a.connKind.Get() == 0}
				}
				return identity{}
			}, func(key identity) {
				if key.id == "" {
					return
				}
				c := a.connSelected.Peek()
				a.detailHeader(pal, "连接详情", closePanel, func() {
					if started := displayTime(key.start); started != "" {
						ui.Text(started).Style(s.MinWidth(0), s.FontSize(fontPx(12)), s.FontFeatures("tnum"),
							s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).
							Tooltip(a.tr("开始时间") + " · " + started)
					}
				}, func() {
					a.connectionTraffic(pal, key.active)
					if key.active {
						label := a.tr("打断连接")
						button := toolbarControl(pal, "conn-close", label).Style(s.Width(s.Auto), s.Padding(0, 12), s.NoShrink(true))
						tabContent(pal, button, label, "", tabFull).Disabled(func() bool {
							return a.running(connectionTask) || a.connFrozen.Get() != nil
						}).OnClick(func() { a.closeConnection(key.id) })
					}
				})
				a.connectionDetails(pal, c)
			})
		})
	})
}

func (a *workspace) connectionDetails(pal *palette, c *connection.Record) {
	m := &c.Metadata
	endpoint := func(host, port string) string {
		if host != "" && port != "" {
			return net.JoinHostPort(host, port)
		}
		return host
	}
	type field struct{ label, value string }
	left := []field{
		{"协议", strings.TrimSpace(strings.ToUpper(m.Network) + "  " + m.Type)},
		{"代理链路", connectionChain(c.Chains)},
		{"规则", strings.TrimSpace(c.Rule + "  " + c.RulePayload)},
		{"进程路径", m.ProcessPath},
		{"来源", endpoint(m.SourceIP, m.SourcePort)},
		{"入站", strings.TrimSpace(m.InboundName + "  " + endpoint(m.InboundIP, m.InboundPort))},
	}
	right := []field{
		{"目的地", c.Destination()},
		{"远端地址", m.RemoteDestination},
		{"嗅探域名", m.SniffHost},
		{"DNS 模式", m.DNSMode},
		{"目标地区", strings.Join(m.DestinationGeoIP, ", ")},
		{"ASN", m.DestinationIPASN},
	}
	// Reserve the same six lines for every selection. At the window height
	// limit, tighten only the gaps, never the user's type size.
	spacing := ui.NewMemo(func() float32 {
		room := detailPaneLimit() - detailHeaderHeight() - 2*paneBorder - 1.3*fontPx(18+6*13)
		return min(1, max(0, room/(4+10+5*7+pageInset)))
	})
	line := s.Of(s.SingleLine(true), s.Ellipsis("…"))
	labelStyle := s.Of(detailLabelStyle(pal), line)
	valueStyle := s.Of(detailValueStyle(pal), line)
	var labelWidth float32
	for _, fields := range [][]field{left, right} {
		for i := range fields {
			f := &fields[i]
			if f.value == "" {
				continue
			}
			f.label = a.tr(f.label)
			labelWidth = max(labelWidth, ui.Current().ShapeText(f.label, labelStyle, 0).Width)
		}
	}
	group := func(title string, glyph func(), fields []field) {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(func() float32 { return 10 * spacing.Get() })).Children(func() {
			ui.Row().Style(s.MinWidth(0), s.MinHeight(max(20, fontPx(18)*1.3)), s.Align(s.Center), s.Gap(8)).Children(func() {
				if title == "" {
					return
				}
				glyph()
				ui.Text(title).Selectable().Style(detailHeadingStyle(pal), line).TooltipTruncated()
			})
			ui.Column().Style(s.Gap(func() float32 { return 7 * spacing.Get() })).Children(func() {
				for _, f := range fields {
					if f.value == "" {
						continue
					}
					ui.Row().Style(s.Gap(15), s.Align(s.Center)).Children(func() {
						ui.Text(f.label).Style(labelStyle, s.Width(labelWidth), s.MaxWidth(s.Percent(36)), s.NoShrink(true)).TooltipTruncated()
						ui.Text(f.value).Selectable().Style(valueStyle).TooltipTruncated()
					})
				}
			})
		})
	}
	host := c.Host()
	if host == "" {
		host = a.tr("主机")
	}
	ui.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch), s.Gap(18),
		s.Padding(func() s.Edges {
			k := spacing.Get()
			return s.Pad(4*k, detailTextInset, pageInset*k, detailTextInset)
		})).Children(func() {
		group(processName(m.Process), func() { a.processGlyph(pal, m.ProcessPath, 20) }, left)
		metricDivider(pal)
		group(host, func() {
			symbol("globe", 20).Style(s.NoShrink(true), s.TextColor(pal.textMuted))
		}, right)
	})
}

func (a *workspace) connectionTraffic(pal *palette, active bool) {
	number := s.Of(s.FontSize(fontPx(13)), s.FontFeatures("tnum"), s.TextColor(pal.textMuted),
		s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	// Reserve both readings so a rate change never shifts the process title.
	width := 2*(22+ui.Current().ShapeText("1024.0 MiB/s", number, 0).Width) + 12
	ui.Row().Style(s.Width(width), s.MaxWidth(s.Percent(40)), s.NoShrink(true), s.Gap(12)).Children(func() {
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
	a.confirm = &confirmation{open: true, title: a.tr("关闭全部"), detail: a.tr("关闭所有活动连接，包括未显示的连接？"), action: a.tr("确认关闭"), run: func() {
		if c != nil && c == a.client {
			a.closeConnection("")
		}
	}}
	a.invalidate()
}
