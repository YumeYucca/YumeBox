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
	"runtime"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/settings"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep incomplete input in the field, not in the draft shared by other controls.
func (a *workspace) networkText(pal *palette, key, placeholder string, field *string, validate func() error) {
	value := ui.NewSignal(*field)
	problem := ui.NewSignal("")
	ui.Column().Style(s.Gap(4), s.Align(s.End)).Children(func() {
		textField(key, value, placeholder, 250, pal, func() {
			old := *field
			*field = strings.TrimSpace(value.Peek())
			if err := validate(); err != nil {
				*field = old
				problem.Set(a.tr(err.Error()))
				return
			}
			problem.Set("")
			a.saveNetworkDraft()
		})
		networkProblem(pal, problem)
	})
}

func networkProblem(pal *palette, problem *Signal[string]) {
	ui.Dynamic(func() {
		if message := problem.Get(); message != "" {
			ui.Text(message).Style(s.FontSize(fontPx(12)), s.TextColor(pal.danger))
		}
	})
}

func (a *workspace) networkChoice(field *string) *Signal[string] {
	value := ui.NewSignal(*field)
	watchPreference(value, func() {
		*field = value.Peek()
		a.saveNetworkDraft()
	})
	return value
}

func (a *workspace) proxyOptions(pal *palette, d *networkSettingsDraft) {
	mode := a.networkChoice(&d.proxy.Mode)
	settingsGroup(pal, "", "", func() {
		settingRow(pal, a.tr("代理方式"), "", func() {
			a.segmented("proxy-method", mode, []string{"manual", "auto"}, []string{a.tr("手动代理"), a.tr("自动 PAC")})
		})
	})
	ui.Dynamic(func() {
		if mode.Get() == "auto" {
			label := a.tr("PAC 脚本")
			card := ui.ButtonBase().Key("edit-pac").Label(label).Style(
				s.Width(s.Fill), s.Padding(15, 20), s.Align(s.Center), s.Radius(compactCardRadius),
			).Material(pal.interactiveCard())
			card.Children(func() {
				ui.Text(label).Style(s.Grow(1), s.FontSize(fontPx(13.5)), s.TextColor(pal.text))
				ui.Box().Style(s.Width(30), s.Height(28), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					symbol("right", 16).Style(s.TextColor(pal.textMuted))
				})
			})
			card.OnClick(func() { a.openPACEditor(d) })
			return
		}
		settingsGroup(pal, "", "", func() {
			settingRow(pal, a.tr("代理地址"), "", func() {
				popup("proxy-host", a.networkChoice(&d.proxy.Host), []string{"127.0.0.1", "localhost"}, func(v string) string { return v }, 150, pal)
			})
			settingRow(pal, a.tr("绕过列表"), a.tr("多项用逗号分隔"), func() {
				a.networkText(pal, "proxy-bypass", a.tr("使用默认值"), &d.proxy.Bypass, func() error { return d.proxy.Validate() })
			})
		})
	})
}

func (a *workspace) openPACEditor(d *networkSettingsDraft) {
	if w := a.settings.pacWin; w != nil && !w.IsDestroyed() {
		if w.IsMinimized() {
			w.Restore()
		}
		w.Show()
		w.Focus()
		return
	}
	script := d.proxy.Script
	if script == "" {
		script = model.DefaultPAC
	}
	doc := document(script, "proxy.pac.js")
	confirmDiscard := NewSignal(false)
	problem := NewSignal("")
	w := a.codeWindow(mygo.WindowOptions{
		Title: a.tr("PAC 脚本"), StateKey: "pac-editor", Width: 880, Height: 620,
		Parent: a.setWin, Modal: true,
	}, 0, func(pal *palette) {
		closeEditor := mygo.CurrentWindow().Destroy
		a.codeHeader(pal, a.tr("PAC 脚本"), 0, func() {
			current := a.ensureNetworkDraft()
			next := current.proxy
			next.Script = doc.Buffer.String()
			if strings.TrimSpace(next.Script) == "" || next.Script == model.DefaultPAC {
				next.Script = ""
			}
			if err := next.Validate(); err != nil {
				problem.Set(a.tr(err.Error()))
				return
			}
			current.proxy = next
			a.saveNetworkDraft()
			closeEditor()
		})
		a.discardPrompt(pal, confirmDiscard, 0, "当前 PAC 脚本有未保存的修改", closeEditor)
		ui.Column().Style(s.Padding(0, pageInset), s.Gap(4), s.NoShrink(true)).Children(func() {
			ui.Text(a.tr("%mixed-port% 会替换为实际监听端口。")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
			networkProblem(pal, problem)
		})
		codeView(pal, doc)
	})
	a.settings.pacWin = w
	w.OnClosed(func() {
		if a.settings.pacWin == w {
			a.settings.pacWin = nil
		}
	})
	w.OnClose(func(e *mygo.CloseEvent) {
		if doc.Buffer.Modified() {
			e.PreventDefault()
			w.Update(func() { confirmDiscard.Set(true) })
		}
	})
	w.Show()
	w.Focus()
}

func (a *workspace) tunnelOptions(pal *palette, d *networkSettingsDraft) {
	t := &d.tunnel
	toggle := func(key, label string, field *bool) {
		settingRow(pal, label, "", func() {
			a.switchControl("tun-"+key, *field, label, func(on bool) {
				*field = on
				a.saveNetworkDraft()
			})
		})
	}
	validate := func() error { return t.Validate() }
	settingsGroup(pal, a.tr("网卡参数"), "", func() {
		settingRow(pal, a.tr("栈"), "", func() {
			popup("tun-stack", a.networkChoice(&t.Stack), []string{"mips", "gvisor", "mixed", "system"}, func(v string) string {
				return map[string]string{"mips": "MIPS", "gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
			}, 130, pal)
		})
		settingRow(pal, a.tr("网卡名称"), "", func() {
			a.networkText(pal, "tun-device", a.tr("使用默认值"), &t.Device, validate)
		})
		settingRow(pal, "MTU", "", func() {
			a.networkNumber(pal, "mtu", &d.mtu, a.tr("使用默认值"), settings.ParseMTU)
		})
		toggle("ipv6", "IPv6", &t.IPv6)
	})
	settingsGroup(pal, a.tr("路由与 DNS"), a.tr("输入框留空时沿用配置或内核默认值。"), func() {
		toggle("auto-route", a.tr("自动路由"), &t.AutoRoute)
		if runtime.GOOS == "linux" {
			toggle("auto-redirect", a.tr("自动重定向（需自动路由）"), &t.AutoRedirect)
		}
		toggle("strict-route", a.tr("严格路由"), &t.StrictRoute)
		toggle("auto-detect", a.tr("自动检测出口网卡"), &t.AutoDetectInterface)
		settingRow(pal, a.tr("DNS 劫持"), a.tr("多项用逗号分隔"), func() {
			a.networkText(pal, "tun-dns", "any:53, tcp://any:53", &t.DNSHijack, validate)
		})
		settingRow(pal, a.tr("排除路由"), a.tr("多项用逗号分隔"), func() {
			a.networkText(pal, "tun-exclude", "192.168.0.0/16, fc00::/7", &t.RouteExclude, validate)
		})
	})
}
