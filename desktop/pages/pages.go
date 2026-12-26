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
	"log"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/locale"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Run(platform, endpoint string, management *Router) {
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

func page(platform, endpoint string, management *Router) {
	ui.Current().SetThemes(dashboard.Colors(false).Theme(), dashboard.Colors(true).Theme())
	var router *routerView
	pageName := ui.NewSignal("首页")
	address, secret := ui.NewSignal(endpoint), ui.NewSignal("")
	current := ui.NewSignal[*session](nil)
	invalid := ui.NewSignal("")
	busy := func() bool {
		a := current.Get()
		return a != nil && a.busy.Get()
	}
	problem := func() string {
		if router != nil && router.failure.Get() != "" {
			return router.failure.Get()
		}
		if a := current.Get(); a != nil {
			return a.err.Get()
		}
		return invalid.Get()
	}
	cancel := func() {
		if a := current.Peek(); a != nil {
			a.cancel()
			current.Set(nil)
		}
	}
	ui.OnCleanup(cancel)
	disconnect := func() {
		cancel()
		secret.Set("")
		invalid.Set("")
	}
	connect := func() {
		if busy() {
			return
		}
		cancel()
		var client *controller.Client
		var err error
		if management != nil {
			client, err = controller.NewLuCI(management.Endpoint, management.Token)
		} else {
			client, err = controller.New(address.Peek(), secret.Peek())
		}
		if err != nil {
			invalid.Set(err.Error())
			return
		}
		a := newSession(client)
		current.Set(a)
		a.refresh(nil)
	}
	if management != nil {
		router = newRouter(management, func(running bool) {
			cancel()
			if running {
				connect()
			}
		})
	}
	online := ui.NewMemo(func() bool {
		a := current.Get()
		return a != nil && a.data.Get() != nil
	})

	ui.Watch(problem, func(msg, _ string) {
		if router == nil && msg != "" && !online.Get() {
			pageName.Set("配置")
		}
	})
	ui.Watch(online.Get, func(ready, _ bool) {
		if ready {
			secret.Set("")
			if router == nil {
				pageName.Set("首页")
			}
			go current.Peek().poll(ui.Current())
		}
	})
	configure := func() { pageName.Set("配置") }
	confirmed := ui.NewMemo(func() *session {
		if online.Get() {
			return current.Get()
		}
		return nil
	})
	data := ui.NewMemo(func() *proxy.Snapshot {
		if a := confirmed.Get(); a != nil {
			return a.data.Get()
		}
		return nil
	})
	empty := new(traffic.Metrics)
	metrics := ui.NewMemo(func() *traffic.Metrics {
		if a := confirmed.Get(); a != nil {
			return a.metrics.Get()
		}
		return empty
	})
	tr := func(k string) string {
		if router != nil && k == "请先启动内核、预览节点或连接远程控制器" {
			return "请先启动内核"
		}
		return locale.Text("Zh", k)
	}
	pal := dashboard.Colors(ui.Current().Theme().Dark)

	home := dashboard.Home{
		Platform: platform, Tr: tr, PaneWidth: paneWidth, Online: online.Get, Configure: configure, Problem: problem, Data: data, Metrics: metrics,
		Route: func() dashboard.Route {
			if a := confirmed.Get(); a != nil {
				return dashboard.CurrentRoute(data.Get(), a.group.Get())
			}
			return dashboard.Route{}
		},
		Source: func() dashboard.Source {
			if router != nil {
				st := router.state.Get()
				label := "Mihomo Alpha"
				if active, ok := router.library().Current(); ok {
					label = active.Name
				}
				if !st.Configured {
					label = "请先导入配置"
				}
				return dashboard.Source{Icon: "folder", Label: label, Configured: st.Configured}
			}
			label := address.Get()
			if a := confirmed.Get(); a != nil {
				label = a.client.Endpoint()
			} else if busy() {
				label = "正在连接…"
			}
			return dashboard.Source{Icon: "server", Label: label, Configured: true}
		},
		LastChecks: ui.NewSignal(dashboard.History{}), HideExit: ui.NewSignal(true),
		CheckRev: ui.NewSignal(dashboard.Revisions{}), NodeRev: ui.NewSignal(0), HomeDelay: ui.NewSignal[*int](nil),
	}
	homeView := home.Mount(pal)
	watchChecks(&home, confirmed)
	config := func() {
		scrollPage(func() {
			if router != nil {
				router.settings(pal)
				ui.DynamicOn(confirmed.Get, func(a *session) {
					if a != nil {
						a.coreTools()
					}
				})
				return
			}
			ui.Show(online, func() {
				a := confirmed.Peek()
				ui.Row().Style(row).Children(func() {
					ui.Text("外部控制器").Style(heading)
					ui.Spacer()
					ui.Button("断开").OnClick(disconnect)
				})
				a.coreTools()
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
						ui.PrimaryButton("连接控制器").Style(s.Width(s.Fill), s.Height(38)).OnClick(connect)
					})
				})
				ui.Text("密钥只在当前页面使用。跨域连接时，请在控制器上允许此页面的来源。").Style(muted)
			})
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(pal.Frame), s.Padding(8), s.Align(s.Center)).Children(func() {
		dashboard.WindowPane(pal).Style(s.Width(s.Fill)).Children(func() {
			header(pal, tr, pageName, confirmed, data, busy, configure, connect, disconnect, router)
			ui.Show(func() bool { return problem() != "" }, func() {
				ui.Text(problem).Style(s.TextColor(pal.Danger), s.Padding(4, 18), s.Width(s.Fill))
			})
			ui.Show(func() bool { a := confirmed.Get(); return a != nil && a.pollError.Get() != "" }, func() {
				ui.Text(func() string {
					if a := confirmed.Get(); a != nil {
						return a.pollError.Get()
					}
					return ""
				}).Style(s.TextColor(pal.Attention), s.Padding(4, 18))
			})
			ui.Column().Style(body, s.MaxWidth(1200), s.AlignSelf(s.Center)).Children(func() {
				ui.DynamicOn(pageName.Get, func(name string) {
					if name == "首页" {
						scrollPage(homeView)
						return
					}
					if name == "配置" && router != nil {
						ui.Column().Style(body, s.Padding(0, 18, 18, 18)).Children(func() { router.profiles(pal, tr) })
						return
					}
					ui.Column().Style(body, s.Padding(10, 18, 18, 18), s.Gap(10)).Children(func() {
						if name == "配置" || name == "设置" {
							config()
							return
						}
						ui.DynamicOn(confirmed.Get, func(a *session) {
							if a == nil {
								if router != nil {
									router.offline(pal, name, configure)
									return
								}
								config()
								return
							}
							switch name {
							case "代理":
								a.proxiesPage()
							case "资源":
								a.resourcesPage()
							case "规则":
								a.rulesPage()
							case "连接":
								a.connectionsPage()
							case "日志":
								a.logsPage()
							}
						})
					})
				})
			})
		})
	})
	if router != nil {
		router.dialogs(pal)
		router.run("status")
	}
}
