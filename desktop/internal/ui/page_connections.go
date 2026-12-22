// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"net"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/connection"
	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/traffic"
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
	{connection.Host, "主机", 2.2, 0},
	{connection.Process, "进程", 1.2, 480},
	{connection.Network, "协议", .8, 740},
	{connection.Chain, "代理链路", 1.6, 600},
	{connection.Rule, "规则", 1.15, 880},
	{connection.Upload, "上传", 1.1, 0},
	{connection.Download, "下载", 1.1, 0},
}

func (f connectionField) numeric() bool {
	return f.id == connection.Upload || f.id == connection.Download
}
func (f connectionField) value(c *connection.Record) string {
	switch f.id {
	case connection.Host:
		return c.Host()
	case connection.Process:
		return c.Metadata.Process
	case connection.Network:
		return strings.ToUpper(c.Metadata.Network)
	case connection.Chain:
		return strings.Join(c.Chains, " → ")
	case connection.Rule:
		return c.Rule
	case connection.Upload:
		return formatBytes(c.Upload)
	default:
		return formatBytes(c.Download)
	}
}

func (a *workspace) connectionData() *traffic.Metrics {
	if frozen := a.connFrozen.Get(); frozen != nil {
		return frozen
	}
	return a.metrics.Get()
}

func (a *workspace) connections(pal *palette) {
	records := func() []connection.Record {
		m := a.connectionData()
		if a.connKind.Get() == 1 {
			return m.Closed
		}
		return m.Connections
	}
	rows := ui.NewMemoFunc(func() []*connection.Record { return connection.View(records(), a.connQuery.Get(), a.connOrder.Get()) }, slices.Equal)
	selected := ui.NewMemo(func() *connection.Record {
		id := a.connFocus.Get()
		if id != "" {
			for _, c := range rows.Get() {
				if c.ID == id {
					return c
				}
			}
		}
		return nil
	})
	ui.Watch(func() bool { return selected.Get() != nil }, func(visible, wasVisible bool) {
		if wasVisible && !visible {
			a.connFocus.Set("")
		}
	})
	a.withInspector(pal, "连接详情", func() bool { return selected.Get() != nil }, func() { a.connFocus.Set("") }, func() {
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
		scroll := ui.NewScrollState()
		ui.Effect(func() {
			_ = a.connOrder.Get()
			_ = a.connQuery.Get()
			_ = a.connKind.Get()
			scroll.ScrollTo(0, 0)
		})
		table.Children(func() {
			ui.Dynamic(func() {
				cols := columns.Get()
				header := max(33, fontPx(28))
				ui.Dynamic(func() { a.connectionHeader(pal, cols, header) })
				ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
					height := max(32, fontPx(28))
					scrollViewport(scroll, func() ui.Element {
						list := ui.List(rows, func(c *connection.Record) string { return c.ID }, func(c *connection.Record, r ui.ListRow) {
							ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, 4), s.Align(s.Center), s.Radius(8), tableRowStyle(pal, r)).Children(func() {
								for _, f := range cols {
									value := f.value(c)
									if value == "" {
										value = "—"
									}
									align := s.Start
									if f.numeric() {
										align = s.End
									}
									ui.Text(value).Style(s.Basis(0), s.Grow(f.weight), s.MinWidth(0), s.Padding(0, 8), s.FontSize(fontPx(13)), s.TextAlign(align), s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
								}
							})
						})
						list.KeepOffset(true).RowHeight(height).Select(a.connFocus).SelectionColor(s.Transparent).SelectionTextColor(pal.text).RowLabel(func(c *connection.Record) string { return c.Host() }).RowStyle(s.Padding(0, tableInset))
						return list.Element.Key("connection-list")
					})
				})
				ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
					ui.Dynamic(func() {
						title, detail, scene := "暂无活动连接", "当前没有活动连接。", emptySceneInbox
						switch {
						case strings.TrimSpace(a.connQuery.Get()) != "":
							title, detail, scene = "没有匹配的连接", "尝试更换主机、进程或代理链关键词。", emptySceneSearch
						case a.connKind.Get() == 1:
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
	}, func() {
		ui.Dynamic(func() {
			if c := selected.Get(); c != nil {
				a.connectionDetails(pal, c)
			}
		})
	})
}

func (a *workspace) connectionHeader(pal *palette, cols []connectionField, height float32) {
	order := a.connOrder.Get()
	ui.Row().Style(s.Height(height), s.NoShrink(true), s.Padding(0, tableInset+4), s.Align(s.Center)).Children(func() {
		for _, f := range cols {
			b := a.sortButton(pal, f.title, f.numeric(), order.Column == f.id, order.Desc).Style(s.Grow(f.weight), s.Basis(0))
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

func (a *workspace) connectionDetails(pal *palette, c *connection.Record) {
	m := c.Metadata
	endpoint := func(host, port string) string {
		if host != "" && port != "" {
			return net.JoinHostPort(host, port)
		}
		return host
	}
	a.detail(pal, "主机", c.Host())
	a.detail(pal, "进程", m.Process)
	a.detail(pal, "代理链路", strings.Join(c.Chains, " → "))
	a.detail(pal, "规则", strings.TrimSpace(c.Rule+"  "+c.RulePayload))
	amount := func(total, rate int64) string {
		value := formatBytes(total)
		if a.connKind.Get() == 0 {
			value += "    " + formatBytes(rate) + "/s"
		}
		return value
	}
	a.detail(pal, "上传", amount(c.Upload, c.UploadRate))
	a.detail(pal, "下载", amount(c.Download, c.DownloadRate))
	a.detail(pal, "开始时间", displayTime(c.Start))
	a.detail(pal, "协议", strings.TrimSpace(strings.ToUpper(m.Network)+"  "+m.Type))
	a.detail(pal, "来源", endpoint(m.SourceIP, m.SourcePort))
	a.detail(pal, "目的地", c.Destination())
	a.detail(pal, "远端地址", m.RemoteDestination)
	a.detail(pal, "入站", strings.TrimSpace(m.InboundName+"  "+endpoint(m.InboundIP, m.InboundPort)))
	a.detail(pal, "嗅探域名", m.SniffHost)
	a.detail(pal, "DNS 模式", m.DNSMode)
	a.detail(pal, "目标地区", strings.Join(m.DestinationGeoIP, ", "))
	a.detail(pal, "ASN", m.DestinationIPASN)
	a.detail(pal, "进程路径", m.ProcessPath)
	if a.connKind.Get() == 0 {
		actionBtn("conn-close", a.tr("打断连接"), pal).Disabled(func() bool { return a.running(connectionTask) || a.connFrozen.Get() != nil }).OnClick(func() { a.closeConnection(c.ID) })
	}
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
