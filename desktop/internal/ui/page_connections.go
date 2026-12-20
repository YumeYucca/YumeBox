// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/connection"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) connections(pal *palette) {
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		a.tabBar(pal, []navigationItem{{"活动中", "activity"}, {"已关闭", "clock"}}, a.connKind, func(i int) {
			a.connKind, a.connFocus, a.connConfirm = i, "", false
		})
		ui.Row().Style(s.Grow(1), s.Gap(8), s.Padding(0, 13), s.Height(38), s.Radius(10), s.Background(pal.chip), s.Align(s.Center)).Children(func() {
			symbol("search", 16)
			ui.TextInput(a.search).Placeholder(a.tr("搜索主机、进程或代理链")).Label(a.tr("搜索主机、进程或代理链")).
				Style(s.Grow(1), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent), s.FontSize(fontPx(13)))
		})
		if a.connKind == 0 && len(a.metrics.Get().Connections) > 0 {
			if a.connConfirm {
				cancel := actionBtn("conn-cancel-all", a.tr("取消"), pal)
				cancel.OnClick(func() {
					a.connConfirm = false
				})
				ok := primaryBtn("conn-ok-all", a.tr("确认关闭"), pal)
				ok.OnClick(func() {
					a.connConfirm = false
					a.closeConnection("")
				})
			} else {
				all := actionBtn("conn-close-all", a.tr("关闭全部"), pal)
				all.OnClick(func() {
					a.connConfirm = true
				})
			}
		}
	})
	data := a.metrics.Get()
	rows := data.Connections
	if a.connKind == 1 {
		rows = data.Closed
	}
	list := connection.Filter(rows, a.search.Get())
	if len(list) == 0 {
		scene, key := emptySceneInbox, "connections-active"
		if a.search.Get() != "" {
			scene = emptySceneSearch
		} else if a.connKind == 1 {
			scene, key = emptySceneDone, "connections-closed"
		}
		a.emptyStateFill(pal, pal.card, key, scene, a.tr("暂无匹配连接"), "", nil)
		return
	}
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		for _, conn := range list {
			conn := conn
			ui.Column().Style(s.Gap(8), s.Background(pal.chip), s.Radius(12), s.Margin(0, 0, 7, 0), s.Padding(12, 14)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(conn.Host()).Style(s.FontSize(fontPx(15)), s.FontWeight(600), s.Grow(1), s.SingleLine(true))
					ui.Text("↑ "+formatBytes(conn.Upload)).Style(s.FontSize(fontPx(13)), s.TextColor(violet))
					ui.Text("↓ "+formatBytes(conn.Download)).Style(s.FontSize(fontPx(13)), s.TextColor(mint))
					detail := actionBtn("conn-detail-"+conn.ID, a.tr("详情"), pal)
					detail.OnClick(func() {
						if a.connFocus == conn.ID {
							a.connFocus = ""
						} else {
							a.connFocus = conn.ID
						}
					})
					if a.connKind == 0 {
						closeBtn := actionBtn("conn-close-"+conn.ID, a.tr("关闭"), pal)
						closeBtn.OnClick(func() {
							a.closeConnection(conn.ID)
						})
					}
				})
				ui.Text(strings.TrimSpace(conn.Metadata.Process+"   "+strings.ToUpper(conn.Metadata.Network)+"   "+strings.Join(conn.Chains, " → "))).
					Style(s.FontSize(13), s.TextColor(pal.textMuted), s.SingleLine(true))
				if a.connFocus == conn.ID {
					for _, pair := range [][2]string{
						{a.tr("规则"), conn.Rule + "  " + conn.RulePayload},
						{a.tr("目的地"), conn.Metadata.DestinationIP + "  " + conn.Metadata.DestinationPort + " · " + conn.Metadata.Network},
						{a.tr("来源"), conn.Metadata.SourceIP + "  " + conn.Metadata.SourcePort},
						{a.tr("进程"), conn.Metadata.ProcessPath},
						{a.tr("开始时间"), conn.Start},
					} {
						ui.Row().Style(s.Gap(10)).Children(func() {
							ui.Text(pair[0]).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
							ui.Text(pair[1]).Style(s.FontSize(fontPx(13)), s.TextColor(pal.text), s.Grow(1), s.SingleLine(true))
						})
					}
				}
			})
		}
	})
}
