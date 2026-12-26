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

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/lucide"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Run(platform, endpoint string, management func() func()) {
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

func page(platform, endpoint string, management func() func()) {
	var router func()
	if management != nil {
		router = management()
	}
	managing := ui.NewSignal(false)
	address, secret := ui.NewSignal(endpoint), ui.NewSignal("")
	current := ui.NewSignal[*session](nil)
	invalid := ui.NewSignal("")
	busy := func() bool {
		a := current.Get()
		return a != nil && a.busy.Get()
	}
	problem := func() string {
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
		managing.Set(false)
		secret.Set("")
		invalid.Set("")
	}
	connect := func() {
		if busy() {
			return
		}
		cancel()
		client, err := controller.New(address.Peek(), secret.Peek())
		if err != nil {
			invalid.Set(err.Error())
			return
		}
		a := newSession(client)
		current.Set(a)
		a.refresh(nil)
	}
	online := ui.NewMemo(func() bool {
		a := current.Get()
		return a != nil && a.data.Get() != nil
	})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
		ui.Column().Style(body, s.MaxWidth(func() float32 {
			if online.Get() {
				return 880
			}
			return 440
		}), s.Gap(12)).Children(func() {
			ui.Row().Style(row, s.NoShrink(true)).Children(func() {
				ui.Icon(lucide.Activity()).Style(s.Width(26), s.Height(26), s.TextColor(s.Palette.Success))
				ui.Text("YumeBox").Style(s.FontSize(23), s.FontWeight(700))
				ui.Show(func() bool { return router == nil || !online.Get() || !narrow() }, func() {
					ui.Text(platform).Style(muted)
				})
				ui.Show(online, func() {
					ui.Spacer()
					if router != nil {
						ui.Show(managing, func() {
							ui.Button("返回面板").OnClick(func() { managing.Set(false) })
						}, func() {
							ui.Button("路由器服务").OnClick(func() { managing.Set(true) })
						})
					}
					ui.Button("断开").OnClick(disconnect)
				})
			})
			ui.Show(func() bool { return problem() != "" }, func() {
				ui.Text(problem).Style(s.TextColor(s.Palette.Danger))
			})
			ui.Show(online, func() {
				a := current.Peek()
				secret.Set("")
				go a.poll(ui.Current())
				ui.Show(managing, func() {
					scrollPage(func() { ui.Column().Style(card).Children(router) })
				}, func() { a.navigation() })
			}, func() {
				scrollPage(func() {
					if router != nil {
						ui.Column().Style(card).Children(router)
					}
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
	})
}
