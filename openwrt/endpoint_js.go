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

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/YumeYucca/YumeBox/desktop/pages"
)

func init() {
	window := js.Global()
	parent := window.Get("parent")
	if !window.Get("frameElement").Truthy() || parent.Get("yumeboxRouter").Type() != js.TypeFunction {
		window.Get("location").Call("replace", "/cgi-bin/luci/admin/services/yumebox?panel=1")
		return
	}
	location := parent.Get("location")
	router.Endpoint = location.Get("origin").String() + location.Get("pathname").String()
	router.Token = parent.Get("L").Get("env").Get("token").String()
	router.Call = func(action string, settings pages.Settings, finish func(*pages.RouterStatus, bool)) {
		var done, reject, confirm js.Func
		release := func() { done.Release(); reject.Release(); confirm.Release() }
		decode := func(v js.Value) *pages.NetworkPreview {
			var plan pages.NetworkPreview
			if json.Unmarshal([]byte(window.Get("JSON").Call("stringify", v).String()), &plan) != nil {
				return nil
			}
			return &plan
		}
		confirm = js.FuncOf(func(_ js.Value, args []js.Value) any {
			plan, resolve := decode(args[0]), args[1]
			if plan == nil || router.Confirm == nil {
				resolve.Invoke(false)
				return nil
			}
			router.Confirm(plan, func(ok bool) { resolve.Invoke(ok) })
			return nil
		})
		done = js.FuncOf(func(_ js.Value, args []js.Value) any {
			defer release()
			v := args[0]
			if v.IsNull() {
				finish(nil, false)
				return nil
			}
			if action == "read" || action == "details" {
				finish(&pages.RouterStatus{Settings: pages.Settings{Content: v.Get("content").String(), Subscription: v.Get("source").String()}}, false)
				return nil
			}
			library, err := pages.DecodeLibrary(js.Global().Get("JSON").Call("stringify", v.Get("library")).String())
			if err != nil {
				finish(nil, true)
				return nil
			}
			value := func(key, fallback string) string {
				if field := v.Get(key); field.Type() == js.TypeString && field.String() != "" {
					return field.String()
				}
				return fallback
			}
			network := decode(js.ValueOf(map[string]any{"source": v.Get("source"), "actual": v.Get("actual")}))
			finish(&pages.RouterStatus{
				Network:  network,
				Library:  library,
				Writable: v.Get("writable").Truthy(), Running: v.Get("running").Truthy(), Configured: v.Get("configured").Truthy(),
				TunActive:   v.Get("tunActive").Truthy(),
				ProxyActive: v.Get("proxyActive").Truthy(),
				Settings: pages.Settings{
					Inbounds: pages.Inbounds{
						ProxyEnabled: value("proxyEnabled", "0"),
						TCPMode:      value("tcpMode", "tproxy"), UDPMode: value("udpMode", "tproxy"), TunRoute: value("tunRoute", "auto"),
						Redirect: value("redirect", "auto"), Detect: value("detect", "auto"), Include: value("include", ""), Exclude: value("exclude", ""), Bind: value("bind", ""),
						RouterProxy: value("routerProxy", "1"), LANProxy: value("lanProxy", "1"),
						IPv4Proxy: value("ipv4Proxy", "1"), IPv6Proxy: value("ipv6Proxy", "auto"),
						HTTPPort: value("httpPort", ""), SocksPort: value("socksPort", ""),
						RedirPort: value("redirPort", ""), TProxyPort: value("tproxyPort", ""),
					},
					Tun: value("tun", "auto"), LAN: value("allowLAN", "auto"), Port: value("port", ""),
					Stack: value("stack", "auto"), Device: value("device", ""), MTU: value("mtu", ""),
					StrictRoute: value("strictRoute", "auto"), DNSHijack: value("dnsHijack", ""), RouteExclude: value("routeExclude", ""),
				},
			}, false)
			return nil
		})
		reject = js.FuncOf(func(_ js.Value, args []js.Value) any {
			defer release()
			var reason string
			if len(args) > 0 && args[0].Type() == js.TypeObject {
				reason = map[string]string{
					"YB_TPROXY_PORT":    "请填写 TProxy 端口，或在配置中指定 tproxy-port。",
					"YB_REDIR_PORT":     "请填写 Redirect 端口，或在配置中指定 redir-port。",
					"YB_PORT_CONFLICT":  "透明代理端口不能与其他入站端口重复。",
					"YB_PORT_BUSY":      "入站端口已被其他服务占用，请更换端口。",
					"YB_ROLLBACK":       "应用失败，未能确认原设置已恢复，请检查服务和系统日志。",
					"YB_MARK_CONFLICT":  "配置的路由标记与 TProxy 策略路由冲突。",
					"YB_ROUTE_REQUIRED": "自动重定向需要自动路由。",
					"YB_STALE":          "配置已变更，请刷新后重试。",
					"YB_INVALID":        "应用失败，请检查配置和服务状态。",
					"YB_NO_FAMILY":      "请至少开启一种 IP 协议。",
				}[args[0].Get("message").String()]
			}
			finish(&pages.RouterStatus{Problem: reason}, true)
			return nil
		})
		parent.Call("yumeboxRouter", action, map[string]any{
			"id": settings.ID, "name": settings.Name, "content": settings.Content, "subscription": settings.Subscription, "tun": settings.Tun, "allowLAN": settings.LAN, "port": settings.Port,
			"stack": settings.Stack, "device": settings.Device, "mtu": settings.MTU,
			"proxyEnabled": settings.ProxyEnabled,
			"redirect":     settings.Redirect, "detect": settings.Detect, "include": settings.Include, "exclude": settings.Exclude, "bind": settings.Bind, "reset": settings.Reset,
			"tcpMode": settings.TCPMode, "udpMode": settings.UDPMode, "tunRoute": settings.TunRoute,
			"routerProxy": settings.RouterProxy, "lanProxy": settings.LANProxy,
			"ipv4Proxy": settings.IPv4Proxy, "ipv6Proxy": settings.IPv6Proxy,
			"httpPort": settings.HTTPPort, "socksPort": settings.SocksPort,
			"redirPort": settings.RedirPort, "tproxyPort": settings.TProxyPort,
			"strictRoute": settings.StrictRoute, "dnsHijack": settings.DNSHijack, "routeExclude": settings.RouteExclude,
		}, confirm).Call("then", done, reject)
	}
}
