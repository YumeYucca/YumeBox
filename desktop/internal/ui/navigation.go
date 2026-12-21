// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type navigationItem struct{ title, icon string }

type sidebarDestination struct {
	title string
	icon  *ui.SVG
}

var (
	proxyNavIcon       = lucide.ArrowUpDown()
	profileNavIcon     = lucide.PackageCheck()
	connectionsNavIcon = lucide.Link()
	controllerNavIcon  = lucide.ServerCog()
)

var sidebarGroups = [...][]sidebarDestination{
	{
		{"首页", lucide.House()},
		{"代理", proxyNavIcon},
		{"配置", profileNavIcon},
	},
	{
		{"外部资源", lucide.Database()},
	},
	{
		{"连接", connectionsNavIcon},
		{"运行日志", lucide.ClipboardClock()},
	},
}

// settingsPage is a page of the Settings window.
type settingsPage struct {
	id       string
	title    string
	keywords string
	icon     *ui.SVG
}

var settingsPages = []settingsPage{
	{"network", "网络", "network port ua user-agent 网络 端口 代理 模式", lucide.Globe()},
	{"sysproxy", "系统代理", "sysproxy system proxy port 系统代理 端口 模式", lucide.Globe()},
	{"tun", "TUN", "tun virtual nic stack mtu ipv6 虚拟网卡 栈", lucide.Shield()},
	{"service", "内核", "kernel core branch switch service privilege elevation admin root tun install uninstall 内核 内核服务 切换 核心 服务 提权 管理员 安装 卸载", lucide.Server()},
	{"controller", "控制器", "controller external remote attach 控制器 外部控制器 连接", controllerNavIcon},
	{"startup", "启动", "startup launch tray 启动 开机 托盘", lucide.Clock()},
	{"appearance", "外观", "appearance theme language 外观 主题 语言", lucide.Paintbrush()},
	{"fonts", "字体", "font family size weight 字体 字号 字重", lucide.Type()},
	{"backup", "备份", "backup restore export import 备份 恢复 导出", lucide.Files()},
	{"about", "关于", "about version license 关于 版本 许可", lucide.Info()},
}

func (a *workspace) settingsPage(id string) settingsPage {
	for _, page := range settingsPages {
		if page.id == id {
			return page
		}
	}
	return settingsPages[0]
}

func (a *workspace) tabBar(pal *palette, items []navigationItem, selected *int) {
	tabItems := make([]nav.TabItem, len(items))
	for i, item := range items {
		tabItems[i] = nav.TabItem{Label: a.tr(item.title), Icon: symbols[item.icon]}
	}
	key := "tabs"
	if len(items) > 0 {
		key += "-" + items[0].title
	}
	appCtx.Key(key)
	nav.Tabs(appCtx, selected, nav.TabsProps{
		Items: tabItems, Variant: nav.TabsRounded, Size: theme.Middle,
	}, nil)
}

func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}
