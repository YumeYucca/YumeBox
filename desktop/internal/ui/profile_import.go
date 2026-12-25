// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package ui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) profileToolbar(pal *palette, layout ui.Reader[dashboardLayout]) {
	ui.Spacer()
	ui.Row().Style(s.Gap(toolbarGap), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		toolbarInput(pal, "subscription-url", a.subscriptionURL, func() float32 {
			d := layout.Get()
			return min(280, d.tools-d.tab-toolbarGap)
		}, toolbarH, toolbarInputOptions{
			icon: symbols["link"], placeholder: a.tr("粘贴订阅链接"), short: a.tr("订阅链接"),
			clear: a.tr("清空"), submit: a.importProfile,
		})
		ui.Dynamic(func() { a.importButton(pal, layout) })
	})
}

func (a *workspace) importButton(pal *palette, layout ui.Reader[dashboardLayout]) {
	if a.editorDraft() != nil {
		headerAction(pal, layout, "profile-resume", "edit", a.tr("继续编辑")).OnClick(a.focusEditor)
		return
	}
	if a.page.Peek() != "配置" {
		headerAction(pal, layout, "profile-import", "plus", a.tr("导入")).
			Tooltip(a.tr("添加配置")).Disabled(a.blocked(draftTask)).OnClick(a.showProfileImport)
		return
	}
	ui.DynamicOn(func() bool { return strings.TrimSpace(a.subscriptionURL.Get()) != "" }, func(remote bool) {
		icon, hint, scope := "folder", "打开本地配置", draftTask|libraryTask|dialogTask
		if remote {
			icon, hint, scope = "download", "导入远程配置", draftTask|libraryTask
		}
		headerAction(pal, layout, "profile-import", icon, a.tr("导入")).
			Tooltip(a.tr(hint)).Disabled(a.blocked(scope)).OnClick(a.importProfile)
	})
}

func (a *workspace) showProfileImport() {
	if a.editWin != nil {
		a.focusEditor()
		return
	}
	a.navigate("配置")
}

func (a *workspace) profileEditDialog(pal *palette) {
	// DialogBase also requests dismissal on Escape and backdrop clicks.
	ui.Watch(a.profileDialogOpen.Get, func(open, wasOpen bool) {
		if open || !wasOpen {
			return
		}
		d := a.form.Peek()
		if d != nil && d.mode == profileCode {
			return
		}
		if a.activeJob(draftTask) != nil {
			a.profileDialogOpen.Set(true)
			return
		}
		if d != nil && d.dirty() {
			a.profileDialogOpen.Set(true)
			d.confirmDiscard.Set(true)
			return
		}
		a.form.Set(nil)
		a.problem.Set("")
	})
	ui.DialogBase(a.profileDialogOpen, func(backdrop, panel ui.Element) {
		title := a.tr("编辑配置")
		backdrop.Style(s.Padding(24), s.Background(pal.overlay))
		floating(panel.Key("profile-dialog").Label(title).Style(
			s.Width(max(480, fontPx(420))), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill),
			s.Radius(18), s.Overflow(s.Clip),
		), pal)
		ui.DynamicOn(a.form.Get, func(d *draft) {
			if d == nil || d.mode == profileCode {
				return
			}
			ui.Row().Style(s.NoShrink(true), s.Padding(18, 16, 14, 22), s.Align(s.Center), s.Gap(8)).Children(func() {
				workspaceTitle(pal, title).Style(s.Grow(1))
				roundAction(pal, "profile-close", "x", a.tr("关闭")).Disabled(a.blocked(draftTask)).OnClick(func() { a.profileDialogOpen.Set(false) })
			})
			a.profileEditForm(pal, d)
		})
		ui.Dynamic(func() {
			if message, danger, label, dismiss := a.feedbackMessage(draftTask); message != "" {
				ui.Row().Style(s.NoShrink(true), s.Padding(0, 22, 18, 22)).Children(func() { a.feedback(pal, message, danger, label, dismiss) })
			}
		})
	})
}

func (a *workspace) profileEditForm(pal *palette, d *draft) {
	subscription, encrypted := d.p.Remote(), d.p.Encrypted()
	nameHint := a.tr("配置名称")
	if subscription {
		nameHint = a.tr("留空时使用订阅名称")
	}
	ui.ScrollView().Key("profile-edit-form").Scrollbars(false).Style(s.MinHeight(0), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(4, 22, 14, 22), s.Gap(14)).Disabled(a.blocked(draftTask)).Children(func() {
			input := func(label string, makeField func()) {
				ui.Column().Style(s.Gap(7)).Children(func() {
					ui.Text(a.tr(label)).Style(s.FontSize(fontPx(13)), s.FontWeight(550), s.TextColor(pal.text))
					ui.Row().Style(s.MinWidth(0)).Children(makeField)
				})
			}
			input("配置名称", func() { textField("profile-name", d.name, nameHint, 0, pal) })
			if subscription {
				input("订阅链接", func() { textField("profile-url", d.source, "https://", 0, pal) })
			}
			if subscription || encrypted {
				input("AGE 密钥", func() {
					hint := a.tr("AGE 密钥（可选）")
					if encrypted {
						hint = a.tr("AGE 密钥")
					}
					secureField("profile-key", d.key, hint, 0, pal)
				})
			}
		})
	})
	a.discardPrompt(pal, d.confirmDiscard, draftTask, "当前配置有未保存的修改", a.clearDraft)
	ui.Row().Style(s.NoShrink(true), s.Padding(8, 22, 20, 22), s.Justify(s.End)).Children(func() {
		primaryBtn("profile-save", a.tr("保存"), pal).Disabled(func() bool {
			if a.running(draftTask|libraryTask) || encrypted && strings.TrimSpace(d.key.Get()) == "" {
				return true
			}
			if subscription {
				return strings.TrimSpace(d.source.Get()) == ""
			}
			return strings.TrimSpace(d.name.Get()) == ""
		}).OnClick(func() { a.saveDraft(d) })
	})
}
