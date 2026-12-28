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

package ui

import (
	"net"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/settings"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/resources"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type networkSettingsDraft struct {
	mtu, port             string
	tunnel                model.TunnelSettings
	proxy                 model.SystemProxySettings
	allowLAN              bool
	auto, notify, restart bool
	login, silent, tray   bool
}

func (a *workspace) newNetworkSettings() *networkSettingsDraft {
	current := a.cfg.Peek()
	var mtu string
	if current.Tunnel.MTU != 0 {
		mtu = strconv.Itoa(current.Tunnel.MTU)
	}
	return &networkSettingsDraft{
		tunnel: current.Tunnel, proxy: current.Proxy, mtu: mtu,
		port: strconv.Itoa(current.Port), allowLAN: current.AllowLAN,
		auto: current.AutoStart, notify: current.Notify, restart: current.Restart,
		login: current.OpenAtLogin, silent: current.SilentStart, tray: current.Tray,
	}
}

func (a *workspace) ensureNetworkDraft() *networkSettingsDraft {
	d := a.settings.network
	if d == nil {
		d = a.newNetworkSettings()
		a.settings.network = d
	}
	return d
}

func (a *workspace) saveNetworkDraft() {
	d := a.ensureNetworkDraft()
	cfg := a.cfg.Peek()
	next := cfg
	next.OpenAtLogin = d.login
	next.SilentStart = d.silent
	next.AllowLAN = d.allowLAN
	next.Notify, next.Restart = d.notify, d.restart
	if port, err := settings.ParsePort(d.port); err == nil {
		next.Port = port
	}
	if mtu, err := settings.ParseMTU(d.mtu); err == nil {
		d.tunnel.MTU = mtu
	}
	next.Tunnel, next.Proxy = d.tunnel, d.proxy
	next.Tray, next.AutoStart = d.tray, d.auto
	if next != cfg {
		if next.Port != cfg.Port || next.AllowLAN != cfg.AllowLAN {
			a.settings.networkRestart = true
		}
		if next.Proxy != cfg.Proxy {
			a.settings.proxyPending = true
		}
		if next.Tunnel != cfg.Tunnel {
			a.settings.tunnelPending = true
		}
		a.cfg.Set(next)
		a.scheduleSettingsSave()
	}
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

func (a *workspace) overrideSwitch(pal *palette, key, title string, field func(*model.Overrides) *bool) func() bool {
	enabled := func() bool {
		cfg := a.cfg.Get()
		return *field(&cfg.Overrides)
	}
	label := a.tr(title)
	settingRow(pal, label, "", func() {
		value := NewSignal(enabled())
		ui.Watch(enabled, func(on, _ bool) { value.Set(on) })
		a.switchSignal("override-"+key, value, label, func(on bool) {
			next := a.cfg.Peek()
			*field(&next.Overrides) = on
			a.cfg.Set(next)
			a.settings.networkRestart = true
			a.scheduleSettingsSave()
		}).Disabled(a.blocked(runtimeChange))
	})
	return enabled
}

func (a *workspace) systemProxyPage(pal *palette) {
	d := a.ensureNetworkDraft()
	settingsGroup(pal, "", "", func() {
		label := a.tr("系统代理")
		settingRow(pal, label, a.tr("系统代理和 TUN 可同时开启。关闭两者后，内核继续运行。"), func() {
			a.networkSwitch(model.System, label)
		})
	})
	a.proxyOptions(pal, d)
	settingsGroup(pal, "", "", func() {
		portOverride := a.overrideSwitch(pal, "port", "覆写混合端口", func(o *model.Overrides) *bool { return &o.Port })
		ui.Show(portOverride, func() {
			settingRow(pal, a.tr("混合端口"), "", func() {
				a.networkNumber(pal, "port", &d.port, "7890", settings.ParsePort)
			})
		})
		lanOverride := a.overrideSwitch(pal, "lan", "覆写局域网访问", func(o *model.Overrides) *bool { return &o.LAN })
		ui.Show(lanOverride, func() {
			lanDetail := a.tr("允许局域网内其他设备通过本机代理端口连接")
			if ips := localLANAddresses(); len(ips) > 0 {
				port := a.local.Peek().Port
				if port > 0 {
					lanDetail += " · " + net.JoinHostPort(ips[0], strconv.Itoa(port))
				}
			}
			lanLabel := a.tr("允许局域网连接")
			settingRow(pal, lanLabel, lanDetail, func() {
				a.switchControl("proxy-allow-lan", d.allowLAN, lanLabel, func(on bool) {
					d.allowLAN = on
					a.saveNetworkDraft()
				})
			})
		})
		a.overrideSwitch(pal, "mode", "覆写路由模式", func(o *model.Overrides) *bool { return &o.Mode })
	})
}

func localLANAddresses() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(iface.Name)
		if strings.HasPrefix(name, "tun") || strings.HasPrefix(name, "utun") ||
			strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "veth") ||
			strings.HasPrefix(name, "virbr") || strings.HasPrefix(name, "br-") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, ip.String())
		}
	}
	return out
}

func (a *workspace) tunnelPage(pal *palette) {
	d := a.ensureNetworkDraft()
	settingsGroup(pal, "", "", func() {
		label := a.tr("虚拟网卡")
		settingRow(pal, label, "", func() {
			a.networkSwitch(model.Tun, label)
		})
	})
	settingsGroup(pal, "", "", func() {
		a.overrideSwitch(pal, "tun", "覆写 TUN 开关", func(o *model.Overrides) *bool { return &o.Tun })
		a.overrideSwitch(pal, "tunnel", "覆写 TUN 参数", func(o *model.Overrides) *bool { return &o.Tunnel })
	})
	ui.Show(func() bool { return a.cfg.Get().Overrides.Tunnel }, func() { a.tunnelOptions(pal, d) })
}

func (a *workspace) settingsStartupPage(pal *palette) {
	d := a.ensureNetworkDraft()
	settingsGroup(pal, "", "", func() {
		type row struct {
			title, detail string
			value         *bool
			key           string
		}
		rows := []row{
			{a.tr("开机启动"), a.tr("登录系统时启动 YumeBox"), &d.login, "login"},
			{a.tr("静默启动"), a.tr("启动时隐藏主窗口，直接驻留托盘"), &d.silent, "silent"},
			{a.tr("启动时连接"), a.tr("启动时恢复系统代理和 TUN。关闭后，启用 TUN 的配置需手动启动。"), &d.auto, "auto"},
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
	if ep := a.cfg.Peek().ControllerAddress; ep != "" && !a.secretEdited && a.secret.Peek() == "" && a.secretLoaded != ep {
		a.after(0, a.loadControllerSecret)
	}
	label := a.tr("控制其他 Mihomo 实例")
	connecting := func() bool { return !a.remote.Get() && a.running(remoteTask) }
	invalid := func() bool { return a.cfg.Get().ControllerAddress == "" }
	settingsGroup(pal, "", a.tr("连接成功后暂停本机代理，断开时恢复之前的运行模式。"), func() {
		settingRow(pal, label, a.tr("通过外部控制器获取和切换节点，查看连接与流量。不会开放本机控制接口。"), func() {
			selected := NewSignal(a.remote.Peek())
			sw := a.switchSignal("external-controller", selected, label, func(on bool) {
				selected.Set(a.remote.Peek())
				if on {
					a.attachRemote()
				} else {
					a.detach()
				}
			})
			ui.Watch(func() bool { return a.remote.Get() || a.running(remoteTask) }, func(on, _ bool) {
				selected.Set(on)
				sw.Repaint()
			})
			sw.Disabled(func() bool {
				return a.running(runtimeChange) || (!a.remote.Get() && invalid())
			})
		})
	})
	settingsGroup(pal, "", a.tr("访问密钥优先保存在系统钥匙串中。开启后，修改地址或密钥会自动重连。"), func() {
		settingRow(pal, a.tr("控制器地址"), "", func() {
			textField("address", a.address, "http://127.0.0.1:9090", 300, pal, a.controllerAddressChanged).Disabled(connecting)
		})
		settingRow(pal, a.tr("访问密钥"), "", func() {
			secureField("secret", a.secret, a.tr("访问密钥"), 300, pal, a.controllerSecretChanged).Disabled(connecting)
		})
	})
	ui.Dynamic(func() {
		if controller.IsCleartextRemote(a.address.Get()) {
			ui.Text(a.tr("当前控制器地址使用明文 HTTP，密钥和数据可能在网络中暴露，建议改用 HTTPS 或 SSH 隧道。")).Style(
				s.FontSize(fontPx(12.5)), s.TextColor(pal.attention), s.LineHeight(1.4), s.Padding(0, 4),
			)
		}
	})
	ui.Dynamic(func() {
		message := a.controllerError.Get()
		color := pal.danger
		if a.running(remoteTask) {
			message, color = "正在连接外部控制器", pal.textMuted
		} else if endpoint := a.connected.Get(); endpoint != "" {
			message, color = a.tr("已连接")+" · "+endpoint, pal.textMuted
		} else if message == "" && a.remote.Get() {
			message, color = "未连接", pal.textMuted
		} else if message == "" {
			return
		}
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(a.tr(message)).Style(s.FontSize(fontPx(13)), s.TextColor(color), s.Grow(1), s.MinWidth(0))
			if a.remote.Get() && a.connected.Get() == "" && !a.running(remoteTask) && !invalid() {
				actionBtn("controller-retry", a.tr("重试"), pal).OnClick(a.attachRemote)
			}
		})
	})
}

const projectURL = "https://github.com/YumeYucca/YumeBox"

func (a *workspace) settingsAboutPage(pal *palette) {
	name := mygo.App.Name()
	version := a.versionLabel
	if version == "" {
		version = mygo.App.Version()
	}
	ui.Column().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Image(icon).Fit(ui.Contain).Style(s.Width(84), s.Height(84), s.NoShrink(true))
		ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(name).Style(s.FontSize(fontPx(22)), s.FontWeight(650), s.TextColor(pal.text))
			ui.Text(a.tr("版本")+" "+version).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.TextAlign(s.Center))
		})
	})
	if a.updateSettings != nil {
		a.updateSettings(pal)
	}
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("内核"), "", func() {
			ui.Text(func() string {
				// The first call starts the background version probe.
				_ = a.clock.Get()
				return a.kernels.Label(a.cfg.Get().Kernel)
			}).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.Padding(4, 6))
		})
		AboutLinks(a.tr)
	})
}

// AboutLinks follows the kernel or application version row in the About group.
func AboutLinks(tr func(string) string) {
	pal := paletteFor()
	colors := dashboard.Colors(pal.dark)
	open := func(url string) func() {
		return func() {
			if err := mygo.Shell.OpenExternal(url); err != nil {
				ui.Current().Toast(err.Error())
			}
		}
	}
	link := s.Of(s.Gap(5), s.Align(s.Center), s.Padding(4, 6), s.Radius(6), s.TextColor(pal.textMuted),
		s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)), s.Pressed(s.Background(pal.rowPressed)))
	showLicense := ui.NewSignal(false)
	fontLicense := tr("内置字体许可")
	dashboard.SettingRow(colors, true, fontLicense, "", func() {
		ui.ButtonBase().Key("about-font").Label(fontLicense + " · " + model.DefaultFont).Style(link).Children(func() {
			ui.Text(model.DefaultFont).Style(s.FontSize(fontPx(13)), s.FontWeight(500))
			ui.Dynamic(func() {
				if showLicense.Get() {
					symbol("chevron-down", 14)
				} else {
					symbol("right", 14)
				}
			})
		}).OnClick(func() { showLicense.Set(!showLicense.Peek()) })
	})
	ui.Dynamic(func() {
		if showLicense.Get() {
			ui.Text(resources.OPPOSansLicense).Selectable().Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted),
				s.LineHeight(1.4), s.MinWidth(0), s.Padding(0, 0, 12, 0))
		}
	})
	for _, item := range []struct{ key, title, value, url string }{
		{"license", "开源协议", "AGPL-3.0-only", "https://www.gnu.org/licenses/agpl-3.0.html"},
		{"source", "源代码", "GitHub", projectURL},
		{"issues", "反馈问题", "GitHub Issues", projectURL + "/issues"},
	} {
		title := tr(item.title)
		dashboard.SettingRow(colors, true, title, "", func() {
			ui.ButtonBase().Key("about-" + item.key).Label(title + " · " + item.value).Tooltip(item.url).Style(link).Children(func() {
				ui.Text(item.value).Style(s.FontSize(fontPx(13)), s.FontWeight(500))
				symbol("arrow-up-right", 14)
			}).OnClick(open(item.url))
		})
	}
}
