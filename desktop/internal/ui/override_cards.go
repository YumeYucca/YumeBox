// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package ui

import (
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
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
	OverrideCards(pal, a.tr, func() *model.OverrideLibrary { return a.cfg.Get().OverrideLibrary }, locked,
		func(id string) bool { return a.overrideWindows.Get()[id] != nil },
		func(id, name, ext string, builtin bool) { a.viewOverride(overrideChoice{id, name, ext, builtin}) },
		func(id, name string) { a.confirmOverrideRemoval(overrideChoice{id: id, name: name}) })
}

func OverrideCards(pal *dashboard.Palette, tr func(string) string, library func() *model.OverrideLibrary, locked func() bool,
	selected func(string) bool, edit func(string, string, string, bool), remove func(string, string)) {
	ui.Dynamic(func() {
		choices := overrideChoices(library(), tr)
		choices = append(choices, overrideChoice{name: tr("默认覆写"), ext: "yaml"})
		ui.Column().Style(s.Width(s.Fill), s.PaddingTop(18), s.Gap(12)).Children(func() {
			dashboard.LibraryCardGrid(dashboard.ContentWidth, len(choices), func(i int) {
				choice := choices[i]
				overrideCard(pal, choice, locked, tr, func() bool { return selected(choice.id) },
					func() { edit(choice.id, choice.name, choice.ext, choice.builtin) }, func() { remove(choice.id, choice.name) })
			})
		})
	})
}

func overrideCaption(choice overrideChoice, tr func(string) string) string {
	kind := overrideType(choice.ext)
	if choice.builtin {
		return tr("内置") + " · " + kind
	}
	if choice.id != "" {
		return tr("本地文件") + " · " + kind
	}
	return kind
}

func overrideCard(pal *dashboard.Palette, choice overrideChoice, locked func() bool, tr func(string) string, selected func() bool, open, remove func()) {
	key, icon, action := choice.id, "edit", "编辑文件"
	caption := overrideCaption(choice, tr)
	if choice.builtin {
		icon, action = "eye", "查看覆写"
	} else if choice.id == "" {
		key = "default"
	}
	dashboard.LibraryCard(pal, "override-library-"+key, choice.name, caption, ui.RoleButton, selected, open, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			dashboard.LibraryCardSubtitle(pal, caption)
		})
	}).Disabled(locked)
	dashboard.LibraryCardMenu(pal, "override-more-"+key, tr, func(item func(string, string) ui.Element) {
		item(icon, action).Disabled(locked).OnClick(open)
		if !choice.builtin && choice.id != "" {
			item("delete", "删除覆写").Style(s.TextColor(pal.Danger)).Disabled(func() bool {
				return locked() || selected()
			}).OnClick(remove)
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
