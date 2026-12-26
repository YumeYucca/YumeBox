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

// Package pages hosts YumeBox's browser UI without the native desktop services.
package pages

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/lucide"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Run(platform, endpoint string, management func()) {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "YumeBox · " + platform,
			Content: ui.View(func() { page(platform, endpoint, management) }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

var (
	card = s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(18), s.Gap(14), s.Radius(16),
		s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1))
	row     = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Wrap(true))
	heading = s.Of(s.FontWeight(650), s.FontSize(16))
	muted   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
)

func page(platform, endpoint string, management func()) {
	address, secret := ui.NewSignal(endpoint), ui.NewSignal("")
	data := ui.NewSignal[*proxy.Snapshot](nil)
	busy, problem := ui.NewSignal(false), ui.NewSignal("")
	var current *session
	disconnect := func() {
		if current != nil {
			current.cancel()
			current = nil
		}
		data.Set(nil)
		secret.Set("")
		busy.Set(false)
		problem.Set("")
	}
	ui.OnCleanup(func() {
		if current != nil {
			current.cancel()
		}
	})
	connect := func() {
		if busy.Peek() {
			return
		}
		client, err := controller.New(address.Peek(), secret.Peek())
		if err != nil {
			problem.Set(err.Error())
			return
		}
		if current != nil {
			current.cancel()
		}
		ctx, cancel := context.WithCancel(context.Background())
		current = &session{ctx: ctx, cancel: cancel, client: client, data: data, busy: busy, err: problem}
		current.refresh(nil)
	}
	online := ui.NewMemo(func() bool { return data.Get() != nil })
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(24, 16), s.Background(s.Palette.Background)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.MaxWidth(func() float32 {
			if online.Get() {
				return 880
			}
			return 440
		}), s.Gap(16)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Icon(lucide.Activity()).Style(s.Width(26), s.Height(26), s.TextColor(s.Palette.Success))
				ui.Text("YumeBox").Style(s.FontSize(23), s.FontWeight(700))
				ui.Text(platform).Style(muted)
				ui.Show(online, func() {
					ui.Spacer()
					ui.Button("断开").OnClick(disconnect)
				})
			})
			if management != nil {
				ui.Column().Style(card).Children(management)
			}
			ui.Show(func() bool { return problem.Get() != "" }, func() {
				ui.Text(problem).Style(s.TextColor(s.Palette.Danger))
			})
			ui.Show(online, func() {
				current.dashboard()
			}, func() {
				ui.Column().Style(card).Children(func() {
					ui.Text("连接外部控制器").Style(heading)
					ui.Text("Mihomo 控制器地址").Style(muted)
					ui.TextInput(address).Label("控制器地址").Style(s.Width(s.Fill), s.Height(38)).Disabled(busy).OnChange(disconnect)
					ui.Text("访问密钥").Style(muted)
					ui.TextInput(secret).Password(true).Placeholder("未设置密钥时留空").OnSubmit(connect).Label("访问密钥").Disabled(busy).Style(s.Width(s.Fill), s.Height(38))
					ui.Show(func() bool { return controller.IsCleartextRemote(address.Get()) }, func() {
						ui.Text("HTTP 会明文传输密钥，请仅在可信网络使用。").Style(s.TextColor(s.Palette.Warning))
					})
					ui.Show(busy, func() {
						ui.Button("取消连接").Style(s.Width(s.Fill), s.Height(38)).OnClick(disconnect)
					}, func() {
						ui.PrimaryButton("连接").Style(s.Width(s.Fill), s.Height(38)).OnClick(connect)
					})
				})
				ui.Text("密钥只在当前页面使用。跨域连接时，请在控制器上允许此页面的来源。").Style(muted)
			})
		})
	})
}

func (a *session) dashboard() {
	ui.Row().Style(row).Children(func() {
		ui.Text(a.client.Endpoint()).Style(muted, s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		ui.Button("刷新").Disabled(a.busy).OnClick(func() { a.refresh(nil) })
	})
	metrics := ui.NewSignal(new(traffic.Metrics))
	problem := ui.NewSignal("")
	go a.poll(ui.Current(), metrics, problem)
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("实时流量").Style(heading)
			ui.Text(func() string {
				m := metrics.Get()
				if problem.Get() != "" || m.Sampled.IsZero() {
					return ""
				}
				return fmt.Sprintf("%d 个活动连接", len(m.Connections))
			}).Style(muted, s.MarginLeft(s.AutoMargin))
		})
		ui.Show(func() bool { return problem.Get() != "" }, func() {
			ui.Text(problem).Style(s.TextColor(s.Palette.Danger))
		}, func() {
			ui.Row().Style(row).Children(func() {
				for _, down := range []bool{true, false} {
					ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
						ui.Text(func() string {
							m := metrics.Get()
							if down {
								return "↓ " + traffic.FormatBytes(m.Down) + "/s"
							}
							return "↑ " + traffic.FormatBytes(m.Up) + "/s"
						}).Style(heading)
						ui.Text(func() string {
							m := metrics.Get()
							if down {
								return "累计下载  " + traffic.FormatBytes(m.DownloadTotal)
							}
							return "累计上传  " + traffic.FormatBytes(m.UploadTotal)
						}).Style(muted)
					})
				}
			})
			width := func() float32 { return max(1, min(880, ui.Current().Size().Get().Width-32)-38) }
			dashboard.TrafficPlot(metrics, width, 12, "实时流量", "暂无流量数据")
		})
	})
	ui.Dynamic(func() { a.proxies(a.data.Get()) })
}

func (a *session) proxies(snapshot *proxy.Snapshot) {
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("运行模式").Style(heading, s.Grow(1))
			for _, mode := range []struct{ key, label string }{{"rule", "规则"}, {"global", "全局"}, {"direct", "直连"}} {
				if strings.EqualFold(snapshot.Mode, mode.key) {
					ui.PrimaryButton(mode.label).Disabled(true)
				} else {
					ui.Button(mode.label).Disabled(a.busy).OnClick(func() {
						a.refresh(func(ctx context.Context) error { return a.client.SetMode(ctx, mode.key) })
					})
				}
			}
		})
		ui.Text("代理组").Style(heading)
		if len(snapshot.Groups) == 0 {
			ui.Text("暂无代理组").Style(muted)
		}
		for _, name := range snapshot.Groups {
			group := snapshot.Proxies[name]
			ui.Row().Style(row).Children(func() {
				ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				if !strings.EqualFold(group.Type, "Selector") || len(group.All) == 0 {
					ui.Text(group.Now).Style(muted, s.SingleLine(true), s.Ellipsis("…"))
					return
				}
				selected := ui.NewSignal(group.Now)
				ui.Select(selected, func() []string {
					members := make([]string, len(group.All))
					for i, n := range group.All {
						members[i] = string(n)
					}
					return members
				}).Label(name).Disabled(a.busy).Style(s.Width(220), s.MaxWidth(s.Fill))
				ui.Watch(selected.Get, func(node, _ string) {
					if node != group.Now {
						selected.Set(group.Now)
						a.refresh(func(ctx context.Context) error { return a.client.SelectProxy(ctx, name, node) })
					}
				})
			})
		}
	})
}
