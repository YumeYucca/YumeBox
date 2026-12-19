// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep the same crop when moving between the overview and a tool. Fade the
// illustration toward the reading column, leaving the toolbar legible.
func (a *workspace) pagePaper() {
	ui.DynamicOn(a.cfg.Get, func(cfg storage.Settings) {
		if cfg.Flat {
			return
		}
		a.art(cfg, func() *ui.Bitmap { return a.picture.Get().full })
		ui.Box().Style(overlay, ui.GradientFill(ui.LinearGradient{Angle: 122, Stops: []ui.GradientStop{
			{At: 0, Color: surface.Alpha(.99)},
			{At: .38, Color: surface.Alpha(.92)},
			{At: .72, Color: surface.Alpha(.76)},
			{At: 1, Color: surface.Alpha(.61)},
		}}))
		ui.Box().Style(overlay, ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{At: 0, Color: surface.Alpha(.04)},
			{At: .38, Color: surface.Alpha(.18)},
			{At: 1, Color: surface.Alpha(.78)},
		}}))
	})
}

type navigationItem struct{ title, icon string }

var settingsPages = []navigationItem{
	{"网络与运行", "settings-2"}, {"主题与首页", "sparkles"}, {"内核管理", "atom"},
	{"外部控制器", "link"}, {"网络自动化", "wifi-cog"}, {"备份与恢复", "arrow-down-up"}, {"关于", "house"},
}

func (a *workspace) settingsNavigation() {
	ui.DynamicOn(func() bool {
		width := a.window.Size().Get().Width
		if width >= 1100 && !a.collapsed.Get() {
			width -= 198
		} else if width >= 800 {
			width -= 76
		}
		switch a.language() {
		case "Zh", "ZhHant":
			return width >= 906
		case "Ja":
			return width >= 1100
		case "En":
			return width >= 1190
		default:
			return width >= 1320
		}
	}, func(expand bool) {
		if expand {
			a.tabBar(settingsPages, func() int {
				for i, item := range settingsPages {
					if item.title == a.settingsTab.Get() {
						return i
					}
				}
				return 0
			}, func(i int) { a.settingsTab.Set(settingsPages[i].title) })
			ui.Spacer()
			return
		}
		names := make([]string, len(settingsPages))
		for i, item := range settingsPages {
			names[i] = item.title
		}
		ui.SelectNamed(a.settingsTab, names, a.tr).Style(stretch, selectStyle)
	})
}

var selectStyle = s.Of(s.Height(40), s.Radius(13), s.BorderWidth(1), s.BorderColor(edge), s.Background(sheet.Alpha(.92)), s.TextColor(ink))

func (a *workspace) tabBar(items []navigationItem, active func() int, selectTab func(int)) {
	ui.Row().Style(row, s.AlignSelf(s.Start), s.NoShrink(true), s.Gap(3), s.Padding(4), s.Height(44), s.Radius(16), s.Background(sheet.Alpha(.85)), s.BorderWidth(1), s.BorderColor(edge), softShadow).Children(func() {
		for index, item := range items {
			label := a.tr(item.title)
			ui.Button("").Label(label).Style(touch, s.Gap(7), s.Height(34), s.Radius(12), s.BorderWidth(0), s.Padding(0, 11), s.Dynamic(func() s.Attr {
				if index == active() {
					return s.Of(s.Background(accent.Alpha(.14)), s.TextColor(accent), s.Hover(s.Background(accent.Alpha(.14))))
				}
				return s.Of(s.Background(s.Transparent), s.TextColor(ink), s.Hover(s.Background(wash)))
			})).OnClick(func() {
				if index != active() {
					selectTab(index)
				}
			}).Children(func() {
				ui.Row().Style(row, s.Gap(7), s.FontWeight(s.Medium)).Children(func() {
					ui.Show(func() bool { return a.window.Size().Get().Width >= 760 }, func() { symbol(item.icon, 16) })
					ui.Text(label).Style(s.FontSize(13), s.SingleLine(true))
				})
			})
		}
	})
}
