// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"strconv"
	"strings"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/features/settings"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"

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

func (a *workspace) renderNetwork(c *ui.Context, pal *palette) {
	d := a.settings.network
	if d == nil {
		d = a.newNetworkSettings()
		a.settings.network = d
	}
	cfg := a.cfg.Peek()
	modes := []string{model.System, model.CoreOnly}
	if a.tunAvailable(cfg.Kernel) {
		modes = append(modes, model.Tun)
	} else if d.network == model.Tun {
		d.network = model.CoreOnly
	}

	save := func() {
		current := a.cfg.Peek()
		previous := current
		n, err := settings.ParsePort(d.port)
		if err != nil {
			a.problem.Set(err.Error())
			a.settings.toast = err.Error()
			a.invalidate()
			return
		}
		if d.network == model.Tun && !a.tunAvailable(a.cfg.Peek().Kernel) {
			a.problem.Set(a.tr("当前内核不支持 TUN"))
			a.settings.toast = a.tr("当前内核不支持 TUN")
			a.invalidate()
			return
		}
		currentLogin := a.openAtLogin
		openAtLogin := d.login
		next := a.preferences()
		next.UpdateOnStart, next.Notify, next.Restart = d.updateOnStart, d.notify, d.restart
		next.Network, next.Port = d.network, n
		next.UserAgent = strings.TrimSpace(d.userAgent)
		if next.Network == model.Tun {
			size, err := settings.ParseMTU(d.mtu)
			if err != nil {
				a.problem.Set(err.Error())
				a.settings.toast = err.Error()
				a.invalidate()
				return
			}
			name := strings.TrimSpace(d.tunName)
			if name == "" {
				name = "Yume"
			}
			next.Tunnel = model.TunnelSettings{
				Name: name, IPv6: d.ipv6, DNS: d.dns, Stack: d.stack, MTU: size,
				AutoRoute: d.autoRoute, StrictRoute: d.strictRoute, AutoRedirect: d.autoRedirect,
				DNSMode: d.dnsMode, FakeIPRange: current.Tunnel.FakeIPRange, FakeIPRange6: current.Tunnel.FakeIPRange6,
			}
		}
		next.Tray, next.AutoStart, next.DisableOverrides = d.tray, d.auto, d.disabled
		a.run("保存设置", func(ctx context.Context) (completion, error) {
			if err := a.settingsSvc.Save(ctx, next, currentLogin, openAtLogin); err != nil {
				return nil, err
			}
			return func() {
				a.openAtLogin = openAtLogin
				a.cfg.Set(next)
				a.theme(next)
				a.settings.toast = "设置已保存"
				a.invalidate()
				shouldRestart := a.local.Peek().Phase == engine.Running && !a.local.Peek().Preview &&
					(previous.Kernel != next.Kernel || previous.Network != next.Network || previous.Port != next.Port ||
						previous.Tunnel != next.Tunnel || previous.DisableOverrides != next.DisableOverrides)
				if shouldRestart {
					a.start(false)
					a.notice.Set("设置已保存，正在应用")
				} else {
					a.notice.Set("设置已保存，网络选项在下次启动或重载时生效")
				}
			}, nil
		})
	}

	settingsGroup(c, pal, "", "", func() {
		settingRow(c, pal, a.tr("保存更改"), a.tr("保存后按需重启内核以应用网络设置"), func() {
			saveBtn := buttonElement(c, "save-network", a.tr("保存设置"), "", true, 30, 8, false, pal).Disabled(a.busy.Get())
			if saveBtn.Clicked() {
				save()
			}
		})
	})

	settingsGroup(c, pal, a.tr("运行模式"), "", func() {
		settingRow(c, pal, a.tr("运行模式"), "", func() {
			popup(c, "network-mode", &d.network, modes, a.tr, 180, pal)
		})
		settingRow(c, pal, a.tr("混合端口"), "", func() {
			textField(c, "port", &d.port, "7890", 96, pal)
		})
		settingRow(c, pal, a.tr("自定义 User-Agent"), "", func() {
			textField(c, "ua", &d.userAgent, a.tr("自定义 User-Agent"), 260, pal)
		})
	})

	if d.network == model.Tun {
		settingsGroup(c, pal, "TUN", "", func() {
			settingRow(c, pal, a.tr("虚拟网卡"), "", func() {
				textField(c, "tun-name", &d.tunName, "Yume", 150, pal)
			})
			settingRow(c, pal, a.tr("栈"), "", func() {
				popup(c, "tun-stack", &d.stack, []string{"gvisor", "mixed", "system"}, func(v string) string {
					return map[string]string{"gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
				}, 130, pal)
			})
			settingRow(c, pal, "MTU", "", func() {
				textField(c, "mtu", &d.mtu, "1500", 80, pal)
			})
			settingRow(c, pal, a.tr("DNS 模式"), "", func() {
				popup(c, "dns-mode", &d.dnsMode, []string{"redir-host", "fake-ip"}, func(v string) string {
					if v == "fake-ip" {
						return "FakeIP"
					}
					return "RedirHost"
				}, 130, pal)
			})
			settingRow(c, pal, a.tr("TUN 选项"), "", func() {
				ui.Row(c).Gap(14).Wrap().AlignItems(ui.Center).Children(func() {
					toggle(c.Key("auto-route"), &d.autoRoute, pal)
					ui.Text(c, a.tr("自动路由")).FontSize(12.5).TextColor(pal.textMuted)
					toggle(c.Key("strict-route"), &d.strictRoute, pal)
					ui.Text(c, a.tr("严格路由")).FontSize(12.5).TextColor(pal.textMuted)
					toggle(c.Key("auto-redirect"), &d.autoRedirect, pal)
					ui.Text(c, a.tr("自动重定向")).FontSize(12.5).TextColor(pal.textMuted)
					toggle(c.Key("tun-ipv6"), &d.ipv6, pal)
					ui.Text(c, "IPv6").FontSize(12.5).TextColor(pal.textMuted)
					toggle(c.Key("tun-dns"), &d.dns, pal)
					ui.Text(c, "DNS · 53").FontSize(12.5).TextColor(pal.textMuted)
				})
			})
		})
	}

	settingsGroup(c, pal, a.tr("启动与行为"), "", func() {
		settingRow(c, pal, a.tr("登录系统时启动 YumeBox"), "", func() {
			toggle(c.Key("login"), &d.login, pal)
		})
		settingRow(c, pal, a.tr("打开应用时自动启动当前配置"), "", func() {
			toggle(c.Key("auto-start"), &d.auto, pal)
		})
		settingRow(c, pal, a.tr("打开应用时更新当前订阅"), "", func() {
			toggle(c.Key("update-start"), &d.updateOnStart, pal)
		})
		settingRow(c, pal, a.tr("内核异常退出后尝试重启（最多 3 次）"), "", func() {
			toggle(c.Key("restart"), &d.restart, pal)
		})
		settingRow(c, pal, a.tr("通知本机内核状态变化"), "", func() {
			toggle(c.Key("notify"), &d.notify, pal)
		})
		settingRow(c, pal, a.tr("关闭窗口后驻留托盘"), "", func() {
			toggle(c.Key("tray"), &d.tray, pal)
		})
		settingRow(c, pal, a.tr("禁用所有覆写"), "", func() {
			toggle(c.Key("no-overrides"), &d.disabled, pal)
		})
		if a.host.ProxyPending() && a.local.Peek().Endpoint == "" {
			settingRow(c, pal, a.tr("检测到遗留系统代理"), "", func() {
				b := actionBtn(c, "restore-proxy", a.tr("恢复系统代理"), pal).Disabled(a.busy.Get())
				if b.Clicked() {
					a.run("恢复系统代理", func(ctx context.Context) (completion, error) {
						return func() { a.notice.Set("已完成恢复检查") }, a.host.RestoreProxy(ctx)
					})
				}
			})
		}
	})
}

func (a *workspace) settingsExternalPage(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, a.tr("外部控制器"), a.tr("连接成功后暂停本机代理，断开时恢复之前的运行模式。"), func() {
		settingRow(c, pal, a.tr("控制器地址"), "", func() {
			in := textField(c, "address", a.address.Ptr(), a.tr("控制器地址"), 300, pal)
			in.OnChange(func() { a.secret.Set("") })
		})
		settingRow(c, pal, a.tr("访问密钥"), "", func() {
			secureField(c, "secret", a.secret.Ptr(), a.tr("访问密钥"), 300, pal)
		})
	})
	a.backendList(c, pal)
	ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
		a.keyActions(c, pal, func() string {
			ctl, err := controller.New(a.address.Peek(), "")
			if err != nil {
				return ""
			}
			return secrets.ControllerKey(ctl.Endpoint())
		}, a.secret)
	})
	if a.remote.Get() {
		settingsGroup(c, pal, "", "", func() {
			settingRow(c, pal, a.tr("已连接"), a.connected.Get(), func() {
				b := primaryBtn(c, "attach-switch", a.tr("切换后端"), pal).Disabled(a.busy.Get())
				if b.Clicked() {
					a.attachRemote()
				}
				d := actionBtn(c, "detach", a.tr("断开远端"), pal).Disabled(a.busy.Get())
				if d.Clicked() {
					a.detach()
				}
			})
		})
	} else {
		ui.Row(c).Children(func() {
			b := primaryBtn(c, "attach", a.tr("连接外部控制器"), pal).Disabled(a.busy.Get())
			if b.Clicked() {
				a.attachRemote()
			}
		})
	}
}

func (a *workspace) settingsAboutPage(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, "", "", func() {
		settingRow(c, pal, a.tr("内核"), "", func() {
			ui.Text(c, a.kernelLabel()).FontSize(13).TextColor(pal.textMuted)
		})
		settingRow(c, pal, a.tr("界面"), "", func() {
			ui.Text(c, "MyGo Native UI · 1.0.0-beta.14").FontSize(13).TextColor(pal.textMuted)
		})
		settingRow(c, pal, a.tr("许可"), "", func() {
			ui.Text(c, "AGPL-3.0-only").FontSize(13).TextColor(pal.textMuted)
		})
		settingRow(c, pal, "YumeBox", "", func() {
			ui.Text(c, "0.1.0").FontSize(13).TextColor(pal.textMuted)
		})
	})
}
