// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type navigationItem struct{ title, icon string }

// settingsPage is a page of the Settings window.
type settingsPage struct {
	id       string
	title    string
	keywords string
	icon     *ui.SVG
}

var settingsPages = []settingsPage{
	{"network", "网络", "network port tun dns proxy 网络 端口 代理 模式", glyph("lucide-globe")},
	{"startup", "启动", "startup launch tray 启动 开机 托盘", glyph("lucide-clock")},
	{"appearance", "外观", "appearance theme language 外观 主题 语言", glyph("lucide-paintbrush")},
	{"fonts", "字体", "font family size weight 字体 字号 字重", glyph("lucide-type")},
	{"home", "首页", "home quote author 首页 文案 作者", glyph("lucide-house")},
	{"kernels", "内核", "kernel alpha meta mihomo 内核", glyph("lucide-sliders-horizontal")},
	{"controller", "控制器", "controller remote backend 控制器 后端 远程", glyph("lucide-monitor")},
	{"backup", "备份", "backup restore export import 备份 恢复 导出", glyph("lucide-files")},
	{"about", "关于", "about version license 关于 版本 许可", glyph("lucide-info")},
}

func (a *workspace) settingsPage(id string) settingsPage {
	for _, page := range settingsPages {
		if page.id == id {
			return page
		}
	}
	return settingsPages[0]
}

func (a *workspace) tabBar(pal *palette, items []navigationItem, active int, selectTab func(int)) {
	track, thumb := s.RGBA(0, 0, 0, 0.06), s.Hex("#ffffff")
	if pal.dark {
		track, thumb = s.RGBA(255, 255, 255, 0.07), s.RGBA(255, 255, 255, 0.2)
	}
	ui.Row().Style(s.NoShrink(true), s.Height(32), s.Padding(2), s.Radius(8), s.Background(track), s.Align(s.Center)).Children(func() {
		for index, item := range items {
			index := index
			label := a.tr(item.title)
			btn := ui.ButtonBase().Key("tab-"+item.title).Label(label).Style(
				s.Height(28), s.Radius(6), s.Padding(0, 12), s.Gap(7), s.Align(s.Center),
				s.Hover(s.TextColor(pal.text)),
			)
			if index == active {
				attrs := []s.Attr{s.Background(thumb), s.TextColor(pal.text)}
				if pal.dark {
					attrs = append(attrs, s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.25)}))
				} else {
					attrs = append(attrs, s.Shadow(
						s.BoxShadow{X: 0, Y: 0.5, Blur: 1.5, Color: s.RGBA(0, 0, 0, 0.16)},
						s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.04)},
					))
				}
				btn.Style(attrs...)
			} else {
				btn.Style(s.Background(s.Transparent), s.TextColor(pal.textMuted))
			}
			btn.Children(func() {
				if item.icon != "" {
					if ic, ok := symbols[item.icon]; ok {
						ui.Icon(ic).Style(s.Width(14), s.Height(14))
					} else {
						symbol(item.icon, 14)
					}
				}
				ui.Text(label).Style(s.FontSize(fontPx(12.5)), s.FontWeight(500), s.SingleLine(true))
			})
			if index != active {
				index := index
				btn.OnClick(func() { selectTab(index) })
			}
		}
	})
}

func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}
