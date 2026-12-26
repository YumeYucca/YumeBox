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
		var done, reject js.Func
		release := func() { done.Release(); reject.Release() }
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
			finish(&pages.RouterStatus{
				Library:  library,
				Writable: v.Get("writable").Truthy(), Running: v.Get("running").Truthy(), Configured: v.Get("configured").Truthy(),
				TunActive: v.Get("tunActive").Truthy(),
				Settings: pages.Settings{
					Tun: value("tun", "auto"), LAN: value("allowLAN", "auto"), Port: value("port", ""),
					Stack: value("stack", "auto"), Device: value("device", ""), MTU: value("mtu", ""),
					StrictRoute: value("strictRoute", "auto"), DNSHijack: value("dnsHijack", ""), RouteExclude: value("routeExclude", ""),
				},
			}, false)
			return nil
		})
		reject = js.FuncOf(func(js.Value, []js.Value) any { defer release(); finish(nil, true); return nil })
		parent.Call("yumeboxRouter", action, map[string]any{
			"id": settings.ID, "name": settings.Name, "content": settings.Content, "subscription": settings.Subscription, "tun": settings.Tun, "allowLAN": settings.LAN, "port": settings.Port,
			"stack": settings.Stack, "device": settings.Device, "mtu": settings.MTU,
			"strictRoute": settings.StrictRoute, "dnsHijack": settings.DNSHijack, "routeExclude": settings.RouteExclude,
		}).Call("then", done, reject)
	}
}
