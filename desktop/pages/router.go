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
	"net/url"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Router is only supplied by the authenticated OpenWrt host.
type Router struct {
	Endpoint, Token string
	Call            func(string, Settings, func(*RouterStatus, bool))
}

type Settings struct{ Tun, LAN, Port, Subscription string }
type RouterStatus struct {
	Settings
	Running, Writable, Configured, TunActive bool
}

type routerView struct {
	empty                        dashboard.EmptyStates
	host                         *Router
	state                        *ui.Signal[RouterStatus]
	busy                         *ui.Signal[bool]
	message                      *ui.Signal[string]
	failure                      *ui.Signal[string]
	tun, lan, port, subscription *ui.Signal[string]
	view                         *ui.Context
	sync                         func(bool)
}

func newRouter(host *Router, sync func(bool)) *routerView {
	return &routerView{host: host, sync: sync, view: ui.Current(), state: ui.NewSignal(RouterStatus{}),
		busy: ui.NewSignal(false), message: ui.NewSignal(""), failure: ui.NewSignal(""),
		tun: ui.NewSignal("auto"), lan: ui.NewSignal("auto"), port: ui.NewSignal(""), subscription: ui.NewSignal("")}
}

func (r *routerView) locked() bool { return r.busy.Get() || !r.state.Get().Writable }

func (r *routerView) run(action string) {
	if r.busy.Peek() {
		return
	}
	r.failure.Set("")
	r.message.Set("")
	if r.host.Call == nil {
		r.failure.Set("请从 LuCI 打开 YumeBox")
		return
	}
	draft := Settings{r.tun.Peek(), r.lan.Peek(), strings.TrimSpace(r.port.Peek()), strings.TrimSpace(r.subscription.Peek())}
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
		if link := draft.Subscription; link != "" {
			u, err := url.Parse(link)
			if err != nil || !strings.HasPrefix(link, "https://") || u.Hostname() == "" || strings.ContainsAny(link, "\"\\ \t\r\n") {
				r.failure.Set("请输入有效的 HTTPS 订阅链接。")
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
					"import_profile": "导入失败，请检查 YAML 格式和大小（不超过 8 MiB）。", "update_subscription": "更新失败，请检查已保存的订阅和网络。",
				}[action])
				return
			}
			if result == nil {
				return
			}
			r.state.Set(*result)
			if action == "status" || action == "save" {
				r.lan.Set(result.LAN)
				r.port.Set(result.Port)
				r.subscription.Set(result.Subscription)
			}
			if action == "status" || action == "save" || action == "tun" {
				r.tun.Set(result.Tun)
			}
			r.message.Set(map[string]string{"save": "已保存设置", "import_profile": "配置已导入", "update_subscription": "订阅已更新"}[action])
			r.sync(result.Running)
		})
	})
}

func (r *routerView) toolbar(pal *dashboard.Palette, configure func()) {
	running := func() bool { return r.state.Get().Running }
	importing := func() bool { return !running() && !r.state.Get().Configured }
	ui.Show(func() bool { return running() && paneWidth() >= 435 }, func() {
		dashboard.NetworkControls(pal, "出站网络", []dashboard.NetworkSwitch{{
			ID: "tun", Title: "TUN", Icon: "shield", On: func() bool { return r.state.Get().TunActive }, Toggle: func() { r.run("tun") },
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
	dashboard.PowerButton(pal, func() float32 {
		if narrow() {
			return 78
		}
		return 96
	}, title, title,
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
	action := func(label, action string) { ui.Button(label).Disabled(r.locked).OnClick(func() { r.run(action) }) }
	dashboard.SettingsGroup(pal, "配置文件", "", func() {
		dashboard.SettingRow(pal, false, "Mihomo Alpha", "", func() {
			ui.Text(func() string {
				if r.state.Get().Running {
					return "运行中"
				}
				return "未运行"
			}).Style(muted)
			ui.Button("刷新").Disabled(r.busy).OnClick(func() { r.run("status") })
			action("上传配置", "import_profile")
		})
		dashboard.SettingRow(pal, true, "订阅链接", "", func() {
			ui.TextInput(r.subscription).Password(true).Label("订阅链接").Placeholder("HTTPS").Disabled(r.locked).Style(s.Width(func() float32 { return min(440, contentWidth()-60) }), s.Height(32))
			action("更新订阅", "update_subscription")
		})
	})
	dashboard.SettingsGroup(pal, "网络", "仅修改运行副本，留空的端口跟随配置。", func() {
		choice := func(divider bool, label string, value *ui.Signal[string]) {
			dashboard.SettingRow(pal, divider, label, "", func() {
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
		choice(false, "虚拟网卡 (TUN)", r.tun)
		choice(true, "允许局域网连接", r.lan)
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
