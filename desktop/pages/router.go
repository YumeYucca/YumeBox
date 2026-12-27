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
	busy                         *ui.Signal[bool]
	message                      *ui.Signal[string]
	failure                      *ui.Signal[string]
	tun, lan, port, subscription *ui.Signal[string]
	tunExpanded                  *ui.Signal[bool]
	stack, device, mtu, strict   *ui.Signal[string]
	hijack, exclude              *ui.Signal[string]
	view                         *ui.Context
	sync                         func(bool)
}

func newRouter(host *Router, sync func(bool)) *routerView {
	return &routerView{editor: ui.NewSignal[*profileEdit](nil), host: host, sync: sync, view: ui.Current(), state: ui.NewSignal(RouterStatus{}),
		busy: ui.NewSignal(false), message: ui.NewSignal(""), failure: ui.NewSignal(""),
		tunExpanded: ui.NewSignal(false), stack: ui.NewSignal("auto"), strict: ui.NewSignal("auto"),
		device: ui.NewSignal(""), mtu: ui.NewSignal(""), hijack: ui.NewSignal(""), exclude: ui.NewSignal(""),
		tun: ui.NewSignal("auto"), lan: ui.NewSignal("auto"), port: ui.NewSignal(""), subscription: ui.NewSignal("")}
}

func (r *routerView) locked() bool { return r.busy.Get() || !r.state.Get().Writable }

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
	if r.busy.Peek() {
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
				r.tunExpanded.Set(true)
				r.failure.Set(problem)
				return
			}
		}
	}
	r.busy.Set(true)
	r.host.Call(action, draft, func(result *RouterStatus, failed bool) {
		r.view.Post(func() {
			r.busy.Set(false)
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
	ui.Show(func() bool { return running() && layout.Get().Tools >= 240 }, func() {
		dashboard.NetworkControls(pal, "出站网络", []dashboard.NetworkSwitch{{
			ID: "tun", Title: "TUN 接管", Icon: "shield", On: func() bool { return r.state.Get().TunActive }, Toggle: func() { r.run("tun") },
		}}, s.Of(s.FontSize(12.5), s.FontWeight(500), s.SingleLine(true)), false, r.locked)
	})
	title := func() string {
		if r.busy.Get() {
			return "处理中…"
		}
		if importing() {
			return "导入配置"
		}
		if running() {
			return "停止"
		}
		return "启动"
	}
	dashboard.PowerButton(pal, func() float32 { return layout.Get().Tab }, title, title,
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
	dashboard.SettingsGroup(pal, "内核服务", "", func() {
		dashboard.SettingRow(pal, false, "Mihomo Alpha", "", func() {
			ui.Text(func() string {
				if r.state.Get().Running {
					return "运行中"
				}
				return "未运行"
			}).Style(muted)
			ui.Button("刷新").Disabled(r.busy).OnClick(func() { r.run("status") })
		})
	})
	dashboard.SettingsGroup(pal, "网络", "仅修改运行副本，留空的端口跟随配置。", func() {
		choice := func(divider bool, label, detail string, value *ui.Signal[string]) {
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
				}).Label(label).Disabled(r.locked).Style(s.Width(132))
			})
		}
		choice(false, "虚拟网卡 (TUN)", "开启后，路由器本机和以它为网关的 LAN 设备按配置分流。", r.tun)
		ui.Show(func() bool { return r.tun.Get() == "1" }, func() {
			dashboard.SettingRow(pal, true, "TUN 参数", "留空沿用配置或内核默认值。", func() {
				ui.Button(func() string {
					if r.tunExpanded.Get() {
						return "收起"
					}
					return "展开"
				}).OnClick(func() { r.tunExpanded.Set(!r.tunExpanded.Peek()) })
			})
			ui.Show(r.tunExpanded, func() {
				input := func(label, hint string, value *ui.Signal[string], width float32) {
					dashboard.SettingRow(pal, true, label, "", func() {
						ui.TextInput(value).Label(label).Placeholder(hint).Disabled(r.locked).Style(s.Width(width), s.MaxWidth(s.Fill), s.Height(32))
					})
				}
				dashboard.SettingRow(pal, true, "协议栈", "", func() {
					ui.SelectNamed(r.stack, []string{"auto", "mips", "gvisor", "mixed", "system"}, func(v string) string {
						return map[string]string{"auto": "跟随配置", "mips": "MIPS", "gvisor": "gVisor", "mixed": "Mixed", "system": "System"}[v]
					}).Label("协议栈").Disabled(r.locked).Style(s.Width(132))
				})
				input("网卡名称", "跟随配置", r.device, 132)
				input("MTU", "1280–9000", r.mtu, 132)
				choice(true, "严格路由", "", r.strict)
				input("DNS 劫持", "any:53, tcp://any:53", r.hijack, 218)
				input("排除路由", "10.0.0.0/8, fc00::/7", r.exclude, 218)
			})
		})
		choice(true, "允许局域网连接", "允许局域网设备手动连接代理端口。", r.lan)
		dashboard.SettingRow(pal, true, "混合端口", "", func() {
			ui.TextInput(r.port).Label("混合端口").Placeholder("跟随配置").Disabled(r.locked).Style(s.Width(132), s.Height(32))
		})
	})
	ui.Row().Style(row).Children(func() {
		ui.Text(r.message).Style(muted, s.Grow(1))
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
		case r.busy.Get():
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
