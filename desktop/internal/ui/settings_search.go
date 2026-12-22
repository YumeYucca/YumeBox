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
	{"network", "运行模式", "系统代理、TUN 模式、仅运行内核", []string{"system proxy", "tun", "内核", "模式", "代理"}},
	{"network", "监听端口", "混合代理端口", []string{"port", "端口", "mixed", "mixed-port"}},
	{"network", "User-Agent", "订阅请求标识", []string{"ua", "user", "agent", "订阅"}},
	{"network", "TUN 模式", "协议、设备名称、自动路由", []string{"tun", "协议", "设备", "路由"}},
	{"network", "严格路由", "防止流量泄漏", []string{"strict", "route", "严格", "路由"}},
	{"network", "MTU", "最大传输单元", []string{"mtu", "传输"}},
	{"network", "内核服务", "安装、重启、卸载系统服务", []string{"service", "内核服务", "安装", "卸载", "管理员"}},
	{"controller", "控制器后端", "管理外部 Mihomo 控制器", []string{"controller", "remote", "后端", "远程", "外部"}},
	{"controller", "添加后端", "新增外部控制器", []string{"add", "添加", "外部控制器", "backend"}},
	{"startup", "开机自启", "登录系统时启动 YumeBox", []string{"startup", "launch", "登录", "开机", "自启"}},
	{"startup", "启动时更新内核", "启动时检查内核更新", []string{"update", "更新", "内核"}},
	{"startup", "启动时通知", "显示启动完成通知", []string{"notify", "通知"}},
	{"startup", "关闭到托盘", "关闭窗口时保留托盘图标", []string{"tray", "托盘", "关闭"}},
	{"startup", "登录时恢复代理", "重新启用上次的系统代理", []string{"login", "proxy", "代理", "恢复"}},
	{"appearance", "界面主题", "浅色、深色或跟随系统", []string{"theme", "主题", "外观", "浅色", "深色"}},
	{"appearance", "窗口材质", "系统材质、跨平台玻璃或关闭", []string{"material", "mica", "acrylic", "glass", "材质", "玻璃", "云母", "模糊"}},
	{"appearance", "界面语言", "显示语言", []string{"language", "语言"}},
	{"appearance", "界面字体", "系统字体列表", []string{"font", "字体", "family"}},
	{"appearance", "字号", "界面文字大小", []string{"size", "字号", "大小"}},
	{"appearance", "字重", "界面文字粗细", []string{"weight", "字重", "粗细"}},
	{"backup", "导出备份", "导出设置和订阅配置", []string{"backup", "export", "备份", "导出"}},
	{"backup", "导入备份", "恢复设置和配置", []string{"import", "restore", "导入", "恢复"}},
	{"about", "版本", "应用版本与更新", []string{"version", "update", "版本", "更新"}},
	{"about", "许可协议", "AGPL-3.0-only", []string{"license", "许可", "协议"}},
	{"about", "项目仓库", "查看源代码", []string{"source", "repository", "仓库", "源码"}},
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
			if containsFold(entry.title, query) || containsFold(entry.detail, query) || containsFold(page.keywords, query) {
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
					ui.Icon(symbols["right"]).Style(s.FontSize(14), s.TextColor(pal.textFaint))
				})
				row.OnClick(func() {
					a.settings.page = group.page.id
					a.settings.query = ""
					if a.settings.querySig != nil {
						a.settings.querySig.Set("")
					}
					a.settings.lastQuery = ""
					a.invalidate()
				})
			}
		})
	}
}
