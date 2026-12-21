// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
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
	{page: "sysproxy", group: "", title: "系统代理", keywords: "system proxy 系统代理 模式"},
	{page: "sysproxy", group: "", title: "虚拟网卡", keywords: "tun virtual nic 虚拟网卡 模式"},
	{page: "sysproxy", group: "", title: "端口", keywords: "port mixed listen 混合端口 端口 监听"},
	{page: "network", group: "", title: "User-Agent", keywords: "user agent ua header 请求头"},
	{page: "tun", group: "", title: "栈", keywords: "stack gvisor mixed system 网络栈"},
	{page: "tun", group: "", title: "MTU", keywords: "mtu packet size 最大传输单元"},
	{page: "tun", group: "", title: "IPv6", keywords: "tun ipv6 虚拟网卡"},

	// 内核
	{page: "service", group: "", title: "切换内核", keywords: "kernel core branch switch 内核 切换 核心"},
	{page: "service", group: "", title: "内核服务", keywords: "service kernel privilege elevation admin root tun 服务 内核 提权 管理员 安装 卸载"},
	{page: "service", group: "", title: "安装内核服务", keywords: "install service privileged 安装 服务 提权"},
	{page: "service", group: "", title: "重启内核服务", keywords: "restart start service 重启 启动 服务"},
	{page: "service", group: "", title: "卸载内核服务", keywords: "uninstall remove service 卸载 服务"},
	{page: "service", group: "", title: "刷新状态", keywords: "refresh status service 刷新 状态 服务"},

	// 启动
	{page: "startup", group: "", title: "开机启动", keywords: "login startup autostart 登录系统时启动 开机 登录 自启"},
	{page: "startup", group: "", title: "启动时连接", keywords: "auto start launch 打开应用时自动启动 自动启动 配置"},
	{page: "startup", group: "", title: "启动时更新订阅", keywords: "update subscription 打开应用时更新 更新 订阅"},
	{page: "startup", group: "", title: "崩溃后重启", keywords: "restart crash retry kernel 异常退出 重启 崩溃"},
	{page: "startup", group: "", title: "状态通知", keywords: "notify notification 状态变化 通知 状态"},
	{page: "startup", group: "", title: "关闭后驻留托盘", keywords: "tray minimize close 托盘 最小化 关闭窗口"},

	// 外观
	{page: "appearance", group: "", title: "主题", keywords: "theme color mode appearance light dark system 颜色模式 主题 颜色 浅色 深色 亮暗"},
	{page: "appearance", group: "", title: "语言", keywords: "language locale english chinese japanese russian 语言 简体 繁體"},

	// 字体
	{page: "fonts", group: "", title: "字体", keywords: "font family typeface ui 界面字体 字体 字型"},
	{page: "fonts", group: "", title: "字号", keywords: "font size 字号"},
	{page: "fonts", group: "", title: "字重", keywords: "weight font bold light regular medium semibold 字重 粗细 加粗"},

	// 备份
	{page: "backup", group: "", title: "Android v1", keywords: "export android backup 导出 Android v1 备份"},
	{page: "backup", group: "", title: "桌面备份", keywords: "export desktop backup settings 导出 桌面 备份 设置"},
	{page: "backup", group: "", title: "读取备份", keywords: "import read backup zip restore 读取 导入 恢复 备份"},
	{page: "backup", group: "", title: "恢复前快照", keywords: "snapshot rollback backup 读取恢复前快照 快照 回滚 恢复"},

	// 控制器
	{page: "controller", group: "", title: "地址", keywords: "controller address url 外部控制器 地址"},
	{page: "controller", group: "", title: "密钥", keywords: "controller secret token 外部控制器 密钥"},

	// 关于
	{page: "about", group: "", title: "内核", detail: "", keywords: "kernel core version 内核 版本"},
	{page: "about", group: "", title: "界面", keywords: "ui interface runtime 界面 运行时"},
	{page: "about", group: "", title: "许可", keywords: "license open source 许可 协议 开源"},
	{page: "about", group: "", title: "YumeBox", keywords: "version about homepage project 版本 关于 官网"},
}

// settingsSearchResults returns the pages whose settings match query. A
// matching page title or keyword exposes the whole page, as Lobe's settings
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

// settingsSearchResultsBody draws the grouped search results with Lobe's
// List component: one group per page, each row showing the setting and where
// it lives.
func (a *workspace) settingsSearchResultsBody(pal *palette, groups []settingsSearchGroup) {
	for _, group := range groups {
		group := group
		ui.Column(appCtx).Gap(8).Children(func() {
			ui.Row(appCtx).Padding(0, 4).Gap(8).AlignItems(ui.Center).Children(func() {
				if group.page.icon != nil {
					ui.Icon(appCtx, group.page.icon).FontSize(13).TextColor(pal.textMuted)
				}
				display.Text(appCtx, a.tr(group.page.title), display.TextProps{
					Type: display.TextSecondary, Strong: true, FontSize: fontPx(12),
				})
			})
			items := make([]display.ListItem, 0, len(group.entries))
			for i, entry := range group.entries {
				desc := a.tr(entry.detail)
				if entry.group != "" {
					if desc != "" {
						desc = a.tr(entry.group) + " · " + desc
					} else {
						desc = a.tr(entry.group)
					}
				}
				items = append(items, display.ListItem{
					Key: strconv.Itoa(i), Label: a.tr(entry.title), Description: desc,
				})
			}
			clicked := display.List(appCtx, display.ListProps{Items: items, Variant: display.ListFilled})
			if clicked == "" {
				return
			}
			a.settings.page = group.page.id
			a.settings.query = ""
			if a.settings.querySig != nil {
				a.settings.querySig.Set("")
			}
			a.settings.lastQuery = ""
			a.settings.scrolls["search"] = nil
			if sc := a.settings.scrolls[group.page.id]; sc != nil {
				sc.ScrollTo(0, 0, ui.Smooth)
			}
			a.invalidate()
		})
	}
}
