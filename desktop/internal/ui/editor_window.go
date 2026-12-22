// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) openEditor(d *draft, p profile.Profile) {
	var previous *draft
	if d.mode != profileCode {
		previous = d
		previous.confirmDiscard.Set(false)
		form := *d
		form.mode = profileCode
		form.confirmDiscard = NewSignal(false)
		d = &form
	}
	d.p = p
	d.doc = document(string(p.Content), "config.yaml")
	a.problem.Set("")
	a.form.Set(d)
	a.profileDrawer.Set(false)
	w := a.codeWindow(mygo.WindowOptions{
		Title: a.tr("配置编辑器"), StateKey: "profile-editor", Width: 960, Height: 700,
	}, func(pal *palette) {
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
			a.form.Set(previous)
			a.profileDrawer.Set(previous != nil)
		}
	})
	a.focusEditor()
}

func (a *workspace) focusEditor() {
	w := a.editWin
	if w == nil {
		w = a.previewWin
	}
	if w == nil {
		return
	}
	if w.IsMinimized() {
		w.Restore()
	}
	w.Show()
	w.Focus()
}

func (a *workspace) codeWindow(opts mygo.WindowOptions, body func(*palette)) *mygo.Window {
	opts.MinWidth, opts.MinHeight = 720, 480
	opts.Content = ui.View(func() {
		ui.Effect(func() {
			cfg := a.cfg.Get()
			_ = ui.Untrack(func() bool { a.applyTheme(cfg); return true })
		})
		ui.Dynamic(func() {
			pal := paletteFor()
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
				windowDragStrip()
				windowPane(pal).Style(s.MarginLeft(paneGap), s.Gap(10)).Children(func() {
					body(pal)
					ui.Dynamic(func() {
						if message, danger, label, dismiss := a.feedbackMessage(draftTask); message != "" {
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

func (a *workspace) codeHeader(pal *palette, title string, save func()) {
	layout := a.dashboardLayout()
	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if a.activeJob(draftTask|libraryTask) == nil {
			save()
		}
	})
	ui.Row().Style(
		s.NoShrink(true), s.Height(headerH), s.Align(s.Center), s.Gap(8),
		s.Padding(func() s.Edges {
			d := layout.Get()
			return s.Pad(0, d.right, 0, d.left)
		}),
	).DragWindow().Children(func() {
		ui.Text(title).Style(s.FontSize(fontPx(16)), s.FontWeight(650), s.TextColor(pal.text), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		headerAction(pal, layout, "editor-save", "check", a.tr("保存")).Disabled(a.blocked(draftTask | libraryTask)).OnClick(save)
	})
}
