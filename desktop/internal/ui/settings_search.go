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

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type settingsSearchEntry struct {
	page, title, detail string
	keywords            []string
}

type settingsSearchGroup struct {
	page    settingsPage
	entries []settingsSearchEntry
}

var settingsSearchEntries = []settingsSearchEntry{
	{"system-proxy", "系统代理", "系统代理和 TUN 可同时开启。关闭两者后，内核继续运行。", []string{"proxy", "网络"}},
	{"system-proxy", "代理方式", "自动 PAC", []string{"manual", "手动代理"}},
	{"system-proxy", "PAC 脚本", "自动 PAC", []string{"FindProxyForURL", "脚本", "mixed-port"}},
	{"system-proxy", "代理地址", "绕过列表", []string{"host", "bypass", "localhost"}},
	{"system-proxy", "监听端口", "系统代理、混合端口等统一使用此端口", []string{"port", "mixed-port"}},
	{"system-proxy", "允许局域网连接", "允许局域网内其他设备通过本机代理端口连接", []string{"lan", "allow-lan", "局域网", "共享"}},
	{"tun", "虚拟网卡", "网卡参数", []string{"网络", "tun"}},
	{"tun", "栈", "MIPS / gVisor / Mixed / System", []string{"stack", "协议栈"}},
	{"tun", "MTU", "1280–9000", []string{"传输"}},
	{"tun", "IPv6", "虚拟网卡", nil},
	{"tun", "网卡名称", "虚拟网卡", []string{"device", "utun"}},
	{"tun", "自动路由", "严格路由", []string{"auto-route", "strict-route"}},
	{"tun", "自动检测出口网卡", "虚拟网卡", []string{"auto-detect-interface"}},
	{"tun", "DNS 劫持", "排除路由", []string{"dns-hijack", "route-exclude-address", "CIDR"}},
	{"kernel", "内核版本", "当前内核", []string{"kernel", "mihomo", "alpha", "smart", "内核", "切换"}},
	{"kernel", "内核下载与管理", "在线下载 Mihomo 系列内核，或导入自编译版本。", []string{"kernel", "download", "mihomo", "alpha", "stable", "smart", "custom", "下载", "导入", "卸载"}},
	{"kernel", "内核服务", "管理内核服务", []string{"service", "install", "start", "restart", "repair", "uninstall", "安装", "启动", "重启", "修复", "卸载", "管理员"}},
	{"controller", "控制其他 Mihomo 实例", "通过外部控制器获取和切换节点，查看连接与流量。不会开放本机控制接口。", []string{"controller", "remote", "远程", "外部"}},
	{"controller", "控制器地址", "访问密钥", []string{"secret", "url", "密钥"}},
	{"startup", "开机启动", "登录系统时启动 YumeBox", []string{"login", "自启"}},
	{"startup", "静默启动", "启动时隐藏主窗口，直接驻留托盘", []string{"silent", "minimized", "tray", "隐藏", "静默", "托盘"}},
	{"startup", "启动时连接", "启动时恢复系统代理和 TUN。关闭后，启用 TUN 的配置需手动启动。", []string{"proxy", "代理"}},
	{"startup", "崩溃后重启", "内核异常退出时自动重启", []string{"restart"}},
	{"startup", "状态通知", "显示状态变化通知", []string{"notify"}},
	{"startup", "关闭后驻留托盘", "关闭窗口时保留托盘图标", []string{"tray"}},
	{"appearance", "界面主题", "浅色、深色或跟随系统", []string{"theme", "主题", "外观", "浅色", "深色"}},
	{"appearance", "窗口材质", "用于设置窗口的侧栏和外沿", []string{"material", "mica", "acrylic", "系统材质"}},
	{"appearance", "界面语言", "显示语言", []string{"language", "语言"}},
	{"appearance", "显示日志页面", "", []string{"log", "日志"}},
	{"appearance", "界面字体", model.DefaultFont, []string{"font", "字体", "family", "系统字体列表"}},
	{"appearance", "字号", "界面文字大小", []string{"size", "字号", "大小"}},
	{"appearance", "字重", "界面文字粗细", []string{"weight", "字重", "粗细"}},
	{"about", "内核", "Mihomo Alpha", []string{"alpha"}},
	{"about", "版本", "YumeBox", []string{"version", "平台", "架构"}},
	{"about", "开源协议", "AGPL-3.0-only", []string{"license", "许可", "协议"}},
	{"about", "内置字体许可", model.DefaultFont, []string{"font", "license", "授权"}},
	{"about", "源代码", "GitHub", []string{"source", "仓库"}},
	{"about", "反馈问题", "GitHub Issues", []string{"bug", "feedback"}},
}

func (a *workspace) settingsSearchResults(query string) []settingsSearchGroup {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	groups := make([]settingsSearchGroup, 0, len(settingsPages))
	for _, page := range settingsPages {
		var entries []settingsSearchEntry
		for _, entry := range settingsSearchEntries {
			if entry.page != page.id {
				continue
			}
			if entry.title == "窗口材质" && !supportsWindowMaterial() {
				continue
			}
			if containsFold(a.tr(entry.title), query) || containsFold(a.tr(entry.detail), query) ||
				containsFold(a.tr(page.title), query) || containsFold(page.keywords, query) {
				entries = append(entries, entry)
				continue
			}
			for _, keyword := range entry.keywords {
				if containsFold(keyword, query) {
					entries = append(entries, entry)
					break
				}
			}
		}
		if len(entries) > 0 {
			groups = append(groups, settingsSearchGroup{page: page, entries: entries})
		}
	}
	return groups
}

func (a *workspace) settingsSearchResultsBody(pal *palette, query string) {
	groups := a.settingsSearchResults(query)
	if len(groups) == 0 {
		ui.Text(a.tr("未找到匹配的设置")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		return
	}
	for _, group := range groups {
		group := group
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(a.tr(group.page.title)).Style(s.FontSize(fontPx(12)), s.FontWeight(600), s.TextColor(pal.textMuted), s.Padding(0, 0, 4, 0))
			for _, entry := range group.entries {
				entry := entry
				row := ui.ButtonBase().Key("search-"+group.page.id+"-"+entry.title).Label(a.tr(entry.title)).Style(
					s.Padding(10, 12), s.Gap(10), s.Align(s.Center), s.Radius(8),
				).Material(pal.interactiveCard())
				row.Children(func() {
					ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(a.tr(entry.title)).Style(s.FontSize(fontPx(13.5)), s.FontWeight(500), s.TextColor(pal.text))
						ui.Text(a.tr(entry.detail)).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…"))
					})
					ui.Icon(symbols["right"]).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(pal.textFaint))
				})
				row.OnClick(func() { a.settings.selectPage(group.page.id) })
			}
		})
	}
}
