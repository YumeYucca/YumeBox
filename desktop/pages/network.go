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

// NetworkStatus holds the source profile and the active controller values.
type NetworkStatus struct {
	Source, Actual map[string]any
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
			r.confirmRefresh.Set(true)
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

func (r *routerView) refreshDialog(pal *dashboard.Palette) {
	ui.DialogBase(r.confirmRefresh, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Padding(16), s.Background(pal.Overlay))
		panel.Style(s.Width(480), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill), s.Padding(18), s.Gap(12), s.Radius(18), s.Background(pal.Popover)).Children(func() {
			ui.Text(r.tr("放弃未保存的修改并刷新？")).Style(heading)
			ui.Row().Style(row).Children(func() {
				ui.Spacer()
				ui.Button(r.tr("取消")).OnClick(func() { r.confirmRefresh.Set(false) })
				ui.PrimaryButton(r.tr("刷新")).OnClick(func() {
					r.confirmRefresh.Set(false)
					r.run("status")
				})
			})
		})
	})
}
