// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	engine "github.com/YumeYucca/YumeBox/internal/features/core"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (a *workspace) openInspection(result engine.Inspection, save func()) {
	mode := NewSignal("最终配置")
	docs := make(map[string]*editor.State)
	w := a.codeWindow(mygo.WindowOptions{
		Title: a.tr("配置校验预览"), StateKey: "profile-preview", Width: 880, Height: 620,
		Parent: a.win.Load(), Modal: true,
	}, func(pal *palette) {
		a.codeHeader(pal, a.tr("配置校验预览"), save)
		if result.Encrypted {
			ui.Text(a.tr("AGE · 校验通过，已隐藏解密内容")).Style(s.FontSize(fontPx(13)), s.Padding(0, pageInset), s.TextColor(pal.textMuted))
			return
		}
		ui.Row().Style(s.Padding(0, pageInset), s.Gap(8), s.Align(s.Center)).Children(func() {
			popup("inspect-mode", mode, []string{"原始配置", "最终配置"}, a.tr, 180, pal)
		})
		ui.DynamicOn(mode.Get, func(key string) {
			if docs[key] == nil {
				text := result.Final
				if key == "原始配置" {
					text = result.Original
				}
				doc := document(text, "preview.json")
				doc.ReadOnly = true
				docs[key] = doc
			}
			codeView(pal, docs[key])
		})
	})
	a.previewWin = w
	w.OnClosed(func() {
		if a.previewWin == w {
			a.previewWin = nil
		}
	})
	a.focusEditor()
}
