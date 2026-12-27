// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) overrideToolbar(pal *palette, layout ui.Reader[dashboardLayout]) {
	ui.Spacer()
	headerAction(pal, layout, "override-import", "plus", a.tr("导入覆写")).
		Disabled(a.blocked(runtimeChange | dialogTask)).OnClick(func() { a.importOverrides(a.openOverrideFile) })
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

func (a *workspace) overrideCard(pal *dashboard.Palette, choice overrideChoice, locked func() bool) {
	key, action := choice.id, "编辑文件"
	caption := overrideType(choice.ext)
	if choice.builtin {
		caption = a.tr("内置") + " · " + caption
		action = "查看覆写"
	} else if choice.id != "" {
		caption = a.tr("本地文件") + " · " + caption
	} else {
		key = "default"
	}
	open := func() {
		if choice.id == "" {
			a.openOverrideFile(&model.OverrideFile{
				Name: choice.name, Ext: "yaml", Content: a.cfg.Peek().DefaultOverride,
			})
		} else {
			a.viewOverride(choice, a.openOverrideFile)
		}
	}
	dashboard.LibraryCard(pal, "override-library-"+key, choice.name, caption, ui.RoleButton, func() bool {
		file := a.overrideEditor.Get()
		return a.overrideEditorOpen.Get() && file != nil && file.ID == choice.id
	}, open, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			dashboard.LibraryCardSubtitle(pal, caption)
		})
	}).Disabled(locked)
	dashboard.LibraryCardMenu(pal, "override-more-"+key, a.tr, func(item func(string, string) ui.Element) {
		item("edit", action).Disabled(locked).OnClick(open)
		if !choice.builtin && choice.id != "" {
			item("delete", "删除覆写").Style(s.TextColor(pal.Danger)).Disabled(locked).OnClick(func() {
				a.confirmOverrideRemoval(choice)
			})
		}
	})
}

func (a *workspace) openOverrideFile(file *model.OverrideFile) {
	a.overrideEditor.Set(file)
	a.overrideEditorOpen.Set(true)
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

func (a *workspace) overrideFileDialog(pal *palette) {
	if a.overrideEditorOpen == nil {
		return
	}
	locked := a.blocked(runtimeChange)
	ui.Watch(a.overrideEditorOpen.Get, func(open, wasOpen bool) {
		if open || !wasOpen {
			return
		}
		if a.activeJob(runtimeChange) != nil {
			a.overrideEditorOpen.Set(true)
			return
		}
		a.overrideEditor.Set(nil)
	})
	ui.DialogBase(a.overrideEditorOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Padding(24), s.Background(pal.overlay))
		floating(panel.Key("override-editor-dialog").Style(
			s.Width(max(640, fontPx(480))), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill),
			s.Radius(18), s.Overflow(s.Clip),
		), pal)
		ui.DynamicOn(a.overrideEditor.Get, func(file *model.OverrideFile) {
			if file == nil {
				return
			}
			colors := dashboard.Colors(pal.dark)
			doc := dashboard.Document(file.Content, "override."+file.Ext)
			doc.ReadOnly = strings.HasPrefix(file.ID, "builtin-")
			panel.Label(file.Name)
			ui.Row().Style(s.NoShrink(true), s.Padding(18, 16, 10, 22), s.Align(s.Center), s.Gap(8)).Children(func() {
				workspaceTitle(pal, file.Name).Style(s.Grow(1), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				roundAction(pal, "override-editor-close", "x", a.tr("关闭")).Disabled(locked).
					OnClick(func() { a.overrideEditorOpen.Set(false) })
			})
			ui.ScrollView().Key("override-editor-content").Style(s.MinHeight(0), s.MinWidth(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 22, 12, 22), s.Gap(8)).Children(func() {
					if file.ID == "" {
						ui.Text(a.tr("保存后自动应用到本地配置。")).Style(s.TextColor(pal.textMuted))
					}
					OverrideCode(colors, overrideType(file.Ext), doc)
				})
			})
			ui.Dynamic(func() {
				if message, danger, label, dismiss := a.feedbackMessage(runtimeChange); message != "" {
					ui.Row().Style(s.NoShrink(true), s.Padding(0, 22, 8, 22)).Children(func() {
						a.feedback(pal, message, danger, label, dismiss)
					})
				}
			})
			if !doc.ReadOnly {
				ui.Row().Style(s.NoShrink(true), s.Padding(8, 22, 20, 22), s.Gap(8), s.Wrap(true), s.Justify(s.End)).Children(func() {
					if file.ID == "" {
						ui.Button(a.tr("清除覆写")).Disabled(locked).OnClick(func() {
							if file.Content == "" {
								doc.Buffer.Reset("")
								return
							}
							a.saveOverrideDocument(*file, "")
						})
					}
					primaryBtn("override-editor-save", a.tr("保存覆写"), pal).Disabled(locked).
						OnClick(func() { a.saveOverrideDocument(*file, doc.Buffer.String()) })
				})
			}
		})
	})
}

func (a *workspace) saveOverrideDocument(file model.OverrideFile, content string) {
	if content == file.Content {
		return
	}
	file.Content = content
	if file.ID == "" {
		if err := override.ValidateNativePatch(content); err != nil {
			a.problem.Set(err.Error())
			return
		}
		a.saveDefaultOverride(content, func() { a.overrideEditor.Set(&file) })
		return
	}
	next := a.cfg.Peek().OverrideLibrary.WithFiles(file)
	a.changeOverrideLibrary(next, "", &file, func() { a.overrideEditor.Set(&file) })
}
