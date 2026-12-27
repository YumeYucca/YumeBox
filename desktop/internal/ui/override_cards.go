// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package ui

import (
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) overrideToolbar(pal *palette, layout ui.Reader[dashboardLayout]) {
	colors := dashboard.Colors(pal.dark)
	dashboard.ImportToolbar(colors, a.tr, a.overrideURL, layout, "override-url", "粘贴覆写链接", "覆写链接", a.importOverrides, func() {
		dashboard.FileImportButton(colors, a.tr, a.overrideURL, func() float32 { return layout.Get().Tab },
			"override-import", "打开本地覆写", "导入远程覆写", func(remote bool) func() bool {
				if remote {
					return a.blocked(runtimeChange)
				}
				return a.blocked(runtimeChange | dialogTask)
			}, a.importOverrides)
	})
}

func (a *workspace) overrideLibraryPage(pal *dashboard.Palette) {
	locked := a.blocked(runtimeChange | dialogTask)
	ui.Dynamic(func() {
		choices := a.overrideChoices(a.cfg.Get().OverrideLibrary)
		choices = append(choices, overrideChoice{name: a.tr("默认覆写"), ext: "yaml"})
		ui.Column().Style(s.Width(s.Fill), s.PaddingTop(18), s.Gap(12)).Children(func() {
			dashboard.LibraryCardGrid(dashboard.ContentWidth, len(choices), func(i int) {
				a.overrideCard(pal, choices[i], locked)
			})
		})
	})
}

func (a *workspace) overrideCaption(choice overrideChoice) string {
	kind := overrideType(choice.ext)
	if choice.builtin {
		return a.tr("内置") + " · " + kind
	}
	if choice.id != "" {
		return a.tr("本地文件") + " · " + kind
	}
	return kind
}

func (a *workspace) overrideCard(pal *dashboard.Palette, choice overrideChoice, locked func() bool) {
	key, icon, action := choice.id, "edit", "编辑文件"
	caption := a.overrideCaption(choice)
	if choice.builtin {
		icon, action = "eye", "查看覆写"
	} else if choice.id == "" {
		key = "default"
	}
	open := func() { a.viewOverride(choice) }
	dashboard.LibraryCard(pal, "override-library-"+key, choice.name, caption, ui.RoleButton, func() bool {
		return a.overrideWindows.Get()[choice.id] != nil
	}, open, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			dashboard.LibraryCardSubtitle(pal, caption)
		})
	}).Disabled(locked)
	dashboard.LibraryCardMenu(pal, "override-more-"+key, a.tr, func(item func(string, string) ui.Element) {
		item(icon, action).Disabled(locked).OnClick(open)
		if !choice.builtin && choice.id != "" {
			item("delete", "删除覆写").Style(s.TextColor(pal.Danger)).Disabled(func() bool {
				return locked() || a.overrideWindows.Get()[choice.id] != nil
			}).OnClick(func() {
				a.confirmOverrideRemoval(choice)
			})
		}
	})
}

func (a *workspace) confirmOverrideRemoval(choice overrideChoice) {
	a.confirm = &confirmation{
		open:   true,
		title:  a.tr("确认删除覆写？"),
		detail: choice.name + "\n" + a.tr("删除后也会移除配置中的关联。"),
		action: a.tr("确认删除"),
		run: func() {
			next := a.cfg.Peek().OverrideLibrary.WithoutFile(choice.id)
			a.changeOverrideLibrary(next, "", nil, func() {})
		},
	}
	a.invalidate()
}
