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
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) openEditor(d *draft) {
	d.doc = document(string(d.p.Content), "config.yaml")
	a.problem.Set("")
	a.form.Set(d)
	a.profileDialogOpen.Set(false)
	w := a.codeWindow(mygo.WindowOptions{
		Title: a.tr("配置编辑器"), StateKey: "profile-editor", Width: 960, Height: 700,
	}, draftTask, func(pal *palette) {
		a.editView(pal, d)
	})
	a.editWin = w
	w.OnClose(func(e *mygo.CloseEvent) {
		if a.activeJob(draftTask) != nil {
			e.PreventDefault()
			return
		}
		if d.doc.Buffer.Modified() {
			e.PreventDefault()
			a.focusEditor()
			w.Update(func() { d.confirmDiscard.Set(true) })
		}
	})
	w.OnClosed(func() {
		if a.editWin == w {
			a.editWin = nil
			a.form.Set(nil)
		}
	})
	a.focusEditor()
}

func (a *workspace) focusEditor() {
	focusCodeWindow(a.editWin)
}

func focusCodeWindow(w *mygo.Window) {
	if w == nil || w.IsDestroyed() {
		return
	}
	if w.IsMinimized() {
		w.Restore()
	}
	w.Show()
	w.Focus()
}

func (a *workspace) codeWindow(opts mygo.WindowOptions, feedbackScope taskScope, body func(*palette)) *mygo.Window {
	opts.MinWidth, opts.MinHeight = 720, 480
	opts.Content = ui.View(func() {
		a.bindWindowTheme()
		ui.Dynamic(func() {
			_ = a.rev.Get()
			pal := paletteFor()
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
				windowDragStrip()
				windowPane(pal).Style(s.MarginLeft(paneGap), s.Gap(10)).Children(func() {
					body(pal)
					if feedbackScope == 0 {
						return
					}
					ui.Dynamic(func() {
						if message, danger, label, dismiss := a.feedbackMessage(feedbackScope); message != "" {
							ui.Row().Style(s.NoShrink(true), s.Padding(0, pageInset, 10, pageInset)).Children(func() { a.feedback(pal, message, danger, label, dismiss) })
						}
					})
				})
			})
			a.mainControls(pal)
		})
	})
	return mygo.NewWindow(framed(opts))
}

func (a *workspace) codeHeader(pal *palette, title string, scope taskScope, save func()) {
	a.editorHeader(pal, title, scope, save, nil)
}

func (a *workspace) editorHeader(pal *palette, title string, scope taskScope, save, actions func()) {
	layout := a.dashboardLayout()
	if save != nil {
		ui.Shortcut(ui.Cmd, ui.KeyS, func() {
			if a.activeJob(scope) == nil {
				save()
			}
		})
	}
	ui.Row().Style(
		s.NoShrink(true), s.Height(headerH), s.Align(s.Center), s.Gap(8),
		s.Padding(func() s.Edges {
			d := layout.Get()
			return s.Pad(0, d.Right, 0, d.Left)
		}),
	).DragWindow().Children(func() {
		ui.Text(title).Style(s.FontSize(fontPx(16)), s.FontWeight(650), s.TextColor(pal.text), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		if actions != nil {
			actions()
		}
		if save == nil {
			return
		}
		saveLabel := a.tr("保存")
		ui.ButtonBase().Key("editor-save").Label(saveLabel).Tooltip(saveLabel).Style(
			s.Height(toolbarH), s.Radius(toolbarH/2), s.Padding(0, 12), s.Gap(5), s.NoShrink(true), pal.toolButton(),
		).Disabled(a.blocked(scope)).OnClick(save).Children(func() {
			symbol("check", 16)
			ui.Text(saveLabel).Style(dashboard.PageTabFont())
		})
	})
}
