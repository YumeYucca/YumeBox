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
	"net/url"
	"strconv"
	"strings"
	"syscall/js"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func init() {
	location := js.Global().Get("location")
	// Browser location.hostname already brackets IPv6 literals.
	endpoint = location.Get("protocol").String() + "//" + location.Get("hostname").String() + ":9090"

	// The standalone site cannot invoke LuCI RPC without the authenticated parent.
	if location.Get("pathname").String() == "/yumebox/" {
		management = func() func() {
			return func() {
				ui.Text("路由器服务").Style(s.FontWeight(650), s.FontSize(16))
				ui.Text("在 LuCI 中管理启停、订阅、TUN 和局域网访问。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.Button("打开 LuCI 管理").OnClick(func() {
					js.Global().Call("open", "/cgi-bin/luci/admin/services/yumebox?panel=1", "_blank", "noopener,noreferrer")
				})
			}
		}
	}
	// frameElement is null for standalone Pages and cross-origin embeds.
	if js.Global().Get("frameElement").Truthy() {
		router := js.Global().Get("parent").Get("yumeboxRouter")
		if router.Type() == js.TypeFunction {
			management = func() func() { return routerPanel(router) }
		}
	}
}

func routerPanel(router js.Value) func() {
	view := ui.Current()
	status, message := ui.NewSignal("正在读取…"), ui.NewSignal("")
	enabled, subscription := ui.NewSignal(false), ui.NewSignal("")
	tun, allowLAN, port := ui.NewSignal("auto"), ui.NewSignal("auto"), ui.NewSignal("")
	writable, busy, failed := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	locked := func() bool { return busy.Get() || !writable.Get() }
	run := func(action, success, failure string) {
		if busy.Peek() {
			return
		}
		link := subscription.Peek()
		mixedPort := strings.TrimSpace(port.Peek())
		if action == "save" && mixedPort != "" {
			n, err := strconv.ParseUint(mixedPort, 10, 16)
			if err != nil || n == 0 {
				failed.Set(true)
				message.Set("混合端口请填 1–65535，留空跟随配置。")
				return
			}
			mixedPort = strconv.FormatUint(n, 10)
		}
		if action == "save" && link != "" {
			u, err := url.Parse(link)
			if err != nil || !strings.HasPrefix(link, "https://") || u.Hostname() == "" || strings.ContainsAny(link, "\"\\ \t\r\n") {
				failed.Set(true)
				message.Set("请输入有效的 HTTPS 订阅链接。")
				return
			}
		}
		busy.Set(true)
		failed.Set(false)
		message.Set("正在处理…")
		var done, reject js.Func
		finish := func(result js.Value, err bool) {
			done.Release()
			reject.Release()
			view.Post(func() {
				busy.Set(false)
				failed.Set(err)
				if err {
					message.Set(failure)
					return
				}
				if result.IsNull() {
					message.Set("")
					return
				}
				writable.Set(result.Get("writable").Truthy())
				if result.Get("running").Truthy() {
					status.Set("运行中")
				} else {
					status.Set("未运行")
				}
				if action == "status" || action == "save" {
					enabled.Set(result.Get("enabled").Bool())
					tun.Set(result.Get("tun").String())
					allowLAN.Set(result.Get("allowLAN").String())
					port.Set(result.Get("port").String())
					subscription.Set(result.Get("subscription").String())
				}
				message.Set(success)
			})
		}
		done = js.FuncOf(func(_ js.Value, args []js.Value) any {
			finish(args[0], false)
			return nil
		})
		reject = js.FuncOf(func(js.Value, []js.Value) any {
			finish(js.Undefined(), true)
			return nil
		})
		network := map[string]any{"tun": tun.Peek(), "allowLAN": allowLAN.Peek(), "port": mixedPort}
		router.Invoke(action, enabled.Peek(), link, network).Call("then", done, reject)
	}
	refresh := func() { run("status", "", "无法读取路由器状态，请重新登录 LuCI。") }
	row := s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Wrap(true))
	muted := s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	choice := func(label string, value *ui.Signal[string]) {
		ui.Row().Style(row).Children(func() {
			ui.Text(label).Style(s.Grow(1))
			ui.SelectNamed(value, []string{"auto", "1", "0"}, func(v string) string {
				switch v {
				case "1":
					return "开启"
				case "0":
					return "关闭"
				default:
					return "跟随配置"
				}
			}).Label(label).Disabled(locked).Style(s.MinWidth(124), s.Width(124))
		})
	}
	refresh()
	return func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("路由器服务").Style(s.FontWeight(650), s.FontSize(16))
			ui.Text(status).Style(muted, s.Grow(1))
			ui.Button("刷新").Disabled(busy).OnClick(refresh)
		})
		ui.Row().Style(row).Children(func() {
			ui.Toggle(enabled, "启用服务").Disabled(locked)
		})
		choice("虚拟网卡 (TUN)", tun)
		choice("允许局域网连接", allowLAN)
		ui.Row().Style(row).Children(func() {
			ui.Text("混合端口").Style(s.Grow(1))
			ui.TextInput(port).Label("混合端口").Placeholder("跟随配置").Disabled(locked).Style(s.Width(124), s.Height(36))
		})
		ui.Text("只修改运行副本。端口留空时跟随配置。").Style(muted)
		ui.Show(func() bool { return allowLAN.Get() == "1" }, func() {
			ui.Text("请用防火墙限制代理端口的访问范围，避免从公网访问。").Style(muted)
		})
		ui.TextInput(subscription).Password(true).Label("订阅链接").Placeholder("HTTPS 订阅链接（可选）").Disabled(locked).Style(s.Width(s.Fill), s.Height(38))
		ui.Row().Style(row).Children(func() {
			ui.PrimaryButton("保存并应用").Disabled(locked).OnClick(func() {
				run("save", "已应用服务设置。", "应用失败，请检查配置文件和服务状态。")
			})
			ui.Button("上传配置").Disabled(locked).OnClick(func() {
				run("import_profile", "配置已导入。", "导入失败，请检查 YAML 格式和大小（不超过 8 MiB）。")
			})
			ui.Button("更新订阅").Disabled(locked).OnClick(func() {
				run("update_subscription", "订阅已更新。", "更新失败，请检查已保存的订阅和网络。")
			})
		})
		ui.Text("先导入可信配置，再启用服务。更新订阅使用已保存的链接。").Style(muted)
		ui.Show(func() bool { return message.Get() != "" }, func() {
			ui.Show(failed, func() {
				ui.Text(message).Style(s.TextColor(s.Palette.Danger))
			}, func() {
				ui.Text(message).Style(muted)
			})
		})
	}
}
