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
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NetworkPreview contains only whitelisted network fields, never the subscription.
type NetworkPreview struct {
	Source, Effective, Actual, Settings, Changes map[string]any
	Previous                                     map[string]any
}
type networkReview struct {
	plan    *NetworkPreview
	resolve func(bool)
}

type overrideField struct {
	key, label, inherit string
	value               *ui.Signal[string]
}

func (r *routerView) overrides() []overrideField {
	f := &r.inbound
	return []overrideField{
		{"http_port", "HTTP 端口", "", f.http}, {"socks_port", "SOCKS 端口", "", f.socks}, {"mixed_port", "混合端口", "", r.port},
		{"redir_port", "Redirect 端口", "", f.redir}, {"tproxy_port", "TProxy 端口", "", f.tproxy},
		{"allow_lan", "局域网访问", "auto", r.lan}, {"bind_address", "监听地址", "", f.bind},
		{"tun_enabled", "虚拟网卡 (TUN)", "auto", r.tun}, {"tun_stack", "协议栈", "auto", r.stack},
		{"tun_device", "网卡名称", "", r.device}, {"tun_mtu", "MTU", "", r.mtu},
		{"tun_auto_route", "自动路由", "auto", f.route}, {"tun_auto_redirect", "自动重定向", "auto", f.redirect},
		{"tun_auto_detect", "自动检测出口接口", "auto", f.detect}, {"tun_strict_route", "严格路由", "auto", r.strict},
		{"tun_dns_hijack", "DNS 劫持", "", r.hijack}, {"tun_include_interface", "包含接口", "", f.include},
		{"tun_exclude_interface", "排除接口", "", f.exclude}, {"tun_route_exclude", "排除路由", "", r.exclude},
	}
}

func (r *routerView) remember() {
	f := &r.inbound
	r.baseline = make(map[*ui.Signal[string]]string)
	for _, o := range r.overrides() {
		r.baseline[o.value] = o.value.Peek()
	}
	for _, v := range []*ui.Signal[string]{f.enabled, f.tcp, f.udp, f.local, f.clients, f.ipv4, f.ipv6} {
		r.baseline[v] = v.Peek()
	}
}

func (r *routerView) syncQuick(v *ui.Signal[string], saved string) {
	if v.Peek() == r.baseline[v] {
		v.Set(saved)
	}
	r.baseline[v] = saved
}

func (r *routerView) refreshSettings() {
	for v, old := range r.baseline {
		if v.Peek() != old {
			r.review.Set(&networkReview{nil, func(ok bool) {
				if ok {
					r.run("status")
				}
			}})
			return
		}
	}
	r.run("status")
}

func (r *routerView) tunEnabled() bool {
	switch r.tun.Get() {
	case "1":
		return true
	case "0":
		return false
	}
	st := r.state.Get()
	if st.Network != nil {
		return st.Network.Source["tun_enabled"] == true
	}
	return st.TunActive
}

func (r *routerView) describe(v any) string {
	switch x := v.(type) {
	case nil:
		return r.tr("内核默认")
	case bool:
		if x {
			return r.tr("开启")
		}
		return r.tr("面板关闭")
	case []any:
		if len(x) == 0 {
			return "[]"
		}
		items := make([]string, 0, len(x))
		for _, i := range x {
			items = append(items, fmt.Sprint(i))
		}
		return strings.Join(items, ", ")
	default:
		return fmt.Sprint(x)
	}
}

func (r *routerView) networkDialog(pal *dashboard.Palette) {
	open := ui.NewSignal(false)
	finish := func(ok bool) {
		if d := r.review.Peek(); d != nil {
			r.review.Set(nil)
			d.resolve(ok)
		}
	}
	ui.Watch(r.review.Get, func(d, _ *networkReview) { open.Set(d != nil) })
	ui.Watch(open.Get, func(on, was bool) {
		if was && !on {
			finish(false)
		}
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Padding(16), s.Background(pal.Overlay))
		panel.Style(s.Width(480), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill), s.Padding(18), s.Gap(12), s.Radius(18), s.Background(pal.Popover)).Children(func() {
			ui.DynamicOn(r.review.Get, func(d *networkReview) {
				if d == nil {
					return
				}
				label := "应用"
				if d.plan == nil {
					ui.Text(r.tr("放弃未保存的修改并刷新？")).Style(heading)
					label = "刷新"
				} else {
					ui.Text(r.tr("应用网络设置")).Style(heading)
					ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Height(func() float32 { return min(390, r.view.Size().Get().Height*.52) })).Children(func() {
						ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() { r.reviewRows(d.plan, pal) })
					})
					ui.Text(r.tr("原始配置文件保持不变。")).Style(muted)
				}
				ui.Row().Style(row).Children(func() {
					ui.Spacer()
					ui.Button(r.tr("取消")).OnClick(func() { finish(false) })
					ui.PrimaryButton(r.tr(label)).OnClick(func() { finish(true) })
				})
			})
		})
	})
}

func (r *routerView) reviewRows(p *NetworkPreview, pal *dashboard.Palette) {
	line := func(key, value string) {
		ui.Text(r.tr(key)+"   "+value).Style(s.Width(s.Fill), s.FontSize(13), s.TextColor(pal.Text))
	}
	ui.Text(r.tr("配置覆写")).Style(heading)
	changes := 0
	for _, field := range r.overrides() {
		key := field.key
		value := p.Settings[key]
		if value == nil || value == "" || value == "auto" {
			if old, ok := p.Previous[key].(string); ok && old != "" && old != "auto" {
				var from any = old
				if field.inherit == "auto" && (old == "0" || old == "1") {
					from = old == "1"
				}
				line(field.label, r.describe(from)+" → "+r.tr("跟随配置")+" · "+r.describe(p.Source[key]))
				changes++
			}
			continue
		}
		if field.inherit == "auto" && (value == "0" || value == "1") {
			value = value == "1"
		}
		if key == "redir_port" && !p.redirect() || key == "tproxy_port" && !p.tproxy() || strings.HasPrefix(key, "tun_") && key != "tun_enabled" && p.Effective["tun_enabled"] != true {
			line(field.label, r.describe(value)+" · "+r.tr("未生效"))
		} else {
			line(field.label, r.describe(p.Source[key])+" → "+r.describe(value))
		}
		changes++
	}
	if changes == 0 {
		ui.Text(r.tr("跟随配置")).Style(muted)
	}
	ui.Text(r.tr("透明代理")).Style(heading)
	if p.Settings["proxy_enabled"] == "1" {
		for _, key := range []string{"tcp", "udp"} {
			mode := map[any]string{"redirect": "Redirect", "tproxy": "TProxy", "off": r.tr("不接管")}[p.Settings[key+"_mode"]]
			line(strings.ToUpper(key)+" 模式", mode)
		}
		line("路由器本机", r.describe(p.Settings["router_proxy"] == "1"))
		line("局域网设备", r.describe(p.Settings["lan_proxy"] == "1"))
		line("IPv4", r.describe(p.Settings["ipv4_proxy"] == "1"))
		line("IPv6", r.describe(p.Changes["v6"] == float64(1)))
		ui.Text(r.tr("运行时调整")).Style(heading)
		for _, kind := range []string{"redir", "tproxy"} {
			if n, ok := p.Changes[kind].(float64); ok && n > 0 {
				name, reuse := "TProxy", "reuseTProxy"
				if kind == "redir" {
					name, reuse = "Redirect", "reuseRedir"
				}
				action := "创建监听器"
				if p.Changes[reuse] == float64(1) {
					action = "复用监听器"
				}
				line(action, fmt.Sprintf("%s · %.0f", name, n))
			}
		}
		if r.describe(p.Effective["mark"]) != r.describe(p.Source["mark"]) {
			line("防循环标记", r.describe(p.Effective["mark"]))
		}
		if p.Changes["paused"] == true {
			ui.Text(r.tr("透明代理接管期间暂停 TUN 自动路由和自动重定向。")).Style(s.TextColor(pal.Attention))
		}
	} else {
		ui.Text(r.tr("面板关闭")).Style(muted)
	}
	line("虚拟网卡 (TUN)", r.describe(p.Effective["tun_enabled"]))
	line("局域网访问", r.describe(p.Effective["allow_lan"]))
}

func (p *NetworkPreview) redirect() bool {
	return p.Settings["proxy_enabled"] == "1" && p.Settings["tcp_mode"] == "redirect"
}
func (p *NetworkPreview) tproxy() bool {
	return p.Settings["proxy_enabled"] == "1" && (p.Settings["tcp_mode"] == "tproxy" || p.Settings["udp_mode"] == "tproxy")
}
