// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/connection"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) connections(c *ui.Context, pal *palette) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		a.tabBar(c, pal, []navigationItem{{"活动中", "activity"}, {"已关闭", "clock"}}, a.connKind, func(i int) {
			a.connKind, a.connFocus, a.connConfirm = i, "", false
		})
		ui.Row(c).Grow(1).Gap(8).Padding(0, 13).Height(38).Radius(10).Background(pal.chip).AlignItems(ui.Center).Children(func() {
			symbol(c, "search", 16)
			ui.TextInput(c, a.search.Ptr()).Placeholder(a.tr("搜索主机、进程或代理链")).Label(a.tr("搜索主机、进程或代理链")).
				Grow(1).Border(0, ui.Transparent).Background(ui.Transparent).FontSize(13)
		})
		if a.connKind == 0 && len(a.metrics.Get().Connections) > 0 {
			if a.connConfirm {
				cancel := actionBtn(c, "conn-cancel-all", a.tr("取消"), pal)
				if cancel.Clicked() {
					a.connConfirm = false
				}
				ok := primaryBtn(c, "conn-ok-all", a.tr("确认关闭"), pal)
				if ok.Clicked() {
					a.connConfirm = false
					a.closeConnection("")
				}
			} else {
				all := actionBtn(c, "conn-close-all", a.tr("关闭全部"), pal)
				if all.Clicked() {
					a.connConfirm = true
				}
			}
		}
	})
	data := a.metrics.Get()
	rows := data.Connections
	if a.connKind == 1 {
		rows = data.Closed
	}
	list := connection.Filter(rows, a.search.Get())
	ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
		if len(list) == 0 {
			a.emptyView(c, pal, "link", a.tr("暂无匹配连接"))
			return
		}
		for _, conn := range list {
			conn := conn
			ui.Column(c).Gap(8).Background(pal.chip).Radius(12).Margin(0, 0, 7, 0).Padding(12, 14).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, conn.Host()).FontSize(15).FontWeight(600).Grow(1).SingleLine()
					ui.Text(c, "↑ "+formatBytes(conn.Upload)).FontSize(13).TextColor(violet)
					ui.Text(c, "↓ "+formatBytes(conn.Download)).FontSize(13).TextColor(mint)
					detail := actionBtn(c, "conn-detail-"+conn.ID, a.tr("详情"), pal)
					if detail.Clicked() {
						if a.connFocus == conn.ID {
							a.connFocus = ""
						} else {
							a.connFocus = conn.ID
						}
					}
					if a.connKind == 0 {
						closeBtn := actionBtn(c, "conn-close-"+conn.ID, a.tr("关闭"), pal)
						if closeBtn.Clicked() {
							a.closeConnection(conn.ID)
						}
					}
				})
				ui.Text(c, strings.TrimSpace(conn.Metadata.Process+"   "+strings.ToUpper(conn.Metadata.Network)+"   "+strings.Join(conn.Chains, " → "))).
					FontSize(13).TextColor(pal.textMuted).SingleLine()
				if a.connFocus == conn.ID {
					for _, pair := range [][2]string{
						{a.tr("规则"), conn.Rule + "  " + conn.RulePayload},
						{a.tr("目的地"), conn.Metadata.DestinationIP + "  " + conn.Metadata.DestinationPort + " · " + conn.Metadata.Network},
						{a.tr("来源"), conn.Metadata.SourceIP + "  " + conn.Metadata.SourcePort},
						{a.tr("进程"), conn.Metadata.ProcessPath},
						{a.tr("开始时间"), conn.Start},
					} {
						ui.Row(c).Gap(10).Children(func() {
							ui.Text(c, pair[0]).FontSize(13).TextColor(pal.textMuted)
							ui.Text(c, pair[1]).FontSize(13).TextColor(pal.text).Grow(1).SingleLine()
						})
					}
				}
			})
		}
	})
}
