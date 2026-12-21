// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/features/settings"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	lobefield "github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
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
		login: a.openAtLogin, tray: current.Tray,
	}
}

func (a *workspace) syncNetworkDraft() *networkSettingsDraft {
	d := a.settings.network
	if d == nil {
		d = a.newNetworkSettings()
		a.settings.network = d
	}
	cfg := a.cfg.Peek()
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
	if port, err := settings.ParsePort(d.port); err == nil {
		next.Port = port
	}
	next.UserAgent = strings.TrimSpace(d.userAgent)
	next.Tray, next.AutoStart = d.tray, d.auto
	if a.tunAvailable(cfg.Kernel) {
		if size, err := settings.ParseMTU(d.mtu); err == nil {
			next.Tunnel = model.TunnelSettings{IPv6: d.ipv6, Stack: d.stack, MTU: size}
		}
	}
	if !reflect.DeepEqual(next, cfg) {
		if next.Port != cfg.Port || (a.activeNetwork() == model.Tun && next.Tunnel != cfg.Tunnel) {
			a.settings.networkRestart = true
		}
		a.cfg.Set(next)
		a.scheduleSettingsSave()
	}
	return d
}

func (a *workspace) settingsToggle(value *bool) {
	toggleSwitch(fmt.Sprintf("switch-%p", value), value, "")
}

func (a *workspace) settingsNetworkPage(pal *palette) {
	d := a.syncNetworkDraft()
	settingsGroup(pal, "", "", func() {
		settingRow(pal, "User-Agent", "", func() {
			textField("ua", &d.userAgent, "User-Agent", 260, pal)
		})
	})
}

func (a *workspace) settingsProxyPage(pal *palette) {
	d := a.syncNetworkDraft()
	settingsGroup(pal, a.tr("出站网络"), "", func() {
		for _, item := range networkSwitches {
			label := a.tr(item.title)
			settingRow(pal, label, "", func() { a.networkSwitch(item.mode, label, theme.Small) })
		}
		settingRow(pal, a.tr("端口"), "", func() {
			textField("port", &d.port, "7890", 96, pal)
		})
		if a.host.ProxyPending() && a.local.Peek().Endpoint == "" {
			settingRow(pal, a.tr("遗留系统代理"), "", func() {
				b := actionBtn("restore-proxy", a.tr("恢复系统代理"), pal).Disabled(a.busy.Get())
				if b.Clicked() {
					a.run("恢复系统代理", func(ctx context.Context) (completion, error) {
						return func() { a.notice.Set("已完成恢复检查") }, a.host.RestoreProxy(ctx)
					})
				}
			})
		}
	})
}

func (a *workspace) settingsTunPage(pal *palette) {
	d := a.syncNetworkDraft()
	cfg := a.cfg.Peek()
	if !a.tunAvailable(cfg.Kernel) {
		settingsGroup(pal, "", "", func() {
			settingRow(pal, a.tr("当前内核不支持 TUN"), "", nil)
		})
		return
	}
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("栈"), "", func() {
			popup("tun-stack", &d.stack, []string{"gvisor", "mixed", "system"}, func(v string) string {
				return map[string]string{"gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
			}, 130, pal)
		})
		settingRow(pal, "MTU", "", func() {
			textField("mtu", &d.mtu, "1500", 80, pal)
		})
		settingRow(pal, "IPv6", "", func() {
			switchOption(pal, "tun-ipv6", "IPv6", &d.ipv6)
		})
	})
}

func (a *workspace) settingsStartupPage(pal *palette) {
	d := a.syncNetworkDraft()
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("开机启动"), "", func() {
			a.settingsToggle(&d.login)
		})
		settingRow(pal, a.tr("启动时连接"), "", func() {
			a.settingsToggle(&d.auto)
		})
		settingRow(pal, a.tr("启动时更新订阅"), "", func() {
			a.settingsToggle(&d.updateOnStart)
		})
		settingRow(pal, a.tr("崩溃后重启"), "", func() {
			a.settingsToggle(&d.restart)
		})
		settingRow(pal, a.tr("状态通知"), "", func() {
			a.settingsToggle(&d.notify)
		})
		settingRow(pal, a.tr("关闭后驻留托盘"), "", func() {
			a.settingsToggle(&d.tray)
		})
		if a.host.ProxyPending() && a.local.Peek().Endpoint == "" {
			settingRow(pal, a.tr("遗留系统代理"), "", func() {
				b := actionBtn("restore-proxy", a.tr("恢复系统代理"), pal).Disabled(a.busy.Get())
				if b.Clicked() {
					a.run("恢复系统代理", func(ctx context.Context) (completion, error) {
						return func() { a.notice.Set("已完成恢复检查") }, a.host.RestoreProxy(ctx)
					})
				}
			})
		}
	})
}

func (a *workspace) controllerPage(pal *palette) {
	settingsGroup(pal, a.tr("外部控制器"), "", func() {
		settingRow(pal, a.tr("地址"), "", func() {
			appCtx.Key("address")
			wrap := ui.Column(appCtx).Width(300).AlignItems(ui.Stretch)
			wrap.Children(func() {
				in := lobefield.Input(appCtx, a.address.Ptr(), lobefield.InputProps{
					Placeholder: a.tr("地址"), Size: theme.Middle,
				})
				in.Label(a.tr("地址"))
				in.OnChange(func() { a.secret.Set("") })
			})
		})
		settingRow(pal, a.tr("密钥"), "", func() {
			secureField("secret", a.secret, a.tr("密钥"), 300, pal)
		})
	})
	ui.Row(appCtx).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
		a.keyActions(pal, func() string {
			ctl, err := controller.New(a.address.Peek(), "")
			if err != nil {
				return ""
			}
			return secrets.ControllerKey(ctl.Endpoint())
		}, a.secret)
	})
	ui.Row(appCtx).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
		if a.remote.Get() {
			label := a.tr("已连接") + " · " + a.connected.Get()
			display.Text(appCtx, label, display.TextProps{
				Type: display.TextSecondary, FontSize: fontPx(13), Rows: 1,
			}).Grow(1).MinWidth(0).Tooltip(label)
			sw := primaryBtn("attach-switch", a.tr("切换后端"), pal).Disabled(a.busy.Get())
			if sw.Clicked() {
				a.attachRemote()
			}
			detach := actionBtn("detach", a.tr("断开远端"), pal).Disabled(a.busy.Get())
			if detach.Clicked() {
				a.detach()
			}
			return
		}
		attach := primaryBtn("attach", a.tr("连接外部控制器"), pal).Disabled(a.busy.Get())
		if attach.Clicked() {
			a.attachRemote()
		}
	})
	a.backendList(pal)
}

func (a *workspace) settingsAboutPage(pal *palette) {
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("内核"), "", func() {
			ui.Text(appCtx, a.kernelLabel()).FontSize(fontPx(13)).TextColor(pal.textMuted)
		})
		settingRow(pal, a.tr("界面"), "", func() {
			display.Text(appCtx, "MyGo · Lobe MyGo", display.TextProps{
				Type: display.TextSecondary, FontSize: fontPx(13),
			})
		})
		settingRow(pal, a.tr("许可"), "", func() {
			ui.Text(appCtx, "AGPL-3.0-only").FontSize(fontPx(13)).TextColor(pal.textMuted)
		})
		settingRow(pal, "YumeBox", "", func() {
			ui.Text(appCtx, "0.1.0").FontSize(fontPx(13)).TextColor(pal.textMuted)
		})
	})
}
