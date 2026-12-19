// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"strconv"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/backup"
	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"
	"github.com/YumeYucca/YumeBox-Desktop/internal/override"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) settings() {
	current := a.cfg.Peek()
	draft := a.appearanceDraft(current)
	if !a.tunAvailable(current.Kernel) && current.Network == platform.Tun {
		current.Network = platform.CoreOnly
	}
	network := ui.NewSignal(current.Network)
	ipv6 := ui.NewSignal(current.Tunnel.IPv6)
	dns := ui.NewSignal(current.Tunnel.DNS)
	stack := ui.NewSignal(current.Tunnel.Stack)
	mtu := ui.NewSignal(strconv.Itoa(current.Tunnel.MTU))
	if current.AccessMode == "" {
		current.AccessMode = override.AccessAll
	}
	accessMode := ui.NewSignal(current.AccessMode)
	accessList := ui.NewSignal(current.AccessList)
	port := ui.NewSignal(strconv.Itoa(current.Port))
	auto := ui.NewSignal(current.AutoStart)
	updateOnStart := ui.NewSignal(current.UpdateOnStart)
	notify := ui.NewSignal(current.Notify)
	restart := ui.NewSignal(current.Restart)
	login := ui.NewSignal(a.openAtLogin)

	tray := ui.NewSignal(current.Tray)
	disabled := ui.NewSignal(current.DisableOverrides)
	ui.Row().Style(row).Children(func() {
		a.settingsNavigation()
		ui.Show(func() bool { tab := a.settingsTab.Get(); return tab == "网络与运行" || tab == "主题与首页" }, func() {
			primary(a.tr("保存设置"), func() {
				n, err := strconv.Atoi(port.Peek())
				if err != nil || n < 1 || n > 65535 {
					a.problem.Set("端口范围为 1–65535")
					return
				}
				if network.Peek() == platform.Tun {
					if !a.tunAvailable(a.cfg.Peek().Kernel) {
						a.problem.Set(a.tr("当前内核不支持 TUN"))
						return
					}
					if _, err := override.AccessRules(accessMode.Peek(), accessList.Peek()); err != nil {
						a.problem.Set(err.Error())
						return
					}
				}
				currentLogin := a.openAtLogin
				openAtLogin := login.Peek()
				next := draft.apply(a.preferences())
				next.AccessMode, next.AccessList = accessMode.Peek(), accessList.Peek()
				next.UpdateOnStart, next.Notify, next.Restart = updateOnStart.Peek(), notify.Peek(), restart.Peek()
				next.Network, next.Port = network.Peek(), n
				if next.Network == platform.Tun {
					size, err := strconv.Atoi(mtu.Peek())
					if err != nil || size < 1280 || size > 9000 {
						a.problem.Set("TUN MTU 范围为 1280–9000")
						return
					}
					next.Tunnel = storage.TunnelSettings{IPv6: ipv6.Peek(), DNS: dns.Peek(), Stack: stack.Peek(), MTU: size}
				}
				next.Tray, next.AutoStart, next.DisableOverrides = tray.Peek(), auto.Peek(), disabled.Peek()
				pic, data := draft.art.Peek(), draft.data
				a.run("保存设置", func(context.Context) (completion, error) {
					if len(data) > 0 {
						path, err := backup.SaveWallpaper(a.db.Root, data)
						if err != nil {
							return nil, err
						}
						next.Wallpaper = path
					}
					previous := currentLogin
					if previous != openAtLogin {
						if err := mygo.App.SetOpenAtLogin(openAtLogin); err != nil {
							return nil, err
						}
					}
					if e := a.db.Save("settings", next); e != nil {
						if previous != openAtLogin {
							_ = mygo.App.SetOpenAtLogin(previous)
						}
						return nil, e
					}
					return func() {
						a.openAtLogin = openAtLogin
						a.cfg.Set(next)
						a.theme(next)
						if next.Source == "system" {
							a.wallWatch.stamp = wallpaperStamp{}
							a.wallWatch.next = time.Time{}
						}
						a.picture.Set(pic)
						a.notice.Set("设置已保存，网络选项在下次启动或重载时生效")
					}, nil
				})
			}).Disabled(a.busy)
		})
	})
	ui.DynamicOn(a.settingsTab.Get, func(tab string) {
		ui.ScrollView().Style(stretch, s.Gap(14), pageIn).Children(func() {
			switch tab {
			case "网络与运行":
				ui.Column().Style(card).Children(func() {

					ui.Row().Style(row).Children(func() {
						ui.Text(a.tr("运行模式"))
						modes := []string{platform.System, platform.CoreOnly}
						if a.tunAvailable(a.cfg.Peek().Kernel) {
							modes = append(modes, platform.Tun)
						} else if network.Peek() == platform.Tun {
							network.Set(a.cfg.Peek().Network)
						}
						ui.SelectNamed(network, modes, a.tr).Style(stretch, selectStyle)
						ui.Text(a.tr("混合端口"))
						ui.TextInput(port).Style(s.Width(85))
					})
					ui.Show(func() bool { return network.Get() == platform.Tun }, func() {
						ui.Row().Style(row).Children(func() {
							ui.Select(stack, []string{"gvisor", "mixed", "system"}).Style(stretch)
							ui.Text("MTU")
							ui.TextInput(mtu).Style(s.Width(80))
							ui.Switch(ipv6, "IPv6")
							ui.Switch(dns, "DNS · 53")
						})
						ui.Text(a.tr("启动时请求系统授权。仅接管当前用户的流量。DNS 仅处理进入虚拟网卡的 53 端口请求。")).Style(muted)
						a.accessEditor(accessMode, accessList)
					})
					ui.Switch(login, a.tr("登录系统时启动 YumeBox"))
					ui.Switch(updateOnStart, a.tr("打开应用时更新当前订阅"))
					ui.Switch(restart, a.tr("内核异常退出后尝试重启（最多 3 次）"))
					ui.Switch(notify, a.tr("通知本机内核状态变化"))
					ui.Switch(auto, a.tr("打开应用时自动启动当前配置"))
					ui.Switch(tray, a.tr("关闭窗口后驻留托盘"))
					ui.Switch(disabled, a.tr("禁用所有覆写"))
					if a.core.Proxy.Pending() && a.local.Peek().Endpoint == "" {
						action(a.tr("恢复系统代理"), func() {
							a.run("恢复系统代理", func(ctx context.Context) (completion, error) {
								return func() { a.notice.Set("已完成恢复检查") }, a.core.Proxy.Restore(ctx)
							})
						})
					}
				})

			case "内核管理":
				a.kernelCard()
			case "主题与首页":
				a.appearance(draft)
			case "外部控制器":
				ui.Column().Style(card).Children(func() {

					ui.Text(a.tr("连接成功后暂停本机代理，断开时恢复之前的运行模式。")).Style(muted)
					a.backendList()
					ui.TextInput(a.address).OnChange(func() { a.secret.Set("") }).Label(a.tr("控制器地址")).Style(input)
					ui.TextInput(a.secret).Password(true).Placeholder(a.tr("访问密钥")).Style(input)
					ui.Row().Style(row).Children(func() {
						a.keyActions(func() string {
							c, err := controller.New(a.address.Peek(), "")
							if err != nil {
								return ""
							}
							return controllerKey(c.Endpoint())
						}, a.secret)
					})
					ui.Show(a.remote, func() {
						ui.Text(a.connected).Style(muted)
						action(a.tr("切换后端"), a.attachRemote).Disabled(a.busy)
						action(a.tr("断开远端"), a.detach).Disabled(a.busy)
					}, func() { action(a.tr("连接外部控制器"), a.attachRemote).Disabled(a.busy) })
				})

			case "网络自动化":
				a.wifiCard()
			case "备份与恢复":
				a.backupCard()
			case "关于":
				ui.Column().Style(card).Children(func() {
					ui.Text("YumeBox Desktop · 0.1.0").Style(sectionTitle)
					line(a.tr("内核"), a.kernelLabel())
					line(a.tr("界面"), "MyGo Native UI · 1.0.0-beta.14")
					line(a.tr("许可"), "AGPL-3.0-only")
				})

			}
		})
	})
}
