// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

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
	{"system-proxy", "监听端口", "系统代理、混合端口等统一使用此端口", []string{"port", "mixed-port"}},
	{"system-proxy", "User-Agent", "拉取订阅时使用的标识", []string{"ua", "订阅"}},
	{"tun", "虚拟网卡", "TUN 模式需要管理员权限或内核服务", []string{"网络", "管理员"}},
	{"tun", "栈", "gVisor / Mixed / System", []string{"stack", "协议栈"}},
	{"tun", "MTU", "1280–9000", []string{"传输"}},
	{"tun", "IPv6", "虚拟网卡", nil},
	{"kernel", "切换内核", "切换内核会重启当前运行中的内核。", []string{"alpha", "meta"}},
	{"kernel", "内核服务", "管理内核服务", []string{"service", "安装", "重启", "修复", "卸载", "管理员"}},
	{"controller", "控制器后端", "管理外部 Mihomo 控制器", []string{"controller", "remote", "后端", "远程", "外部"}},
	{"controller", "添加后端", "新增外部控制器", []string{"add", "添加", "外部控制器", "backend"}},
	{"startup", "开机启动", "登录系统时启动 YumeBox", []string{"login", "自启"}},
	{"startup", "启动时连接", "启动后自动启动内核", []string{"proxy", "代理"}},
	{"startup", "启动时更新订阅", "启动时检查订阅更新", []string{"update", "更新"}},
	{"startup", "崩溃后重启", "内核异常退出时自动重启", []string{"restart"}},
	{"startup", "状态通知", "显示状态变化通知", []string{"notify"}},
	{"startup", "关闭后驻留托盘", "关闭窗口时保留托盘图标", []string{"tray"}},
	{"appearance", "界面主题", "浅色、深色或跟随系统", []string{"theme", "主题", "外观", "浅色", "深色"}},
	{"appearance", "窗口材质", "用于设置窗口的侧栏和外沿", []string{"material", "mica", "acrylic", "系统材质"}},
	{"appearance", "界面语言", "显示语言", []string{"language", "语言"}},
	{"appearance", "界面字体", "系统字体列表", []string{"font", "字体", "family"}},
	{"appearance", "字号", "界面文字大小", []string{"size", "字号", "大小"}},
	{"appearance", "字重", "界面文字粗细", []string{"weight", "字重", "粗细"}},
	{"about", "版本", "应用版本与更新", []string{"version", "update", "版本", "更新"}},
	{"about", "许可协议", "AGPL-3.0-only", []string{"license", "许可", "协议"}},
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
					s.Padding(10, 0, 10, 0), s.Gap(10), s.Align(s.Center), s.Radius(8),
					s.Background(pal.control), s.BorderWidth(1), s.BorderColor(pal.cardBorder),
					s.Hover(s.BorderColor(pal.accent)),
				)
				row.Children(func() {
					ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(a.tr(entry.title)).Style(s.FontSize(fontPx(13.5)), s.FontWeight(500), s.TextColor(pal.text))
						ui.Text(a.tr(entry.detail)).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…"))
					})
					ui.Icon(symbols["right"]).Style(s.FontSize(fontPx(14)), s.TextColor(pal.textFaint))
				})
				row.OnClick(func() { a.settings.selectPage(group.page.id) })
			}
		})
	}
}
