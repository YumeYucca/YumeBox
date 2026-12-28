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
	PreviousOverride                                         string
	Tun, LAN, Port, Subscription, ID, Name, Content          string
	Stack, Device, MTU, StrictRoute, DNSHijack, RouteExclude string
}
type RouterStatus struct {
	ProfileTun      bool
	Problem         string
	ProxyActive     bool
	Library         *ProfileLibrary
	DefaultOverride string
	OverrideData    string
	Settings
	Running, Writable, Configured, TunActive bool
}

type routerView struct {
	stopTyping                   func()
	saveQueued                   bool
	baseline                     map[*ui.Signal[string]]string
	tr                           func(string) string
	inbound                      inboundForm
	empty                        dashboard.EmptyStates
	editor                       *ui.Signal[*profileEdit]
	host                         *Router
	state                        *ui.Signal[RouterStatus]
	pending                      *ui.Signal[string]
	selection                    *ui.Signal[string]
	failure                      *ui.Signal[string]
	savedOverride                *ui.Signal[string]
	overrideURL                  *ui.Signal[string]
	overrideLibrary              *ui.Signal[*model.OverrideLibrary]
	overrideData                 string
	tun, lan, port, subscription *ui.Signal[string]
	stack, device, mtu, strict   *ui.Signal[string]
	hijack, exclude              *ui.Signal[string]
	view                         *ui.Context
	sync                         func(string, bool)
}

func newRouter(host *Router, tr func(string) string, sync func(string, bool)) *routerView {
	r := &routerView{tr: tr, editor: ui.NewSignal[*profileEdit](nil), host: host, sync: sync, view: ui.Current(), state: ui.NewSignal(RouterStatus{}),
		pending: ui.NewSignal(""), selection: ui.NewSignal(""), failure: ui.NewSignal(""), savedOverride: ui.NewSignal(""),
		inbound: newInbounds(), stack: ui.NewSignal("auto"), strict: ui.NewSignal("auto"),
		device: ui.NewSignal(""), mtu: ui.NewSignal(""), hijack: ui.NewSignal(""), exclude: ui.NewSignal(""),
		tun: ui.NewSignal("auto"), lan: ui.NewSignal("auto"), port: ui.NewSignal(""), subscription: ui.NewSignal("")}
	r.baseline = r.snapshot()
	r.overrideURL = ui.NewSignal("")
	r.overrideLibrary = ui.NewSignal[*model.OverrideLibrary](nil)
	r.overrideData = "{}"
	ui.OnCleanup(r.cancelTyping)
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
	if r.host.Call == nil {
		r.failure.Set("请从 LuCI 打开 YumeBox")
		return
	}
	draft.Tun, draft.LAN, draft.Port = r.tun.Peek(), r.lan.Peek(), strings.TrimSpace(r.port.Peek())
	if action == "tun" {
		draft.Tun = "1"
		if r.state.Peek().TunActive {
			draft.Tun = "0"
		} else {
			draft.ProxyEnabled = "0"
		}
	}
	if action == "proxy" {
		draft.ProxyEnabled = "1"
		if r.state.Peek().ProxyActive {
			draft.ProxyEnabled = "0"
		} else {
			draft.Tun = "0"
		}
	}
	var sent map[*ui.Signal[string]]string
	if action == "save" {
		sent = r.snapshot()
		if problem := r.inbound.read(&draft, r.tr); problem != "" {
			r.failure.Set(problem)
			return
		}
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
			defer r.flushSettings()
			if action == "select" || action == "save" {
				defer r.finishSelection(draft.ID, failed || result == nil)
			}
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
					"override_save":    "覆写保存失败，请检查配置和服务状态。",
					"override_library": "覆写保存失败，请检查配置和服务状态。",
					"override_import":  "请选择 YAML 或 JavaScript 覆写文件",
					"override_url":     "覆写下载失败，请检查地址和网络",
					"override_builtin": "无法读取文件。",
				}[action])
				return
			}
			if result == nil {
				return
			}
			if action == "override_import" || action == "override_url" || action == "override_builtin" {
				r.receiveOverrides(action, draft, result.Content)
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
			if action == "status" || action == "override_save" || action == "override_library" {
				r.savedOverride.Set(result.DefaultOverride)
				if !r.loadOverrides(result.OverrideData) {
					return
				}
				if action == "override_library" && draft.Name != "" {
					r.overrideURL.Set("")
					if file, ok := r.overrideLibrary.Peek().Find(draft.Name); ok {
						r.openOverride(file, false)
					}
				}
			}
			if action == "status" || action == "save" {
				r.loadSettings(result.Settings, sent)
			} else if action == "tun" || action == "proxy" {
				r.tun.Set(result.Tun)
				r.inbound.enabled.Set(result.ProxyEnabled)
				r.baseline[r.tun] = result.Tun
				r.baseline[r.inbound.enabled] = result.ProxyEnabled
			}
			if action != "edit" && action != "delete" && action != "upload" && action != "subscribe" {
				r.sync(action, result.Running)
			}
		})
	})
}

func (r *routerView) toolbar(pal *dashboard.Palette, layout ui.Reader[dashboard.Layout], configure func(), currentMode func() string, setMode func(string)) {
	running := func() bool { return r.state.Get().Running }
	importing := func() bool { return !running() && !r.state.Get().Configured }
	// Keep the button steady across status changes, but let its text ellipsize
	// before a wide translation can push the mode picker out of the toolbar.
	const minPowerWidth = 96
	preferredWidth := float32(minPowerWidth)
	for _, key := range []string{"面板启动", "启动中", "停止", "停止中", "处理中", "面板导入配置"} {
		preferredWidth = max(preferredWidth, dashboard.ActionWidth(r.tr(key)))
	}
	modeWidth := dashboard.MiniTabsWidth(len(dashboard.RoutingModes)) + dashboard.MinModeGap
	powerWidth := func() float32 {
		return min(preferredWidth, max(minPowerWidth, layout.Get().Tools-modeWidth))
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
			room := layout.Get().Tools - powerWidth() - dashboard.ToolbarGap - modeWidth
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
	dashboard.PowerButton(pal, powerWidth, title, title,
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

func settingsColumn(content func(inset func() float32, field s.Attr)) {
	// Match the compact toolbar's 10 DIP inset inside the shared scroll area.
	gutter := func() float32 {
		if dashboard.PaneWidth() < dashboard.CompactPaneWidth {
			return dashboard.CompactHeaderInset
		}
		return dashboard.PageInset
	}
	inset := func() float32 {
		if dashboard.PaneWidth() < dashboard.CompactPaneWidth {
			return 12
		}
		return 20
	}
	fieldWidth := func() float32 {
		return min(218, max(140, dashboard.PaneWidth()-2*gutter()-2*inset()-140))
	}
	ui.Column().Style(s.Margin(func() s.Edges {
		x := gutter() - dashboard.PageInset
		return s.Pad(0, x, 0, x)
	}), s.Padding(10, 0, 2, 0), s.Gap(16)).Children(func() {
		content(inset, s.Of(s.Width(fieldWidth), s.MaxWidth(s.Fill), s.Height(34)))
	})
}

func (r *routerView) settings(pal *dashboard.Palette, language panelLanguage, tunnel bool) {
	settingsColumn(func(inset func() float32, field s.Attr) {
		r.networkSettings(pal, inset, field, language, tunnel)
		if tunnel {
			panelAbout(pal, r.tr, inset)
		}
	})
}

func (r *routerView) networkSettings(pal *dashboard.Palette, inset func() float32, field s.Attr, language panelLanguage, tunnel bool) {
	group := func(title, note string, rows func()) {
		dashboard.SettingsGroupWithInset(pal, r.tr(title), r.tr(note), inset, rows)
	}
	f := &r.inbound
	locked := func() bool {
		action := r.pending.Get()
		return !r.state.Get().Writable || (action != "" && action != "save")
	}
	tunLocked := func() bool { return locked() || !r.tunEnabled() }
	proxyLocked := func() bool { return locked() || f.enabled.Get() != "1" }
	options := map[string]string{"auto": r.tr("跟随配置"), "1": r.tr("开启"), "0": r.tr("面板关闭"), "off": r.tr("不接管"), "redirect": "Redirect", "tproxy": "TProxy", "mips": "MIPS", "gvisor": "gVisor", "mixed": "Mixed", "system": "System"}
	selector := func(divider bool, label string, value *ui.Signal[string], disabled func() bool, items ...string) {
		dashboard.SettingRow(pal, divider, r.tr(label), "", func() {
			ui.SelectNamed(value, items, func(v string) string { return options[v] }).Label(r.tr(label)).
				Disabled(disabled).OnChange(func() { r.chooseMode(value) }).Style(field)
		})
	}
	if !tunnel {
		language.picker(pal, inset, field)
		group("透明代理", "关闭接管后仍可保留协议和范围设置。", func() {
			selector(false, "启用透明代理", f.enabled, locked, "0", "1")
			selector(true, "TCP 模式", f.tcp, locked, "tproxy", "redirect", "off")
			selector(true, "UDP 模式", f.udp, locked, "tproxy", "off")
			selector(true, "路由器本机", f.local, proxyLocked, "1", "0")
			selector(true, "局域网设备", f.clients, proxyLocked, "1", "0")
			selector(true, "IPv6", f.ipv6, proxyLocked, "auto", "1", "0")
			ui.Text(r.tr("关闭 IPv6 接管后，IPv6 流量仍可直连。")).Style(muted, s.Padding(0, 0, 10, 0))
		})
	}
	fields := r.overrides()
	disabled := func(o overrideField) func() bool {
		switch o.key {
		case "tproxy_port":
			return func() bool { return locked() || !f.usesTProxy() }
		case "redir_port":
			return func() bool { return locked() || !f.usesRedirect() }
		case "tun_enabled":
			return locked
		default:
			if strings.HasPrefix(o.key, "tun_") {
				return tunLocked
			}
		}
		return locked
	}
	section := func(title, note string, items []overrideField) {
		group(title, note, func() {
			for i, o := range items {
				lock := disabled(o)
				if o.inherit == "auto" {
					choices := []string{"auto", "1", "0"}
					if o.key == "tun_stack" {
						choices = []string{"auto", "mips", "gvisor", "mixed", "system"}
					}
					selector(i > 0, o.label, o.value, lock, choices...)
					continue
				}
				label := r.tr(o.label)
				dashboard.SettingRow(pal, i > 0, label, "", func() {
					ui.TextInput(o.value).OnChange(r.typeSetting).OnSubmit(r.applySettings).
						Label(label).Disabled(lock).Style(field)
				})
			}
		})
	}
	if !tunnel {
		section("入站端口", "局域网访问只控制手动代理。端口留空时跟随配置，透明代理缺少端口时自动选择。", fields[:7])
		return
	}
	section("TUN 虚拟网卡", "", fields[7:11])
	section("TUN 路由", "仅对 TUN 生效。多个地址用逗号分隔，留空跟随配置。", fields[11:])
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
