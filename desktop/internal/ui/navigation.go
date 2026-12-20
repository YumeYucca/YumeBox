// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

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
	{"network", "网络与运行", "network port tun dns proxy 网络 端口 代理 启动 托盘 内核", glyph("f7-gear-alt")},
	{"appearance", "主题与首页", "appearance theme language accent glass 主题 语言 强调色 外观 首页", glyph("f7-paintbrush")},
	{"kernels", "内核管理", "kernel alpha meta mihomo 内核", glyph("f7-slider-horizontal-3")},
	{"controller", "外部控制器", "controller remote backend 控制器 后端 远程", glyph("f7-desktopcomputer")},
	{"backup", "备份与恢复", "backup restore export import 备份 恢复 导出", glyph("f7-doc-on-doc")},
	{"about", "关于", "about version license 关于 版本 许可", glyph("f7-list-bullet-indent")},
}

func (a *workspace) settingsPage(id string) settingsPage {
	for _, page := range settingsPages {
		if page.id == id {
			return page
		}
	}
	return settingsPages[0]
}

func (a *workspace) tabBar(c *ui.Context, pal *palette, items []navigationItem, active int, selectTab func(int)) {
	track, thumb := ui.RGBA(0, 0, 0, 0.06), ui.Hex("#ffffff")
	if pal.dark {
		track, thumb = ui.RGBA(255, 255, 255, 0.07), ui.RGBA(255, 255, 255, 0.2)
	}
	ui.Row(c).Shrink(0).Height(32).Padding(2).Radius(8).Background(track).AlignItems(ui.Center).Children(func() {
		for index, item := range items {
			index := index
			label := a.tr(item.title)
			btn := ui.ButtonBase(c.Key("tab-"+item.title)).Label(label).Height(28).Radius(6).Padding(0, 12).Gap(7).AlignItems(ui.Center)
			if index == active {
				btn.Background(thumb)
				if pal.dark {
					btn.Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.25))
				} else {
					btn.Shadow(0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.16)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.04))
				}
				btn.TextColor(pal.text)
			} else {
				btn.Background(ui.Transparent).TextColor(pal.textMuted)
				if btn.Hovered() {
					btn.TextColor(pal.text)
				}
			}
			btn.Children(func() {
				if item.icon != "" {
					if ic, ok := symbols[item.icon]; ok {
						ui.Icon(c, ic).Size(14, 14)
					} else {
						symbol(c, item.icon, 14)
					}
				}
				ui.Text(c, label).FontSize(12.5).FontWeight(500).SingleLine()
			})
			if btn.Clicked() && index != active {
				selectTab(index)
			}
		}
	})
}

func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}
