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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/connectivity"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
	dashboard.SettingsGroup(pal, "运行状态", "", func() {
		ui.Column().Style(s.Padding(12, 0), s.Gap(8)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					ui.Show(func() bool { return version.Get() != "" }, func() {
						ui.Text(func() string { return "内核版本  " + version.Get() }).Style(s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
					})
					ui.Text(a.client.Endpoint()).Style(muted, s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				})
				ui.Button("刷新").Disabled(a.busy).OnClick(func() { a.refresh(nil); readVersion() })
			})
			ui.Row().Style(row).Children(func() {
				ui.Text(func() string { return "内存 " + traffic.FormatBytes(a.metrics.Get().Memory) }).Style(muted)
				ui.Text(func() string { return fmt.Sprintf("%d 个活动连接", len(a.metrics.Get().Connections)) }).Style(muted)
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
				problem.Set(err.Error())
				return
			}
			if len(answers) == 0 {
				result.Set("没有匹配的 DNS 记录")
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
	dashboard.SettingsGroup(dashboard.Colors(ui.Current().Theme().Dark), "DNS 查询", "", func() {
		ui.Column().Style(s.Padding(12, 0), s.Gap(8)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.TextInput(name).Placeholder("example.org").OnSubmit(lookup).Label("查询域名").Disabled(loading).Style(s.Grow(1), s.MinWidth(125), s.Height(36))
				ui.Row().Style(s.Gap(8), s.NoShrink(true)).Children(func() {
					ui.Select(kind, []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS"}).Label("记录类型").Disabled(loading).Style(s.MinWidth(100), s.Width(100), s.Height(36))
					ui.PrimaryButton(func() string {
						if loading.Get() {
							return "查询中"
						}
						return "查询"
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

// Tie each delayed response to the exact controller and route that started it.
// Changing tabs keeps the samples. Changing controllers cancels the old tasks.
func watchChecks(h *dashboard.Home, current ui.Reader[*session]) {
	type route struct {
		session *session
		path    dashboard.Route
	}
	ui.Watch(func() route { return route{current.Get(), h.Route()} }, func(r, _ route) {
		a := r.session
		h.HomeDelay.Set(nil)
		h.LastChecks.Set(dashboard.History{})
		if a == nil || !dashboard.CanProbeNode(r.path.Node) {
			return
		}
		node := proxy.Member(r.path.Node)
		view := ui.Current()
		ctx, cancel := context.WithCancel(a.ctx)
		ui.OnCleanup(cancel)
		h.LastChecks.Set(dashboard.History{Remote: true, ExitPending: true})
		go func() {
			ip := connectivity.ExitAddress(ctx, 0)
			view.Post(func() {
				if ctx.Err() != nil {
					return
				}
				next := h.LastChecks.Peek()
				next.Exit = ip
				next.ExitPending = false
				h.LastChecks.Set(next)
			})
		}()
		ui.Watch(h.NodeRev.Get, func(_, _ int) {
			probe, stop := context.WithCancel(ctx)
			ui.OnCleanup(stop)
			h.HomeDelay.Set(nil)
			go func() {
				ms := a.client.Probe(probe, node)
				view.Post(func() {
					if probe.Err() == nil {
						h.HomeDelay.Set(&ms)
					}
				})
			}()
		})
		for i := range connectivity.Services {
			ui.Watch(func() int { return h.CheckRev.Get()[i] }, func(_, _ int) {
				probe, stop := context.WithCancel(ctx)
				ui.OnCleanup(stop)
				next := h.LastChecks.Peek()
				next.Delays[i] = dashboard.Delays{}
				h.LastChecks.Set(next)
				go func() {
					for range connectivity.SampleCount {
						if probe.Err() != nil {
							return
						}
						ms := a.client.ProbeService(probe, node, i)
						view.Post(func() {
							if probe.Err() != nil {
								return
							}
							next := h.LastChecks.Peek()
							next.Delays[i].Add(ms)
							h.LastChecks.Set(next)
						})
						select {
						case <-probe.Done():
							return
						case <-time.After(750 * time.Millisecond):
						}
					}
				}()
			})
		}
	})
}
