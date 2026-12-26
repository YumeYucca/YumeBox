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
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
)

func (a *workspace) profiles(pal *palette) {
	scroll := a.scrolls.forPage("profiles")
	profiles := dashboard.Profiles{
		Remote: profile.Profile.Remote, Library: a.library.Get, Clock: a.clock.Get, Tr: a.tr,
		Width:  func() float32 { return a.paneWidth() - 2*pageInset },
		Scroll: func(render func()) { scrollArea("profiles", scroll, render) },
		Empty: func() {
			a.emptyStateFill(pal, pal.card, "profiles", emptySceneInbox, a.tr("导入第一份配置"), a.tr("拖入 YAML 文件，或添加订阅链接。"), nil)
		},
		Select: a.selectProfile, EditFile: a.edit, Edit: func(p profile.Profile) { a.beginDraft(p, profileSettings) }, Update: a.updateProfile,
		EditLocked: a.blocked(draftTask), Locked: func(p profile.Profile) bool {
			d := a.form.Get()
			return d != nil && d.p.ID == p.ID || a.running(libraryTask)
		},
		Delete: func(p profile.Profile) {
			a.confirm = &confirmation{
				open: true, title: a.tr("确认删除配置？"), detail: p.Name, action: a.tr("确认删除"),
				run: func() {
					if d := a.form.Peek(); d != nil && d.p.ID == p.ID {
						a.problem.Set("请先保存或放弃当前编辑")
						return
					}
					a.changeLibrary(a.library.Peek().Remove(p.ID), libraryChange{removedID: p.ID})
				},
			}
			a.invalidate()
		},
	}
	profiles.Render(dashboard.Colors(pal.dark))
}
