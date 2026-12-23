// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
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
	stack, mtu, port, userAgent          string
	ipv6                                 bool
	auto, updateOnStart, notify, restart bool
	login, tray                          bool
}

func (a *workspace) newNetworkSettings() *networkSettingsDraft {
	current := a.cfg.Peek()
	return &networkSettingsDraft{
		stack: current.Tunnel.Stack, mtu: strconv.Itoa(current.Tunnel.MTU), ipv6: current.Tunnel.IPv6,
		port: strconv.Itoa(current.Port), userAgent: current.UserAgent, auto: current.AutoStart,
		updateOnStart: current.UpdateOnStart, notify: current.Notify, restart: current.Restart,
		login: current.OpenAtLogin, tray: current.Tray,
	}
}

func (a *workspace) syncNetworkDraft() *networkSettingsDraft {
	d := a.settings.network
	if d == nil {
		d = a.newNetworkSettings()
		a.settings.network = d
	}
	cfg := a.cfg.Peek()
	next := cfg
	next.OpenAtLogin = d.login
	next.UpdateOnStart, next.Notify, next.Restart = d.updateOnStart, d.notify, d.restart
	if port, err := settings.ParsePort(d.port); err == nil {
		next.Port = port
	}
	next.UserAgent = strings.TrimSpace(d.userAgent)
	next.Tray, next.AutoStart = d.tray, d.auto
	if a.tunAvailable(cfg.Kernel) {
		next.Tunnel.IPv6, next.Tunnel.Stack = d.ipv6, d.stack
		if size, err := settings.ParseMTU(d.mtu); err == nil {
			next.Tunnel.MTU = size
		}
	}
	if next != cfg {
		if next.Port != cfg.Port || (model.UsesTun(a.activeNetwork()) && next.Tunnel != cfg.Tunnel) {
			a.settings.networkRestart = true
		}
		a.cfg.Set(next)
		a.scheduleSettingsSave()
	}
	return d
}

func (a *workspace) saveNetworkDraft() {
	a.syncNetworkDraft()
}

func (a *workspace) networkNumber(pal *palette, key string, draft *string, placeholder string, parse func(string) (int, error)) {
	value := ui.NewSignal(*draft)
	ui.Column().Style(s.Gap(4), s.Align(s.End)).Children(func() {
		textField(key, value, placeholder, 120, pal, func() {
			*draft = value.Peek()
			a.saveNetworkDraft()
		})
		ui.Dynamic(func() {
			if _, err := parse(value.Get()); err != nil {
				ui.Text(a.tr(err.Error())).Style(s.FontSize(fontPx(12)), s.TextColor(pal.danger))
			}
		})
	})
}

func (a *workspace) systemProxyPage(pal *palette) {
	d := a.syncNetworkDraft()
	settingsGroup(pal, "", "", func() {
		label := a.tr("系统代理")
		settingRow(pal, label, a.tr("系统代理和 TUN 可同时开启。关闭两者后，内核继续运行。"), func() {
			a.networkSwitch(model.System, label)
		})
	})
	settingsGroup(pal, a.tr("端口与标识"), "", func() {
		settingRow(pal, a.tr("监听端口"), a.tr("系统代理、混合端口等统一使用此端口"), func() {
			a.networkNumber(pal, "port", &d.port, "7890", settings.ParsePort)
		})
		settingRow(pal, "User-Agent", a.tr("拉取订阅时使用的标识"), func() {
			textField("ua", &d.userAgent, "mihomo/v1.0", 240, pal, a.saveNetworkDraft)
		})
	})
}

func (a *workspace) tunnelPage(pal *palette) {
	d := a.syncNetworkDraft()
	cfg := a.cfg.Peek()
	settingsGroup(pal, "", "", func() {
		label := a.tr("虚拟网卡")
		settingRow(pal, label, a.tr("TUN 模式需要管理员权限或内核服务"), func() {
			a.networkSwitch(model.Tun, label)
		})
		settingRow(pal, a.tr("内核服务"), "", func() {
			actionBtn("manage-service", a.tr("管理内核服务"), pal).OnClick(func() {
				a.settings.selectPage("kernel")
			})
		})
	})
	if a.tunAvailable(cfg.Kernel) {
		settingsGroup(pal, "", "", func() {
			settingRow(pal, a.tr("栈"), "", func() {
				popup("tun-stack", &d.stack, []string{"gvisor", "mixed", "system"}, func(v string) string {
					return map[string]string{"gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
				}, 130, pal)
			})
			settingRow(pal, "MTU", "", func() {
				a.networkNumber(pal, "mtu", &d.mtu, "1500", settings.ParseMTU)
			})
			settingRow(pal, "IPv6", "", func() {
				a.switchControl("tun-ipv6", d.ipv6, "IPv6", func(on bool) { d.ipv6 = on; a.saveNetworkDraft() })
			})
		})
	} else {
		settingsGroup(pal, a.tr("虚拟网卡"), "", func() {
			settingRow(pal, a.tr("当前内核不支持 TUN"), "", nil)
		})
	}
}

func (a *workspace) settingsStartupPage(pal *palette) {
	d := a.syncNetworkDraft()
	settingsGroup(pal, "", "", func() {
		type row struct {
			title, detail string
			value         *bool
			key           string
		}
		rows := []row{
			{a.tr("开机启动"), a.tr("登录系统时启动 YumeBox"), &d.login, "login"},
			{a.tr("启动时连接"), a.tr("启动后自动启动内核"), &d.auto, "auto"},
			{a.tr("启动时更新订阅"), a.tr("启动时检查订阅更新"), &d.updateOnStart, "update"},
			{a.tr("崩溃后重启"), a.tr("内核异常退出时自动重启"), &d.restart, "restart"},
			{a.tr("状态通知"), a.tr("显示状态变化通知"), &d.notify, "notify"},
			{a.tr("关闭后驻留托盘"), a.tr("关闭窗口时保留托盘图标"), &d.tray, "tray"},
		}
		for _, item := range rows {
			item := item
			settingRow(pal, item.title, item.detail, func() {
				a.switchControl("startup-"+item.key, *item.value, item.title, func(on bool) {
					*item.value = on
					a.saveNetworkDraft()
				})
			})
		}
	})
}

func (a *workspace) controllerPage(pal *palette) {
	settingsGroup(pal, a.tr("外部控制器"), "", func() {
		settingRow(pal, a.tr("地址"), "", func() {
			textField("address", a.address, a.tr("地址"), 300, pal, func() { a.secret.Set("") })
		})
		settingRow(pal, a.tr("密钥"), "", func() {
			secureField("secret", a.secret, a.tr("密钥"), 300, pal)
		})
	})
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		a.keyActions(pal, func() string {
			ctl, err := controller.New(a.address.Peek(), "")
			if err != nil {
				return ""
			}
			return secrets.ControllerKey(ctl.Endpoint())
		}, a.secret)
	})
	ui.Row().Style(s.Gap(12), s.Wrap(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
		if a.remote.Get() {
			label := a.tr("已连接") + " · " + a.connected.Get()
			ui.Text(label).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(label)
			sw := primaryBtn("attach-switch", a.tr("切换后端"), pal).Disabled(a.blocked(runtimeChange))
			sw.OnClick(func() { a.attachRemote() })
			detach := actionBtn("detach", a.tr("断开远端"), pal).Disabled(a.blocked(runtimeChange))
			detach.OnClick(func() { a.detach() })
			return
		}
		attach := primaryBtn("attach", a.tr("连接外部控制器"), pal).Disabled(a.blocked(runtimeChange))
		attach.OnClick(func() { a.attachRemote() })
	})
	a.backendList(pal)
}

func (a *workspace) settingsAboutPage(pal *palette) {
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("内核"), "", func() {
			ui.Text(a.kernelLabel()).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
		settingRow(pal, a.tr("界面"), "", func() {
			ui.Text("MyGo · Lobe MyGo").Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
		settingRow(pal, a.tr("许可"), "", func() {
			ui.Text("AGPL-3.0-only").Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
		settingRow(pal, "YumeBox", "", func() {
			ui.Text("0.1.0").Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		})
	})
}
