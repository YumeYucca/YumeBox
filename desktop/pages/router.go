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

package pages

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/settings"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Router is only supplied by the authenticated OpenWrt host.
type Router struct {
	Endpoint, Token string
	Call            func(string, Settings, func(*RouterStatus, bool))
}

type Settings struct {
	Inbounds
	Tun, LAN, Port, Subscription, ID, Name, Content          string
	Stack, Device, MTU, StrictRoute, DNSHijack, RouteExclude string
}
type RouterStatus struct {
	Problem     string
	ProxyActive bool
	Library     *ProfileLibrary
	Settings
	Running, Writable, Configured, TunActive bool
}

type routerView struct {
	tr                           func(string) string
	inbound                      inboundForm
	empty                        dashboard.EmptyStates
	editor                       *ui.Signal[*profileEdit]
	host                         *Router
	state                        *ui.Signal[RouterStatus]
	pending                      *ui.Signal[string]
	message                      *ui.Signal[string]
	failure                      *ui.Signal[string]
	tun, lan, port, subscription *ui.Signal[string]
	stack, device, mtu, strict   *ui.Signal[string]
	hijack, exclude              *ui.Signal[string]
	view                         *ui.Context
	sync                         func(bool)
}

func newRouter(host *Router, tr func(string) string, sync func(bool)) *routerView {
	return &routerView{tr: tr, editor: ui.NewSignal[*profileEdit](nil), host: host, sync: sync, view: ui.Current(), state: ui.NewSignal(RouterStatus{}),
		pending: ui.NewSignal(""), message: ui.NewSignal(""), failure: ui.NewSignal(""),
		inbound: newInbounds(), stack: ui.NewSignal("auto"), strict: ui.NewSignal("auto"),
		device: ui.NewSignal(""), mtu: ui.NewSignal(""), hijack: ui.NewSignal(""), exclude: ui.NewSignal(""),
		tun: ui.NewSignal("auto"), lan: ui.NewSignal("auto"), port: ui.NewSignal(""), subscription: ui.NewSignal("")}
}

func (r *routerView) busy() bool { return r.pending.Get() != "" }

func (r *routerView) locked() bool { return r.busy() || !r.state.Get().Writable }

func (r *routerView) run(action string) { r.execute(action, Settings{}) }

func (r *routerView) readTunnel(draft *Settings) string {
	mtu, err := settings.ParseMTU(r.mtu.Peek())
	if err != nil {
		return err.Error()
	}
	name := strings.TrimSpace(r.device.Peek())
	if len(name) > 15 || name == "lo" || name == "." || name == ".." ||
		strings.Trim(name, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.-") != "" {
		return "网卡名称最多 15 位，可用字母、数字、点、下划线和连字符。"
	}
	t := model.TunnelSettings{Stack: r.stack.Peek(), MTU: mtu, DNSHijack: r.hijack.Peek(), RouteExclude: r.exclude.Peek()}
	if t.Stack == "auto" {
		t.Stack = model.Defaults().Tunnel.Stack
	}
	if err := t.Validate(); err != nil {
		return err.Error()
	}
	draft.Stack, draft.Device, draft.StrictRoute = r.stack.Peek(), name, r.strict.Peek()
	if mtu != 0 {
		draft.MTU = strconv.Itoa(mtu)
	}
	draft.DNSHijack = strings.Join(model.NetworkList(t.DNSHijack), ",")
	draft.RouteExclude = strings.Join(model.NetworkList(t.RouteExclude), ",")
	return ""
}

func (r *routerView) execute(action string, draft Settings) {
	if r.pending.Peek() != "" {
		return
	}
	r.failure.Set("")
	r.message.Set("")
	if r.host.Call == nil {
		r.failure.Set("请从 LuCI 打开 YumeBox")
		return
	}
	draft.Tun, draft.LAN, draft.Port = r.tun.Peek(), r.lan.Peek(), strings.TrimSpace(r.port.Peek())
	if action == "tun" {
		draft.Tun = "1"
		if r.state.Peek().TunActive {
			draft.Tun = "0"
		}
	}
	if action == "proxy" {
		draft.ProxyEnabled = "1"
		if r.state.Peek().ProxyActive {
			draft.ProxyEnabled = "0"
		}
	}
	if action == "save" {
		if problem := r.inbound.read(&draft, r.tr); problem != "" {
			r.failure.Set(problem)
			return
		}
		if draft.Tun == "1" {
			if problem := r.readTunnel(&draft); problem != "" {
				r.failure.Set(problem)
				return
			}
		}
	}
	r.pending.Set(action)
	r.host.Call(action, draft, func(result *RouterStatus, failed bool) {
		r.view.Post(func() {
			r.pending.Set("")
			if failed {
				if result != nil && result.Problem != "" {
					r.failure.Set(result.Problem)
					return
				}
				r.failure.Set(map[string]string{
					"proxy":  "透明代理切换失败，请检查入站端口和防火墙。",
					"status": "无法读取服务状态，请重新登录 LuCI。", "start": "启动失败，请检查配置和系统日志。", "stop": "停止失败，请检查服务状态。",
					"save": "应用失败，请检查配置和服务状态。", "tun": "TUN 切换失败，请检查虚拟网卡和系统日志。",
					"upload": "导入失败，请检查 YAML 格式和大小（不超过 8 MiB）。", "subscribe": "订阅导入失败，请检查 HTTPS 地址和网络。",
					"update": "订阅更新失败，请检查订阅地址和服务状态。", "edit": "配置保存失败。", "read": "无法读取文件。", "details": "无法读取配置。", "select": "切换失败，请检查所选配置。",
					"save_file": "保存失败，请检查 YAML 和可用空间。", "delete": "删除失败，请先停止服务或切换配置。",
				}[action])
				return
			}
			if result == nil {
				return
			}
			if action == "read" || action == "details" {
				r.openEdit(action, draft, result.Settings)
				return
			}
			r.editor.Set(nil)
			if action == "subscribe" {
				r.subscription.Set("")
			}
			r.state.Set(*result)
			if action == "proxy" {
				r.inbound.enabled.Set(result.ProxyEnabled)
			}
			if action == "status" || action == "save" {
				r.inbound.load(result.Inbounds)
				r.lan.Set(result.LAN)
				r.port.Set(result.Port)
				r.stack.Set(result.Stack)
				r.device.Set(result.Device)
				r.mtu.Set(result.MTU)
				r.strict.Set(result.StrictRoute)
				r.hijack.Set(result.DNSHijack)
				r.exclude.Set(result.RouteExclude)
			}
			if action == "status" || action == "save" || action == "tun" {
				r.tun.Set(result.Tun)
			}
			if action == "save" {
				r.message.Set("已保存设置")
			}
			if action != "edit" && action != "delete" && action != "upload" && action != "subscribe" {
				r.sync(result.Running)
			}
		})
	})
}

func (r *routerView) toolbar(pal *dashboard.Palette, layout ui.Reader[dashboard.Layout], configure func()) {
	running := func() bool { return r.state.Get().Running }
	importing := func() bool { return !running() && !r.state.Get().Configured }
	// Reserve the longest power label even when the page pill shrinks. Give
	// the mode tabs priority over the optional TUN shortcut's text.
	powerWidth := float32(96)
	for _, key := range []string{"面板启动", "启动中", "停止", "停止中", "处理中", "面板导入配置"} {
		powerWidth = max(powerWidth, dashboard.ActionWidth(r.tr(key)))
	}
	font := s.Of(s.FontSize(12.5), s.FontWeight(500), s.SingleLine(true))
	tunTitle := r.tr("TUN 接管")
	proxyTitle := r.tr("透明代理")
	tunWidth := 4 + 2*10 + 16 + 5 + max(ui.Current().ShapeText(tunTitle, font, 0).Width, ui.Current().ShapeText(proxyTitle, font, 0).Width) + 2
	tunRoom := func() float32 {
		return layout.Get().Tools - powerWidth - 2*dashboard.ToolbarGap - dashboard.MiniTabsWidth(len(dashboard.RoutingModes))
	}
	ui.Show(func() bool { return running() && tunRoom() >= 4+dashboard.ToolbarHeight }, func() {
		ui.DynamicOn(func() bool { return tunRoom() < tunWidth }, func(compact bool) {
			ui.Dynamic(func() {
				st := r.state.Get()
				hasProxy := st.TCPMode == "tproxy" || st.TCPMode == "redirect" || st.UDPMode == "tproxy"
				control := dashboard.NetworkSwitch{ID: "tun", Title: tunTitle, Icon: "shield", On: func() bool { return r.state.Get().TunActive }, Toggle: func() { r.run("tun") }}
				if st.ProxyEnabled == "1" || (hasProxy && (!st.TunActive || st.TunRoute == "0")) {
					control = dashboard.NetworkSwitch{ID: "proxy", Title: proxyTitle, Icon: "shield", On: func() bool { return r.state.Get().ProxyActive }, Toggle: func() { r.run("proxy") }}
				} else if st.TunRoute == "0" {
					control.Title = "TUN"
				}
				dashboard.NetworkControls(pal, r.tr("流量接管"), []dashboard.NetworkSwitch{control}, font, compact, r.locked)
			})
		})
	})
	title := func() string {
		if action := r.pending.Get(); action != "" {
			switch action {
			case "start":
				return r.tr("启动中")
			case "stop":
				return r.tr("停止中")
			}
			return r.tr("处理中")
		}
		if importing() {
			return r.tr("面板导入配置")
		}
		if running() {
			return r.tr("停止")
		}
		return r.tr("面板启动")
	}
	dashboard.PowerButton(pal, func() float32 { return powerWidth }, title, title,
		func() *ui.SVG {
			if running() {
				return dashboard.Symbols["square"]
			}
			if importing() {
				return dashboard.Symbols["folder"]
			}
			return dashboard.Symbols["power"]
		},
		func() s.Color {
			if running() {
				return pal.Danger
			}
			return pal.ToolActive
		}, r.locked, func() {
			if importing() {
				configure()
			} else if running() {
				r.run("stop")
			} else {
				r.run("start")
			}
		})
}

func (r *routerView) settings(pal *dashboard.Palette, language panelLanguage) {
	// Match the compact toolbar's 10 DIP inset inside the shared scroll area.
	gutter := func() float32 {
		if dashboard.PaneWidth() < dashboard.CompactPaneWidth {
			return dashboard.CompactHeaderInset
		}
		return dashboard.PageInset
	}
	width := func() float32 { return dashboard.PaneWidth() - 2*gutter() }
	ui.Column().Style(s.Margin(func() s.Edges {
		x := gutter() - dashboard.PageInset
		return s.Pad(0, x, 0, x)
	}), s.Padding(10, 0, 2, 0), s.Gap(16)).Children(func() {
		r.networkSettings(pal, width, language)
	})
}

func (r *routerView) networkSettings(pal *dashboard.Palette, width func() float32, language panelLanguage) {
	inset := func() float32 {
		if dashboard.PaneWidth() < dashboard.CompactPaneWidth {
			return 12
		}
		return 20
	}
	group := func(title, note string, rows func()) {
		dashboard.SettingsGroupWithInset(pal, r.tr(title), r.tr(note), inset, rows)
	}
	// Reserve space for the label and row gap before widening the control.
	field := s.Of(s.Width(func() float32 {
		return min(218, max(140, width()-2*inset()-140))
	}), s.MaxWidth(s.Fill), s.Height(34))
	language.picker(pal, inset, field)
	tunLocked := func() bool { return r.locked() || r.tun.Get() != "1" }
	selector := func(divider bool, label, detail string, value *ui.Signal[string], disabled func() bool, options ...string) {
		dashboard.SettingRow(pal, divider, r.tr(label), r.tr(detail), func() {
			ui.SelectNamed(value, options, func(v string) string {
				return map[string]string{"auto": r.tr("跟随配置"), "1": r.tr("开启"), "0": r.tr("面板关闭"), "off": r.tr("不接管"), "redirect": "Redirect", "tproxy": "TProxy"}[v]
			}).Label(r.tr(label)).Disabled(disabled).Style(field)
		})
	}
	choice := func(divider bool, label, detail string, value *ui.Signal[string], disabled func() bool) {
		selector(divider, label, detail, value, disabled, "auto", "1", "0")
	}
	input := func(label, hint string, value *ui.Signal[string], disabled func() bool) {
		dashboard.SettingRow(pal, true, r.tr(label), "", func() {
			ui.TextInput(value).Label(r.tr(label)).Placeholder(r.tr(hint)).Disabled(disabled).Style(field)
		})
	}

	f := &r.inbound
	proxyLocked := func() bool { return r.locked() || f.enabled.Get() != "1" }
	group("透明代理", "按协议接管流量，无需开启 TUN。端口留空时读取配置中的对应端口。", func() {
		selector(false, "启用透明代理", "", f.enabled, r.locked, "0", "1")
		selector(true, "TCP 模式", "", f.tcp, r.locked, "off", "tproxy", "redirect")
		selector(true, "UDP 模式", "", f.udp, r.locked, "off", "tproxy")
		input("TProxy 端口", "跟随配置", f.tproxy, func() bool { return r.locked() || !f.usesTProxy() })
		input("Redirect 端口", "跟随配置", f.redir, func() bool { return r.locked() || !f.usesRedirect() })
	})
	group("透明代理范围", "仅限 TProxy 和 Redirect。关闭某个 IP 版本会绕过接管，流量仍可直连。", func() {
		selector(false, "路由器本机", "", f.local, proxyLocked, "1", "0")
		selector(true, "局域网设备", "接管 LAN 接口转发的流量。", f.clients, proxyLocked, "1", "0")
		selector(true, "IPv4", "", f.ipv4, proxyLocked, "1", "0")
		choice(true, "IPv6", "", f.ipv6, proxyLocked)
	})
	group("TUN 虚拟网卡", "使用透明代理时，请关闭 TUN 自动路由，避免重复接管。", func() {
		choice(false, "虚拟网卡 (TUN)", "", r.tun, r.locked)
		choice(true, "自动路由", "开启时自动重定向本机和 LAN 流量。", f.route, tunLocked)
	})
	group("TUN 参数", "留空沿用配置或内核默认值。", func() {
		dashboard.SettingRow(pal, false, r.tr("协议栈"), "", func() {
			ui.SelectNamed(r.stack, []string{"auto", "mips", "gvisor", "mixed", "system"}, func(v string) string {
				return map[string]string{"auto": r.tr("跟随配置"), "mips": "MIPS", "gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
			}).Label(r.tr("协议栈")).Disabled(tunLocked).Style(field)
		})
		input("网卡名称", "跟随配置", r.device, tunLocked)
		input("MTU", "跟随配置", r.mtu, tunLocked)
	})
	group("TUN 路由与 DNS", "仅对 TUN 生效。多个地址用逗号分隔，留空跟随配置。", func() {
		choice(false, "严格路由", "", r.strict, tunLocked)
		input("DNS 劫持", "跟随配置", r.hijack, tunLocked)
		input("排除路由", "跟随配置", r.exclude, tunLocked)
	})
	group("手动代理入站", "端口留空跟随配置。局域网访问不控制透明代理。", func() {
		choice(false, "局域网访问", "允许其他设备手动连接下方代理端口。", r.lan, r.locked)
		input("HTTP 端口", "跟随配置", f.http, r.locked)
		input("SOCKS 端口", "跟随配置", f.socks, r.locked)
		input("混合端口", "跟随配置", r.port, r.locked)
	})
	ui.Row().Style(row).Children(func() {
		ui.Text(func() string { return r.tr(r.message.Get()) }).Style(muted, s.Grow(1))
		ui.Button(r.tr("刷新")).Disabled(r.busy).OnClick(func() { r.run("status") })
		ui.PrimaryButton(r.tr("保存并应用")).Disabled(r.locked).OnClick(func() { r.run("save") })
	})
}

func (r *routerView) offline(pal *dashboard.Palette, page string, configure func()) {
	ui.Dynamic(func() {
		st := r.state.Get()
		scene := dashboard.EmptySceneOffline
		title := fmt.Sprintf(r.tr("启动内核后查看%s"), r.tr(page))
		if page == "代理" {
			title = r.tr("启动内核后查看代理组和节点")
		}
		var action func() ui.Element
		switch {
		case r.busy():
			title = r.tr("正在加载")
		case st.Running:
			title = r.tr("正在读取内核状态")
			action = func() ui.Element { return ui.Button(r.tr("刷新")).OnClick(func() { r.run("status") }) }
		case !st.Configured:
			title = r.tr("导入第一份配置")
			scene = dashboard.EmptySceneInbox
			action = func() ui.Element { return ui.PrimaryButton(r.tr("导入")).OnClick(configure) }
		default:
			action = func() ui.Element {
				return ui.PrimaryButton(r.tr("面板启动")).Disabled(r.locked).OnClick(func() { r.run("start") })
			}
		}
		r.empty.Fill(pal, pal.Card, page, scene, title, "", action)
	})
}
