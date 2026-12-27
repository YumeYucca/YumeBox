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
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var bindExitPrivacy func(string, *ui.Signal[bool])

func (a *session) coreTools() {
	ctx := a.pageContext()
	version := ui.NewSignal("")
	loading := ui.NewSignal(false)
	readVersion := func() {
		if loading.Peek() {
			return
		}
		loading.Set(true)
		var value string
		a.run(ctx, func(ctx context.Context) error {
			var err error
			value, err = a.client.Version(ctx)
			return err
		}, func(err error) {
			loading.Set(false)
			if err != nil {
				value = ""
			}
			version.Set(value)
		})
	}
	readVersion()
	pal := dashboard.Colors(ui.Current().Theme().Dark)
	dashboard.SettingsGroup(pal, a.tr("运行状态"), "", func() {
		ui.Column().Style(s.Padding(12, 0), s.Gap(8)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					ui.Show(func() bool { return version.Get() != "" }, func() {
						ui.Text(func() string { return a.tr("内核版本") + "  " + version.Get() }).Style(s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
					})
					ui.Text(a.client.Endpoint()).Style(muted, s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				})
				ui.Button(a.tr("刷新")).Disabled(a.busy).OnClick(func() { a.refresh(nil); readVersion() })
			})
			ui.Row().Style(row).Children(func() {
				ui.Text(func() string { return a.tr("内存") + " " + traffic.FormatBytes(a.metrics.Get().Memory) }).Style(muted)
				ui.Text(func() string { return fmt.Sprintf(a.tr("%d 个活动连接"), len(a.metrics.Get().Connections)) }).Style(muted)
			})
		})
	})
	a.dnsLookup(ctx)
}

// Query the connected core only when requested. Changing tabs cancels the read.
func (a *session) dnsLookup(ctx context.Context) {
	name, kind := ui.NewSignal(""), ui.NewSignal("A")
	loading := ui.NewSignal(false)
	result, problem := ui.NewSignal(""), ui.NewSignal("")
	clear := func() { result.Set(""); problem.Set("") }
	ui.Watch(func() [2]string { return [2]string{name.Get(), kind.Get()} }, func(_, _ [2]string) { clear() })
	lookup := func() {
		if loading.Peek() {
			return
		}
		host, record := name.Peek(), kind.Peek()
		clear()
		loading.Set(true)
		var answers []controller.DNSAnswer
		a.run(ctx, func(ctx context.Context) error {
			var err error
			answers, err = a.client.QueryDNS(ctx, host, record)
			return err
		}, func(err error) {
			loading.Set(false)
			if err != nil {
				problem.Set(controller.Message(err, a.tr))
				return
			}
			if len(answers) == 0 {
				result.Set(a.tr("没有匹配的 DNS 记录"))
				return
			}
			labels := map[uint16]string{1: "A", 2: "NS", 5: "CNAME", 15: "MX", 16: "TXT", 28: "AAAA"}
			var lines []string
			for _, ans := range answers {
				label := labels[ans.Type]
				if label == "" {
					label = fmt.Sprintf("TYPE%d", ans.Type)
				}
				lines = append(lines, fmt.Sprintf("%s  %s  ·  TTL %d s", label, ans.Data, ans.TTL))
			}
			result.Set(strings.Join(lines, "\n"))
		})
	}
	dashboard.SettingsGroup(dashboard.Colors(ui.Current().Theme().Dark), a.tr("DNS 查询"), "", func() {
		ui.Column().Style(s.Padding(12, 0), s.Gap(8)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.TextInput(name).Placeholder("example.org").OnSubmit(lookup).Label(a.tr("查询域名")).Disabled(loading).Style(s.Grow(1), s.MinWidth(125), s.Height(36))
				ui.Row().Style(s.Gap(8), s.NoShrink(true)).Children(func() {
					ui.Select(kind, []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS"}).Label(a.tr("记录类型")).Disabled(loading).Style(s.MinWidth(100), s.Width(100), s.Height(36))
					ui.PrimaryButton(func() string {
						if loading.Get() {
							return a.tr("查询中")
						}
						return a.tr("查询")
					}).Disabled(loading).OnClick(lookup).Style(s.Width(72), s.Height(36))
				})
			})
			ui.Show(func() bool { return problem.Get() != "" }, func() {
				ui.Text(problem).Style(s.TextColor(s.Palette.Danger))
			})
			ui.Show(func() bool { return result.Get() != "" }, func() {
				ui.Text(result).Style(s.Width(s.Fill), s.FontSize(13))
			})
		})
	})
}

// The checks belong to the connected workspace, even while another tab is open.
func watchChecks(h *dashboard.Home, current ui.Reader[*session]) {
	ui.Watch(current.Get, func(a, _ *session) {
		if a == nil {
			h.HomeDelay.Set(nil)
			h.LastChecks.Set(dashboard.History{})
			return
		}
		a.monitor.WatchHome(h)
	})
}
