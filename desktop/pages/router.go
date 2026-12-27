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
	Confirm         func(*NetworkPreview, func(bool))
	Endpoint, Token string
	Call            func(string, Settings, func(*RouterStatus, bool))
}

type Settings struct {
	Reset bool
	Inbounds
	Tun, LAN, Port, Subscription, ID, Name, Content          string
	Stack, Device, MTU, StrictRoute, DNSHijack, RouteExclude string
}
type RouterStatus struct {
	Network     *NetworkPreview
	Problem     string
	ProxyActive bool
	Library     *ProfileLibrary
	Settings
	Running, Writable, Configured, TunActive bool
}

type routerView struct {
	review                       *ui.Signal[*networkReview]
	reset                        *ui.Signal[bool]
	baseline                     map[*ui.Signal[string]]string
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
	r := &routerView{tr: tr, editor: ui.NewSignal[*profileEdit](nil), host: host, sync: sync, view: ui.Current(), state: ui.NewSignal(RouterStatus{}),
		review: ui.NewSignal[*networkReview](nil), reset: ui.NewSignal(false),
		pending: ui.NewSignal(""), message: ui.NewSignal(""), failure: ui.NewSignal(""),
		inbound: newInbounds(), stack: ui.NewSignal("auto"), strict: ui.NewSignal("auto"),
		device: ui.NewSignal(""), mtu: ui.NewSignal(""), hijack: ui.NewSignal(""), exclude: ui.NewSignal(""),
		tun: ui.NewSignal("auto"), lan: ui.NewSignal("auto"), port: ui.NewSignal(""), subscription: ui.NewSignal("")}
	host.Confirm = func(plan *NetworkPreview, resolve func(bool)) {
		r.view.Post(func() { r.review.Set(&networkReview{plan, resolve}) })
	}
	r.remember()
	return r
}

func (r *routerView) busy() bool { return r.pending.Get() != "" }

func (r *routerView) locked() bool { return r.busy() || !r.state.Get().Writable }

func (r *routerView) run(action string) { r.execute(action, Settings{}) }

func (r *routerView) readTunnel(draft *Settings) string {
	for _, v := range []*string{&draft.Include, &draft.Exclude} {
		names := model.NetworkList(*v)
		for _, n := range names {
			if n == "[]" && len(names) == 1 {
				continue
			}
			if len(n) > 15 || n == "." || n == ".." || strings.Trim(n, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.-") != "" {
				return "接口名称无效，请用逗号分隔。"
			}
		}
		*v = strings.Join(names, ",")
	}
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
		draft.Reset = r.reset.Peek()
		if r.tunEnabled() {
			if problem := r.readTunnel(&draft); problem != "" {
				r.failure.Set(problem)
				return
			}
		} else {
			draft.Stack, draft.Device, draft.MTU, draft.StrictRoute = r.stack.Peek(), r.device.Peek(), r.mtu.Peek(), r.strict.Peek()
			draft.DNSHijack, draft.RouteExclude = r.hijack.Peek(), r.exclude.Peek()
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
			if action == "status" || action == "save" {
				r.tun.Set(result.Tun)
				r.reset.Set(false)
				r.remember()
			} else if action == "tun" {
				r.syncQuick(r.tun, result.Tun)
			} else if action == "proxy" {
				r.syncQuick(r.inbound.enabled, result.ProxyEnabled)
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

func (r *routerView) toolbar(pal *dashboard.Palette, layout ui.Reader[dashboard.Layout], configure func(), currentMode func() string, setMode func(string)) {
	running := func() bool { return r.state.Get().Running }
	importing := func() bool { return !running() && !r.state.Get().Configured }
	// Reserve the longest power label even when the page pill shrinks. Give
	// the mode tabs priority over the optional TUN shortcut's text.
	powerWidth := float32(96)
	for _, key := range []string{"面板启动", "启动中", "停止", "停止中", "处理中", "面板导入配置"} {
		powerWidth = max(powerWidth, dashboard.ActionWidth(r.tr(key)))
	}
	font := s.Of(s.FontSize(12.5), s.FontWeight(500), s.SingleLine(true))
	controls := []dashboard.NetworkSwitch{
		{ID: "proxy", Title: r.tr("透明代理"), Icon: "globe", On: func() bool { return r.state.Get().ProxyActive }, Toggle: func() { r.run("proxy") }},
		{ID: "tun", Title: "TUN", Icon: "shield", On: func() bool { return r.state.Get().TunActive }, Toggle: func() { r.run("tun") }},
	}
	full := float32(6)
	for _, item := range controls {
		full += 2*10 + 16 + 5 + ui.Current().ShapeText(item.Title, font, 0).Width
	}
	ui.Show(running, func() {
		ui.DynamicOn(func() int {
			room := layout.Get().Tools - powerWidth - 2*dashboard.ToolbarGap - dashboard.MiniTabsWidth(len(dashboard.RoutingModes))
			if room >= full {
				return 2
			}
			if room >= 4+2*dashboard.ToolbarHeight {
				return 1
			}
			if room >= dashboard.ToolbarHeight {
				return 0
			}
			return -1
		}, func(size int) {
			if size > 0 {
				dashboard.NetworkControls(pal, r.tr("流量接管"), controls, font, size == 1, r.locked)
				return
			}
			open := ui.NewSignal(false)
			title := r.tr("流量接管")
			if size < 0 {
				title = r.tr("运行模式")
			}
			button := ui.ButtonBase().Label(title).Key("network-menu").Style(s.Width(dashboard.ToolbarHeight), s.Height(dashboard.ToolbarHeight), s.Radius(10), s.Background(pal.Track), s.Align(s.Center), s.Justify(s.Center)).Children(func() { dashboard.Symbol("globe", 17) })
			menu := button.MenuBase(open)
			menu.Popup(func(panel ui.Element) {
				panel.Style(s.Width(206), s.Padding(6), s.Gap(3), s.Radius(12), s.Background(pal.Popover)).Children(func() {
					item := func(label string, active func() bool, choose func()) {
						menu.Item().Label(label).Disabled(r.locked).Style(s.Height(38), s.Padding(0, 10), s.Radius(8), s.Align(s.Center), s.Hover(s.Background(pal.RowHover))).OnClick(choose).Children(func() {
							ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
							ui.Show(active, func() { ui.Text("✓").Style(s.TextColor(pal.ToolActive)) })
						})
					}
					if size < 0 {
						for _, mode := range dashboard.RoutingModes {
							item(r.tr(mode.Key), func() bool { return currentMode() == mode.ID }, func() { setMode(mode.ID) })
						}
					}
					for _, part := range controls {
						item(part.Title, part.On, part.Toggle)
					}
				})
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
		ui.DynamicOn(func() *NetworkPreview { return r.state.Get().Network }, func(*NetworkPreview) {
			r.networkSettings(pal, width, language)
		})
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
	f := &r.inbound
	tunLocked := func() bool { return r.locked() || !r.tunEnabled() }
	proxyLocked := func() bool { return r.locked() || f.enabled.Get() != "1" }
	options := map[string]string{"auto": r.tr("跟随配置"), "1": r.tr("开启"), "0": r.tr("面板关闭"), "off": r.tr("不接管"), "redirect": "Redirect", "tproxy": "TProxy", "mips": "MIPS", "gvisor": "gVisor", "mixed": "Mixed", "system": "System"}
	selector := func(divider bool, label string, value *ui.Signal[string], disabled func() bool, items ...string) {
		dashboard.SettingRow(pal, divider, r.tr(label), "", func() {
			ui.SelectNamed(value, items, func(v string) string { return options[v] }).Label(r.tr(label)).Disabled(disabled).Style(field)
		})
	}
	group("透明代理", "关闭接管后仍可保留协议和范围设置。", func() {
		selector(false, "启用透明代理", f.enabled, r.locked, "0", "1")
		selector(true, "TCP 模式", f.tcp, r.locked, "tproxy", "redirect", "off")
		selector(true, "UDP 模式", f.udp, r.locked, "tproxy", "off")
		selector(true, "路由器本机", f.local, proxyLocked, "1", "0")
		selector(true, "局域网设备", f.clients, proxyLocked, "1", "0")
		selector(true, "IPv4", f.ipv4, proxyLocked, "1", "0")
		selector(true, "IPv6", f.ipv6, proxyLocked, "auto", "1", "0")
		ui.Text(r.tr("仅限 TProxy 和 Redirect。关闭某个 IP 版本会绕过接管，流量仍可直连。")).Style(muted, s.Padding(0, 0, 10, 0))
	})
	fields := r.overrides()
	disabled := func(o overrideField) func() bool {
		switch o.key {
		case "tproxy_port":
			return func() bool { return r.locked() || !f.usesTProxy() }
		case "redir_port":
			return func() bool { return r.locked() || !f.usesRedirect() }
		case "tun_enabled":
			return r.locked
		default:
			if strings.HasPrefix(o.key, "tun_") {
				return tunLocked
			}
		}
		return r.locked
	}
	section := func(title, note string, items []overrideField) {
		group(title, note, func() {
			for i, o := range items {
				lock := disabled(o)
				dashboard.SettingRow(pal, i > 0, r.tr(o.label), "", func() {
					label := r.tr(o.label)
					ui.Column().Style(s.Gap(3), s.MinWidth(0), s.MaxWidth(s.Fill)).Children(func() {
						if o.inherit == "auto" {
							choices := []string{"auto", "1", "0"}
							if o.key == "tun_stack" {
								choices = []string{"auto", "mips", "gvisor", "mixed", "system"}
							}
							ui.SelectNamed(o.value, choices, func(v string) string { return options[v] }).Label(label).Disabled(lock).Style(field)
						} else {
							hint := r.tr("跟随配置")
							if info := r.state.Peek().Network; info != nil && info.Source[o.key] != nil {
								hint += " · " + r.describe(info.Source[o.key])
							}
							ui.TextInput(o.value).Label(label).Placeholder(hint).Disabled(lock).Style(field)
						}
						ui.Text(func() string {
							state := r.state.Get()
							if (o.key == "tun_auto_route" || o.key == "tun_auto_redirect") && r.tunEnabled() && f.enabled.Get() == "1" {
								return r.tr("透明代理接管中")
							}
							if lock() && !r.locked() {
								return r.tr("未生效")
							}
							status := r.tr("跟随配置")
							if o.value.Get() != o.inherit {
								status = r.tr("已覆写")
							} else if state.Network != nil && state.Network.Source[o.key] == nil {
								status = r.tr("内核默认")
							}
							if state.Network != nil {
								if live := state.Network.Actual[o.key]; state.Running && live != nil {
									return status + " · " + fmt.Sprintf(r.tr("当前 %s"), r.describe(live))
								}
								if o.inherit == "auto" && state.Network.Source[o.key] != nil {
									return status + " · " + r.describe(state.Network.Source[o.key])
								}
							}
							return status
						}).Style(muted, s.SingleLine(true), s.MaxWidth(func() float32 { return min(218, max(140, width()-2*inset()-140)) }), s.Ellipsis("…")).TooltipTruncated()
					})
				})
			}
		})
	}
	section("入站端口", "局域网访问只控制手动代理。端口留空跟随配置。", fields[:7])
	section("TUN 虚拟网卡", "留空沿用配置或内核默认值。", fields[7:11])
	section("TUN 路由", "仅对 TUN 生效。多个地址用逗号分隔，留空跟随配置。", fields[11:])
	count := func() int {
		n := 0
		for _, o := range fields {
			if strings.TrimSpace(o.value.Get()) != o.inherit {
				n++
			}
		}
		return n
	}
	ui.Row().Style(row).Children(func() {
		ui.Text(func() string { return fmt.Sprintf(r.tr("已覆写 %d 项"), count()) }).Style(muted, s.Grow(1))
		ui.Button(r.tr("恢复全部跟随")).Disabled(func() bool { return r.locked() || count() == 0 }).OnClick(func() {
			for _, o := range fields {
				o.value.Set(o.inherit)
			}
			r.reset.Set(true)
			r.message.Set("")
			r.failure.Set("")
		})
	})
	ui.Row().Style(row).Children(func() {
		ui.Text(func() string { return r.tr(r.message.Get()) }).Style(muted, s.Grow(1))
		ui.Button(r.tr("刷新")).Disabled(r.busy).OnClick(r.refreshSettings)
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
