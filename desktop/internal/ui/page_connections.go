// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/connection"
	engine "github.com/YumeYucca/YumeBox/internal/features/core"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
)

func (a *workspace) connections(pal *palette) {
	data := a.metrics.Get()
	if len(data.Connections) == 0 && len(data.Closed) == 0 {
		title, detail := "暂无活动连接", "启动内核后，活动连接会显示在这里。"
		if a.remote.Peek() {
			detail = "外部控制器当前没有活动连接。"
		} else if a.local.Peek().Phase == engine.Running {
			detail = "当前没有活动连接。"
		}
		a.emptyStateFill(pal, pal.card, "connections-empty", a.tr(title), a.tr(detail))
		return
	}
	if a.connKindSeen != a.connKind {
		a.connKindSeen = a.connKind
		a.connFocus, a.connConfirm = "", false
	}
	ui.Row(appCtx).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
		a.tabBar(pal, []navigationItem{{"活动中", "activity"}, {"已关闭", "clock"}}, &a.connKind)
		searchField("connection-search", a.search, a.tr("搜索主机、进程或代理链"), 280)
		if a.connKind == 0 && len(a.metrics.Get().Connections) > 0 {
			if a.connConfirm {
				cancel := actionBtn("conn-cancel-all", a.tr("取消"), pal)
				if cancel.Clicked() {
					a.connConfirm = false
				}
				ok := primaryBtn("conn-ok-all", a.tr("确认关闭"), pal)
				if ok.Clicked() {
					a.connConfirm = false
					a.closeConnection("")
				}
			} else {
				all := actionBtn("conn-close-all", a.tr("关闭全部"), pal)
				if all.Clicked() {
					a.connConfirm = true
				}
			}
		}
	})
	rows := data.Connections
	if a.connKind == 1 {
		rows = data.Closed
	}
	list := connection.Filter(rows, a.search.Get())
	if len(list) == 0 {
		title, detail := "暂无活动连接", "当前没有活动连接。"
		if strings.TrimSpace(a.search.Get()) != "" {
			title, detail = "没有匹配的连接", "尝试更换主机、进程或代理链关键词。"
		} else if a.connKind == 1 {
			title, detail = "暂无已关闭连接", "关闭连接后，记录会显示在这里。"
		}
		a.emptyStateFill(pal, pal.card, "connections-empty", a.tr(title), a.tr(detail))
		return
	}
	scrollArea("connection-list", nil, func() {
		ui.Column(appCtx).Gap(8).Children(func() {
			for _, conn := range list {
				appCtx.Key("connection-" + conn.ID)
				workspaceCard(pal).Padding(8, 12).Gap(6).Children(func() {
					ui.Row(appCtx).Gap(8).AlignItems(ui.Center).Children(func() {
						host := conn.Host()
						meta := strings.TrimSpace(strings.ToUpper(conn.Metadata.Network) + "  " + conn.Rule + "  " + conn.Metadata.Process)
						appCtx.Key("conn-detail-" + conn.ID)
						item := layout.Block(appCtx, layout.BlockProps{Variant: layout.BlockFilled, Clickable: true}).
							Label(a.tr("连接详情") + " · " + host).
							Row().Grow(1).MinWidth(0).Padding(4).Gap(10).AlignItems(ui.Center).Justify(ui.Start)
						item.Children(func() {
							ui.Box(appCtx).Width(32).Height(32).Shrink(0).Radius(9).AlignItems(ui.Center).Justify(ui.Center).Background(pal.chip).Children(func() {
								ui.Icon(appCtx, connectionsNavIcon).FontSize(16)
							})
							ui.Column(appCtx).Grow(1).MinWidth(0).Gap(3).Children(func() {
								display.Text(appCtx, host, display.TextProps{Strong: true, FontSize: fontPx(15), Rows: 1}).Tooltip(host)
								if meta != "" {
									display.Text(appCtx, meta, display.TextProps{Type: display.TextSecondary, FontSize: fontPx(12), Rows: 1}).Tooltip(meta)
								}
								display.Text(appCtx, transferTotals(conn.Upload, conn.Download), display.TextProps{
									Type: display.TextSecondary, FontSize: fontPx(12),
								}).FontFeatures("tnum")
							})
							ui.Icon(appCtx, chevronDownIcon).FontSize(14).TextColor(pal.textMuted)
						})
						if item.Clicked() {
							if a.connFocus == conn.ID {
								a.connFocus = ""
							} else {
								a.connFocus = conn.ID
							}
						}
						if a.connKind == 0 {
							close := roundAction(pal, "conn-close-"+conn.ID, "x", a.tr("打断连接"))
							if close.Clicked() {
								a.closeConnection(conn.ID)
							}
						}
					})
					if a.connFocus != conn.ID {
						return
					}
					workspaceRule(pal)
					ui.Column(appCtx).Key("connection-details-"+conn.ID).Padding(0, 0, 12, 0).Gap(6).Children(func() {
						for _, pair := range [...][2]string{
							{a.tr("规则"), conn.Rule + "  " + conn.RulePayload},
							{a.tr("代理链路"), strings.Join(conn.Chains, " → ")},
							{a.tr("目的地"), conn.Metadata.DestinationIP + "  " + conn.Metadata.DestinationPort + " · " + conn.Metadata.Network},
							{a.tr("来源"), conn.Metadata.SourceIP + "  " + conn.Metadata.SourcePort},
							{a.tr("进程"), conn.Metadata.ProcessPath},
							{a.tr("开始时间"), conn.Start},
						} {
							ui.Row(appCtx).Gap(10).Children(func() {
								display.Text(appCtx, pair[0], display.TextProps{
									Type: display.TextSecondary, FontSize: fontPx(13),
								}).Shrink(0)
								display.Text(appCtx, pair[1], display.TextProps{FontSize: fontPx(13), Rows: 1}).
									Grow(1).MinWidth(0).Tooltip(pair[1])
							})
						}
					})
				})
			}
		})
	}).Grow(1).MinHeight(0)
}
