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
	Tun, LAN, Port, Subscription, ID, Name, Content          string
	Stack, Device, MTU, StrictRoute, DNSHijack, RouteExclude string
}
type RouterStatus struct {
	Library *ProfileLibrary
	Settings
	Running, Writable, Configured, TunActive bool
}

type routerView struct {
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

func newRouter(host *Router, sync func(bool)) *routerView {
	return &routerView{editor: ui.NewSignal[*profileEdit](nil), host: host, sync: sync, view: ui.Current(), state: ui.NewSignal(RouterStatus{}),
		pending: ui.NewSignal(""), message: ui.NewSignal(""), failure: ui.NewSignal(""),
		stack: ui.NewSignal("auto"), strict: ui.NewSignal("auto"),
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
	if action == "save" {
		if draft.Port != "" {
			n, err := strconv.ParseUint(draft.Port, 10, 16)
			if err != nil || n == 0 {
				r.failure.Set("混合端口请填 1–65535，留空跟随配置。")
				return
			}
			draft.Port = strconv.FormatUint(n, 10)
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
				r.failure.Set(map[string]string{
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
			if action == "status" || action == "save" {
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
	const powerWidth = 96
	font := s.Of(s.FontSize(12.5), s.FontWeight(500), s.SingleLine(true))
	const tunTitle = "TUN 接管"
	tunWidth := 4 + 2*10 + 16 + 5 + ui.Current().ShapeText(tunTitle, font, 0).Width + 2
	tunRoom := func() float32 {
		return layout.Get().Tools - powerWidth - 2*dashboard.ToolbarGap - dashboard.MiniTabsWidth(len(dashboard.RoutingModes))
	}
	ui.Show(func() bool { return running() && tunRoom() >= 4+dashboard.ToolbarHeight }, func() {
		ui.DynamicOn(func() bool { return tunRoom() < tunWidth }, func(compact bool) {
			dashboard.NetworkControls(pal, "出站网络", []dashboard.NetworkSwitch{{
				ID: "tun", Title: tunTitle, Icon: "shield", On: func() bool { return r.state.Get().TunActive }, Toggle: func() { r.run("tun") },
			}}, font, compact, r.locked)
		})
	})
	title := func() string {
		if action := r.pending.Get(); action != "" {
			switch action {
			case "start":
				return "启动中"
			case "stop":
				return "停止中"
			}
			return "处理中"
		}
		if importing() {
			return "导入配置"
		}
		if running() {
			return "停止"
		}
		return "启动"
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

func (r *routerView) settings(pal *dashboard.Palette) {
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
		r.networkSettings(pal, width)
	})
}

func (r *routerView) networkSettings(pal *dashboard.Palette, width func() float32) {
	inset := func() float32 {
		if dashboard.PaneWidth() < dashboard.CompactPaneWidth {
			return 12
		}
		return 20
	}
	group := func(title, note string, rows func()) {
		dashboard.SettingsGroupWithInset(pal, title, note, inset, rows)
	}
	// Reserve space for the label and row gap before widening the control.
	field := s.Of(s.Width(func() float32 {
		return min(218, max(140, width()-2*inset()-140))
	}), s.MaxWidth(s.Fill), s.Height(34))
	tunLocked := func() bool { return r.locked() || r.tun.Get() != "1" }
	choice := func(divider bool, label, detail string, value *ui.Signal[string], disabled func() bool) {
		dashboard.SettingRow(pal, divider, label, detail, func() {
			ui.SelectNamed(value, []string{"auto", "1", "0"}, func(v string) string {
				switch v {
				case "1":
					return "开启"
				case "0":
					return "关闭"
				default:
					return "跟随配置"
				}
			}).Label(label).Disabled(disabled).Style(field)
		})
	}
	input := func(label, hint string, value *ui.Signal[string], disabled func() bool) {
		dashboard.SettingRow(pal, true, label, "", func() {
			ui.TextInput(value).Label(label).Placeholder(hint).Disabled(disabled).Style(field)
		})
	}

	group("透明代理", "选择「开启」后可编辑下方 TUN 和路由参数，仅修改运行副本。", func() {
		choice(false, "虚拟网卡 (TUN)", "接管路由器本机和以它为网关的 LAN 设备。", r.tun, r.locked)
	})
	group("TUN 参数", "留空沿用配置或内核默认值。", func() {
		dashboard.SettingRow(pal, false, "协议栈", "", func() {
			ui.SelectNamed(r.stack, []string{"auto", "mips", "gvisor", "mixed", "system"}, func(v string) string {
				return map[string]string{"auto": "跟随配置", "mips": "MIPS", "gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
			}).Label("协议栈").Disabled(tunLocked).Style(field)
		})
		input("网卡名称", "跟随配置", r.device, tunLocked)
		input("MTU", "1280–9000", r.mtu, tunLocked)
	})
	group("路由与 DNS", "多个地址用逗号分隔。", func() {
		choice(false, "严格路由", "", r.strict, tunLocked)
		input("DNS 劫持", "any:53, tcp://any:53", r.hijack, tunLocked)
		input("排除路由", "10.0.0.0/8, fc00::/7", r.exclude, tunLocked)
	})
	group("局域网与端口", "混合端口留空时跟随配置。", func() {
		choice(false, "允许局域网连接", "允许局域网设备手动连接代理端口。", r.lan, r.locked)
		input("混合端口", "跟随配置", r.port, r.locked)
	})
	ui.Row().Style(row).Children(func() {
		ui.Text(r.message).Style(muted, s.Grow(1))
		ui.Button("刷新").Disabled(r.busy).OnClick(func() { r.run("status") })
		ui.PrimaryButton("保存并应用").Disabled(r.locked).OnClick(func() { r.run("save") })
	})
}

func (r *routerView) offline(pal *dashboard.Palette, page string, configure func()) {
	ui.Dynamic(func() {
		st := r.state.Get()
		scene := dashboard.EmptySceneOffline
		title := "启动内核后查看" + page
		if page == "代理" {
			title = "启动内核后查看代理组和节点"
		}
		var action func() ui.Element
		switch {
		case r.busy():
			title = "正在加载"
		case st.Running:
			title = "正在读取内核状态"
			action = func() ui.Element { return ui.Button("刷新").OnClick(func() { r.run("status") }) }
		case !st.Configured:
			title = "导入第一份配置"
			scene = dashboard.EmptySceneInbox
			action = func() ui.Element { return ui.PrimaryButton("导入").OnClick(configure) }
		default:
			action = func() ui.Element {
				return ui.PrimaryButton("启动").Disabled(r.locked).OnClick(func() { r.run("start") })
			}
		}
		r.empty.Fill(pal, pal.Card, page, scene, title, "", action)
	})
}
