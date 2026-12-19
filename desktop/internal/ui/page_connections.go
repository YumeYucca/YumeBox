// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/connection"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) connections() {
	kind := ui.NewSignal(0)
	focus := ui.NewSignal("")
	confirm := ui.NewSignal(false)
	ui.Row().Style(row).Children(func() {
		a.tabBar([]navigationItem{{"活动中", "activity"}, {"已关闭", "clock"}}, kind.Get, func(i int) { kind.Set(i); focus.Set(""); confirm.Set(false) })
		ui.Row().Style(row, stretch, s.Padding(0, 13), s.Height(40), s.Radius(14), s.Background(sheet)).Children(func() {
			symbol("search", 16)
			ui.TextInput(a.search).Placeholder(a.tr("搜索主机、进程或代理链")).Style(stretch, s.BorderWidth(0), s.Background(s.Transparent))
		})
		ui.Show(func() bool { return kind.Get() == 0 && len(a.metrics.Get().Connections) > 0 }, func() {
			ui.Show(confirm, func() {
				action(a.tr("取消"), func() { confirm.Set(false) })
				action(a.tr("确认关闭"), func() { a.closeConnection(""); confirm.Set(false) }).Style(s.TextColor(s.Hex("#cc5062"))).Disabled(a.busy)
			}, func() { action(a.tr("关闭全部"), func() { confirm.Set(true) }) })
		})
	})
	list := ui.NewMemoFunc(func() []connection.Record {
		data := a.metrics.Get()
		rows := data.Connections
		if kind.Get() == 1 {
			rows = data.Closed
		}
		return connection.Filter(rows, a.search.Get())
	}, nil)
	ui.Show(func() bool { return len(list.Get()) == 0 }, func() { a.emptyView("link", a.tr("暂无匹配连接")) })
	ui.List(list, func(c connection.Record) string { return c.ID }, func(c connection.Record, _ ui.ListRow) {
		ui.Column().Style(stretch, s.Gap(8), s.Background(sheet), s.Radius(15), s.Margin(0, 0, 7, 0), s.Padding(13, 16)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Text(c.Host()).Style(s.FontSize(15), s.FontWeight(s.Semibold), stretch, s.SingleLine(true))
				ui.Text("↑ "+formatBytes(c.Upload)).Style(muted, s.TextColor(violet))
				ui.Text("↓ "+formatBytes(c.Download)).Style(muted, s.TextColor(mint))
				action(a.tr("详情"), func() {
					if focus.Peek() == c.ID {
						focus.Set("")
					} else {
						focus.Set(c.ID)
					}
				})
				ui.Show(func() bool { return kind.Get() == 0 }, func() { action(a.tr("关闭"), func() { a.closeConnection(c.ID) }) })
			})
			ui.Text(strings.TrimSpace(c.Metadata.Process+"   "+strings.ToUpper(c.Metadata.Network)+"   "+strings.Join(c.Chains, " → "))).Style(muted, s.SingleLine(true))
			ui.Show(func() bool { return focus.Get() == c.ID }, func() {
				line(a.tr("规则"), c.Rule+"  "+c.RulePayload)
				line(a.tr("目的地"), c.Metadata.DestinationIP+"  "+c.Metadata.DestinationPort+" · "+c.Metadata.Network)
				line(a.tr("来源"), c.Metadata.SourceIP+"  "+c.Metadata.SourcePort)
				line(a.tr("进程"), c.Metadata.ProcessPath)
				line(a.tr("开始时间"), c.Start)
			})
		})
	}).Style(stretch)
}
