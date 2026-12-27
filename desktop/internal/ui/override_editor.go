// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package ui

import (
	"maps"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type overrideDocument struct {
	file           model.OverrideFile
	doc            *editor.State
	confirmDiscard *Signal[bool]
	saved          *Signal[bool]
}

func newOverrideDocument(file model.OverrideFile) *overrideDocument {
	doc := document(file.Content, "override."+file.Ext)
	doc.ReadOnly = strings.HasPrefix(file.ID, "builtin-")
	return &overrideDocument{file: file, doc: doc, confirmDiscard: NewSignal(false), saved: NewSignal(false)}
}

func (a *workspace) openOverrideFile(file model.OverrideFile) {
	d := newOverrideDocument(file)
	a.problem.Set("")
	w := a.codeWindow(mygo.WindowOptions{
		Title: file.Name, StateKey: "override-editor", Width: 960, Height: 700,
	}, runtimeChange, func(pal *palette) {
		a.overrideEditorView(pal, d, mygo.CurrentWindow().Destroy)
	})
	windows := maps.Clone(a.overrideWindows.Peek())
	windows[file.ID] = w
	a.overrideWindows.Set(windows)
	w.OnClose(func(e *mygo.CloseEvent) {
		if !d.doc.Buffer.Modified() {
			return
		}
		e.PreventDefault()
		focusCodeWindow(w)
		w.Update(func() { d.confirmDiscard.Set(true) })
	})
	w.OnClosed(func() {
		windows := maps.Clone(a.overrideWindows.Peek())
		delete(windows, file.ID)
		a.overrideWindows.Set(windows)
	})
	focusCodeWindow(w)
}

func (a *workspace) overrideEditorView(pal *palette, d *overrideDocument, closeWindow func()) {
	var save, actions func()
	if !strings.HasPrefix(d.file.ID, "builtin-") {
		save = func() {
			var content strings.Builder
			if _, err := d.doc.Buffer.WriteTo(&content); err != nil {
				a.problem.Set(err.Error())
				return
			}
			a.saveOverrideDocument(d, content.String())
		}
		actions = func() {
			ui.Show(func() bool {
				_ = d.doc.Version()
				return d.saved.Get() && !d.doc.Buffer.Modified()
			}, func() {
				ui.Text(a.tr("已保存")).Style(s.TextColor(pal.textMuted), s.FontSize(fontPx(13)))
			})
			if d.file.ID == "" {
				actionBtn("override-clear", a.tr("清除覆写"), pal).Disabled(a.blocked(runtimeChange)).
					OnClick(func() { a.saveOverrideDocument(d, "") })
			}
		}
		ui.Watch(a.blocked(runtimeChange), func(locked, _ bool) {
			d.doc.ReadOnly = locked
			d.doc.Refresh()
		})
	}
	a.editorHeader(pal, d.file.Name, runtimeChange, save, actions)
	a.discardPrompt(pal, d.confirmDiscard, runtimeChange, "当前覆写有未保存的修改", closeWindow)
	if d.file.ID == "" {
		ui.Text(a.tr("保存后自动应用到本地配置。")).Style(s.Margin(0, pageInset), s.TextColor(pal.textMuted), s.FontSize(fontPx(13)))
	}
	codeView(pal, d.doc)
}

func (a *workspace) saveOverrideDocument(d *overrideDocument, content string) {
	file := d.file
	version := d.doc.Buffer.Version()
	saved := func() {
		d.file.Content = content
		if d.doc.Buffer.Version() != version {
			return
		}
		if content == "" {
			d.doc.Buffer.Reset("")
		} else {
			d.doc.Buffer.MarkSaved()
		}
		d.doc.Refresh()
		d.saved.Set(true)
		d.confirmDiscard.Set(false)
	}
	a.problem.Set("")
	if content == file.Content {
		saved()
		return
	}
	file.Content = content
	if file.ID == "" {
		if err := override.ValidateNativePatch(content); err != nil {
			a.problem.Set(err.Error())
			return
		}
		a.saveDefaultOverride(content, saved)
		return
	}
	next := a.cfg.Peek().OverrideLibrary.WithFiles(file)
	a.changeOverrideLibrary(next, "", &file, saved)
}
