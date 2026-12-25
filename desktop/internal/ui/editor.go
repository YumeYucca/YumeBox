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
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func document(text, filename string) *editor.State {
	buf := editor.NewBuffer(text)
	buf.SetLanguage(editor.LanguageFor(filename))
	return &editor.State{Buffer: buf, NoScrollbars: true}
}

func codeView(pal *palette, doc *editor.State) {
	doc.Font.Size = fontPx(13)
	doc.Theme = &editor.Theme{Background: pal.card, LineNumber: pal.textFaint, Cursor: pal.accent}
	editor.View(doc).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).AutoFocus()
}

func (a *workspace) editView(pal *palette, d *draft) {
	a.codeHeader(pal, d.p.Name, draftTask|libraryTask, func() { a.saveDraft(d) })
	a.discardPrompt(pal, d.confirmDiscard, draftTask, "当前配置有未保存的修改", mygo.CurrentWindow().Destroy)
	codeView(pal, d.doc)
	ui.Watch(a.blocked(draftTask), func(locked, _ bool) {
		d.doc.ReadOnly = locked
		d.doc.Refresh()
	})
}

func (a *workspace) discardPrompt(pal *palette, open *Signal[bool], scope taskScope, message string, discard func()) {
	ui.Show(open, func() {
		ui.Row().Style(s.Margin(0, pageInset), s.Wrap(true), s.Padding(10, 12), s.Radius(compactCardRadius), s.Align(s.Center), s.Gap(10)).Material(pal.contentCard()).Children(func() {
			ui.Text(a.tr(message)).Style(s.FontSize(fontPx(13)), s.TextColor(pal.text), s.Grow(1))
			keep := actionBtn("editor-keep", a.tr("继续编辑"), pal)
			keep.OnClick(func() { open.Set(false) })
			drop := actionBtn("editor-drop", a.tr("放弃修改"), pal).Disabled(a.blocked(scope))
			drop.OnClick(discard)
		})
	})
}
