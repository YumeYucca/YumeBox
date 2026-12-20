// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// settingsSearchEntry is one row offered by Settings search. The text is
// matched against the localized title and detail plus the keywords, so both
// Chinese and English names find the same row.
type settingsSearchEntry struct {
	page     string
	group    string
	title    string
	detail   string
	keywords string
}

type settingsSearchGroup struct {
	page    settingsPage
	entries []settingsSearchEntry
}

var settingsSearchEntries = []settingsSearchEntry{
	// 网络
	{page: "network", group: "", title: "模式", keywords: "mode system core tun proxy 运行模式 系统代理 仅运行内核 模式"},
	{page: "network", group: "", title: "端口", keywords: "port mixed listen 混合端口 端口 监听"},
	{page: "network", group: "", title: "User-Agent", keywords: "user agent ua header 请求头"},
	{page: "network", group: "TUN", title: "网卡名", keywords: "tun device name interface 虚拟网卡 网卡 设备"},
	{page: "network", group: "TUN", title: "栈", keywords: "stack gvisor mixed system 网络栈"},
	{page: "network", group: "TUN", title: "MTU", keywords: "mtu packet size 最大传输单元"},
	{page: "network", group: "TUN", title: "DNS", keywords: "dns mode redir-host fake-ip fakeip 域名"},
	{page: "network", group: "TUN", title: "选项", keywords: "tun route redirect ipv6 auto strict 自动路由 严格路由 自动重定向"},

	// 启动
	{page: "startup", group: "", title: "开机启动", keywords: "login startup autostart 登录系统时启动 开机 登录 自启"},
	{page: "startup", group: "", title: "启动时连接", keywords: "auto start launch 打开应用时自动启动 自动启动 配置"},
	{page: "startup", group: "", title: "启动时更新订阅", keywords: "update subscription 打开应用时更新 更新 订阅"},
	{page: "startup", group: "", title: "崩溃后重启", keywords: "restart crash retry kernel 异常退出 重启 崩溃"},
	{page: "startup", group: "", title: "状态通知", keywords: "notify notification 状态变化 通知 状态"},
	{page: "startup", group: "", title: "关闭后驻留托盘", keywords: "tray minimize close 托盘 最小化 关闭窗口"},
	{page: "startup", group: "", title: "禁用覆写", keywords: "disable overrides override 覆写 覆盖"},

	// 外观
	{page: "appearance", group: "", title: "主题", keywords: "theme color mode appearance light dark system 颜色模式 主题 颜色 浅色 深色 亮暗"},
	{page: "appearance", group: "", title: "语言", keywords: "language locale english chinese japanese russian 语言 简体 繁體"},

	// 字体
	{page: "fonts", group: "", title: "字体", keywords: "font family typeface ui 界面字体 字体 字型"},
	{page: "fonts", group: "", title: "字号", keywords: "font size 字号"},
	{page: "fonts", group: "", title: "字重", keywords: "weight font bold light regular medium semibold 字重 粗细 加粗"},

	// 首页
	{page: "home", group: "", title: "文案", keywords: "quote homepage text 首页文案 首页 文案 引用"},
	{page: "home", group: "", title: "作者", keywords: "author quote homepage 作者"},

	// 内核
	{page: "kernels", group: "", title: "内核", keywords: "kernel alpha meta mihomo branch version 内核管理 内核 版本 分支"},

	// 控制器
	{page: "controller", group: "", title: "地址", keywords: "controller address endpoint remote 控制器地址 控制器 地址 端口 远程"},
	{page: "controller", group: "", title: "密钥", keywords: "secret token password controller 访问密钥 密钥 密码 令牌"},
	{page: "controller", group: "", title: "后端", keywords: "backend saved 已保存后端 后端"},
	{page: "controller", group: "", title: "连接外部控制器", keywords: "connect remote attach detach 连接 断开 远程"},

	// 备份
	{page: "backup", group: "", title: "Android v1", keywords: "export android backup 导出 Android v1 备份"},
	{page: "backup", group: "", title: "桌面备份", keywords: "export desktop backup settings 导出 桌面 备份 设置"},
	{page: "backup", group: "", title: "读取备份", keywords: "import read backup zip restore 读取 导入 恢复 备份"},
	{page: "backup", group: "", title: "恢复前快照", keywords: "snapshot rollback backup 读取恢复前快照 快照 回滚 恢复"},

	// 关于
	{page: "about", group: "", title: "内核", detail: "", keywords: "kernel core version 内核 版本"},
	{page: "about", group: "", title: "界面", keywords: "ui interface runtime 界面 运行时"},
	{page: "about", group: "", title: "许可", keywords: "license open source 许可 协议 开源"},
	{page: "about", group: "", title: "YumeBox", keywords: "version about homepage project 版本 关于 官网"},
}

// settingsSearchResults returns the pages whose settings match query. A
// matching page title or keyword exposes the whole page, as Winc's settings
// search does; otherwise individual rows must match.
func (a *workspace) settingsSearchResults(query string) []settingsSearchGroup {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	groups := make([]settingsSearchGroup, 0, len(settingsPages))
	for _, page := range settingsPages {
		whole := containsFold(a.tr(page.title)+" "+page.keywords, query)
		var entries []settingsSearchEntry
		for _, entry := range settingsSearchEntries {
			if entry.page != page.id {
				continue
			}
			haystack := a.tr(entry.title) + " " + a.tr(entry.detail) + " " + entry.keywords
			if whole || containsFold(haystack, query) {
				entries = append(entries, entry)
			}
		}
		if len(entries) > 0 {
			groups = append(groups, settingsSearchGroup{page: page, entries: entries})
		}
	}
	return groups
}

// settingsSearchResultsBody draws the grouped search results in the main
// card, in the style of Winc's settings search: one group per page, each
// row showing the setting and where it lives.
func (a *workspace) settingsSearchResultsBody(pal *palette, query string) {
	groups := a.settingsSearchResults(query)
	if len(groups) == 0 {
		a.emptyState(pal, pal.card, "settings-search", emptySceneSearch, a.tr("无结果"), a.tr("换个关键词试试"), nil)
		return
	}
	for _, group := range groups {
		group := group
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Row().Style(s.Padding(0, 4), s.Gap(8), s.Align(s.Center)).Children(func() {
				if group.page.icon != nil {
					ui.Icon(group.page.icon).Style(s.Width(13), s.Height(13), s.TextColor(pal.textMuted))
				}
				ui.Text(a.tr(group.page.title)).Style(s.FontSize(fontPx(12)), s.FontWeight(600), s.TextColor(pal.textMuted))
			})
			ui.Column().Style(s.Radius(12), s.Background(pal.chip), s.Padding(4, 6)).Children(func() {
				for i, entry := range group.entries {
					entry := entry
					if i > 0 {
						ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(pal.text.Alpha(0.07)))
					}
					row := ui.ButtonBase().Key("hit-"+entry.page+"-"+entry.title).Label(a.tr(entry.title)).Style(
						s.Width(s.Fill), s.Padding(9, 10), s.Gap(12), s.Radius(8), s.Align(s.Center), s.Justify(s.Start),
						s.Cursor(s.CursorPointer), s.Background(s.Transparent), s.Hover(s.Background(pal.rowHover)),
					)
					row.Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
								ui.Text(a.tr(entry.title)).Style(s.FontSize(fontPx(13.5)), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…"))
								if entry.group != "" {
									ui.Text("· "+a.tr(entry.group)).Style(s.FontSize(fontPx(11.5)), s.TextColor(pal.textFaint), s.SingleLine(true))
								}
							})
							if entry.detail != "" {
								ui.Text(a.tr(entry.detail)).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.LineHeight(1.35))
							}
						})
						ui.Icon(chevronIcon).Style(s.Width(11), s.Height(11), s.TextColor(pal.textFaint), s.NoShrink(true))
					})
					row.OnClick(func() {
						a.settings.page = group.page.id
						a.settings.query = ""
						if a.settings.querySig != nil {
							a.settings.querySig.Set("")
						}
						a.settings.lastQuery = ""
						a.settings.scrolls["search"] = nil
						if sc := a.settings.scrolls[group.page.id]; sc != nil {
							sc.ScrollTo(0, 0)
						}
						a.invalidate()
					})
				}
			})
		})
	}
}
