// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"reflect"
	"strconv"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (d *draft) dirty() bool {
	p := d.original
	if d.name.Peek() != p.Name || d.agent.Peek() != p.UserAgent || d.source.Peek() != p.Source ||
		d.interval.Peek() != strconv.FormatInt(p.Interval/3600000, 10) || !reflect.DeepEqual(d.p.Files, p.Files) {
		return true
	}
	if !p.Encrypted() && len(d.docs) > 0 && d.docs[0].Buffer.String() != string(p.Content) {
		return true
	}
	return false
}

func (a *workspace) showInspection(pal *palette, d *draft, result *engine.Inspection) {
	ui.Row().Style(s.Padding(0, pageInset), s.Gap(8), s.Align(s.Center)).Children(func() {
		back := actionBtn("inspect-back", a.tr("返回编辑"), pal)
		back.OnClick(func() { d.preview.Set(nil) })
		ui.Text(a.tr("配置校验预览")).Style(s.FontSize(fontPx(15)), s.FontWeight(600), s.TextColor(pal.text))
	})
	if result.Encrypted {
		ui.Text("AGE · 校验通过，已隐藏解密内容").Style(s.FontSize(fontPx(13)), s.Padding(0, pageInset), s.TextColor(pal.textMuted))
		return
	}
	modes := []string{"原始配置", "最终配置"}
	ui.Row().Style(s.Padding(0, pageInset), s.Gap(8), s.Align(s.Center)).Children(func() {
		popup("inspect-mode", &d.previewMode, modes, a.tr, 150, pal)
	})
	text := result.Final
	if d.previewMode == "原始配置" {
		text = result.Original
	}
	doc := document(text, "preview.yaml")
	doc.ReadOnly = true
	editor.View(doc).Key("inspect-view").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
}
