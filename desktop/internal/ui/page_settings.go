// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/features/settings"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type networkSettingsDraft struct {
	network, stack, dnsMode, tunName, mtu, port, userAgent string
	ipv6, dns, autoRoute, strictRoute, autoRedirect        bool
	auto, updateOnStart, notify, restart, login, tray      bool
	disabled                                               bool
}

func (a *workspace) newNetworkSettings() *networkSettingsDraft {
	current := a.cfg.Peek()
	d := &networkSettingsDraft{
		network: current.Network, ipv6: current.Tunnel.IPv6, dns: current.Tunnel.DNS,
		stack: current.Tunnel.Stack, mtu: strconv.Itoa(current.Tunnel.MTU),
		tunName: current.Tunnel.Name, dnsMode: current.Tunnel.DNSMode,
		autoRoute: current.Tunnel.AutoRoute, strictRoute: current.Tunnel.StrictRoute,
		autoRedirect: current.Tunnel.AutoRedirect, port: strconv.Itoa(current.Port),
		userAgent: current.UserAgent, auto: current.AutoStart, updateOnStart: current.UpdateOnStart,
		notify: current.Notify, restart: current.Restart, login: a.openAtLogin,
		tray: current.Tray, disabled: current.DisableOverrides,
	}
	if !a.tunAvailable(current.Kernel) && current.Network == model.Tun {
		d.network = model.CoreOnly
	}
	return d
}

func (a *workspace) syncNetworkDraft() *networkSettingsDraft {
	d := a.settings.network
	if d == nil {
		d = a.newNetworkSettings()
		a.settings.network = d
	}
	cfg := a.cfg.Peek()
	if !a.tunAvailable(cfg.Kernel) && d.network == model.Tun {
		d.network = model.CoreOnly
	}
	if d.login != a.openAtLogin {
		if !a.settings.loginPending {
			a.settings.loginBefore = a.openAtLogin
			a.settings.loginPending = true
		}
		a.openAtLogin = d.login
		a.scheduleSettingsSave()
	}
	next := cfg
	next.UpdateOnStart, next.Notify, next.Restart = d.updateOnStart, d.notify, d.restart
	next.Network = d.network
	if port, err := settings.ParsePort(d.port); err == nil {
		next.Port = port
	}
	next.UserAgent = strings.TrimSpace(d.userAgent)
	next.Tray, next.AutoStart, next.DisableOverrides = d.tray, d.auto, d.disabled
	if next.Network == model.Tun {
		if size, err := settings.ParseMTU(d.mtu); err == nil {
			name := strings.TrimSpace(d.tunName)
			if name == "" {
				name = "Yume"
			}
			next.Tunnel = model.TunnelSettings{
				Name: name, IPv6: d.ipv6, DNS: d.dns, Stack: d.stack, MTU: size,
				AutoRoute: d.autoRoute, StrictRoute: d.strictRoute, AutoRedirect: d.autoRedirect,
				DNSMode: d.dnsMode, FakeIPRange: cfg.Tunnel.FakeIPRange, FakeIPRange6: cfg.Tunnel.FakeIPRange6,
			}
		}
	}
	if next != cfg {
		if next.Network != cfg.Network || next.Port != cfg.Port || next.Tunnel != cfg.Tunnel || next.DisableOverrides != cfg.DisableOverrides {
			a.settings.networkRestart = true
		}
		a.cfg.Set(next)
		a.scheduleSettingsSave()
	}
	return d
}

func (a *workspace) settingsNetworkPage(pal *palette) {
	d := a.syncNetworkDraft()
	cfg := a.cfg.Peek()
	modes := []string{model.System, model.CoreOnly}
	if a.tunAvailable(cfg.Kernel) {
		modes = append(modes, model.Tun)
	}

	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("模式"), "", func() {
			popup("network-mode", &d.network, modes, a.tr, 180, pal)
		})
		settingRow(pal, a.tr("端口"), "", func() {
			textField("port", &d.port, "7890", 96, pal)
		})
		settingRow(pal, "User-Agent", "", func() {
			textField("ua", &d.userAgent, "User-Agent", 260, pal)
		})
	})

	if d.network == model.Tun {
		settingsGroup(pal, "TUN", "", func() {
			settingRow(pal, a.tr("网卡名"), "", func() {
				textField("tun-name", &d.tunName, "Yume", 150, pal)
			})
			settingRow(pal, a.tr("栈"), "", func() {
				popup("tun-stack", &d.stack, []string{"gvisor", "mixed", "system"}, func(v string) string {
					return map[string]string{"gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
				}, 130, pal)
			})
			settingRow(pal, "MTU", "", func() {
				textField("mtu", &d.mtu, "1500", 80, pal)
			})
			settingRow(pal, "DNS", "", func() {
				popup("dns-mode", &d.dnsMode, []string{"redir-host", "fake-ip"}, func(v string) string {
					if v == "fake-ip" {
						return "FakeIP"
					}
					return "RedirHost"
				}, 130, pal)
			})
			settingRow(pal, a.tr("选项"), "", func() {
				ui.Row().Style(s.Gap(14), s.Wrap(true), s.Align(s.Center)).Children(func() {
					toggle(&d.autoRoute, pal)
					ui.Text(a.tr("自动路由")).Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
					toggle(&d.strictRoute, pal)
					ui.Text(a.tr("严格路由")).Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
					toggle(&d.autoRedirect, pal)
					ui.Text(a.tr("自动重定向")).Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
					toggle(&d.ipv6, pal)
					ui.Text("IPv6").Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
					toggle(&d.dns, pal)
					ui.Text("DNS · 53").Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
				})
			})
		})
	}
}

func (a *workspace) settingsStartupPage(pal *palette) {
	d := a.syncNetworkDraft()
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("开机启动"), "", func() {
			toggle(&d.login, pal)
		})
		settingRow(pal, a.tr("启动时连接"), "", func() {
			toggle(&d.auto, pal)
		})
		settingRow(pal, a.tr("启动时更新订阅"), "", func() {
			toggle(&d.updateOnStart, pal)
		})
		settingRow(pal, a.tr("崩溃后重启"), "", func() {
			toggle(&d.restart, pal)
		})
		settingRow(pal, a.tr("状态通知"), "", func() {
			toggle(&d.notify, pal)
		})
		settingRow(pal, a.tr("关闭后驻留托盘"), "", func() {
			toggle(&d.tray, pal)
		})
		settingRow(pal, a.tr("禁用覆写"), "", func() {
			toggle(&d.disabled, pal)
		})
		if a.host.ProxyPending() && a.local.Peek().Endpoint == "" {
			settingRow(pal, a.tr("遗留系统代理"), "", func() {
				b := actionBtn("restore-proxy", a.tr("恢复系统代理"), pal).Disabled(a.busy)
				b.OnClick(func() {
					a.run("恢复系统代理", func(ctx context.Context) (completion, error) {
						return func() { a.notice.Set("已完成恢复检查") }, a.host.RestoreProxy(ctx)
					})
				})
			})
		}
	})
}

func (a *workspace) settingsExternalPage(pal *palette) {
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("地址"), "", func() {
			in := textField("address", a.address, a.tr("地址"), 300, pal)
			in.OnChange(func() { a.secret.Set("") })
		})
		settingRow(pal, a.tr("密钥"), "", func() {
			secureField("secret", a.secret, a.tr("密钥"), 300, pal)
		})
	})
	a.backendList(pal)
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		a.keyActions(pal, func() string {
			ctl, err := controller.New(a.address.Peek(), "")
			if err != nil {
				return ""
			}
			return secrets.ControllerKey(ctl.Endpoint())
		}, a.secret)
	})
	if a.remote.Get() {
		settingsGroup(pal, "", "", func() {
			settingRow(pal, a.tr("已连接"), a.connected.Get(), func() {
				b := primaryBtn("attach-switch", a.tr("切换后端"), pal).Disabled(a.busy)
				b.OnClick(func() {
					a.attachRemote()
				})
				d := actionBtn("detach", a.tr("断开远端"), pal).Disabled(a.busy)
				d.OnClick(func() {
					a.detach()
				})
			})
		})
	} else {
		ui.Row().Children(func() {
			b := primaryBtn("attach", a.tr("连接外部控制器"), pal).Disabled(a.busy)
			b.OnClick(func() {
				a.attachRemote()
			})
		})
	}
}

func (a *workspace) settingsAboutPage(pal *palette) {
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("内核"), "", func() {
			ui.Text(a.kernelLabel()).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
		settingRow(pal, a.tr("界面"), "", func() {
			ui.Text("MyGo Native UI · 1.0.0-beta.14").Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
		settingRow(pal, a.tr("许可"), "", func() {
			ui.Text("AGPL-3.0-only").Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
		settingRow(pal, "YumeBox", "", func() {
			ui.Text("0.1.0").Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
	})
}
