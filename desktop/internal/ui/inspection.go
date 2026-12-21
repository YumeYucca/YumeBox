// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"reflect"
	"strconv"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func (d *draft) dirty() bool {
	p := d.original
	if d.name.Peek() != p.Name || d.agent.Peek() != p.UserAgent || d.source.Peek() != p.Source || d.key.Peek() != d.originalKey ||
		d.interval.Peek() != strconv.FormatInt(p.Interval/3600000, 10) || !reflect.DeepEqual(d.p.Files, p.Files) {
		return true
	}
	return !p.Encrypted() && d.docs[0].Buffer.String() != string(p.Content)
}

func (a *workspace) showInspection(pal *palette, d *draft, result *engine.Inspection) {
	modes := []string{"原始配置", "最终配置", "运行补丁差异"}
	ui.Row(appCtx).Gap(8).AlignItems(ui.Center).Children(func() {
		back := actionBtn("inspect-back", a.tr("返回编辑"), pal)
		if back.Clicked() {
			d.preview.Set(nil)
		}
		if !result.Encrypted {
			popup("inspect-mode", &d.previewMode, modes, a.tr, 170, pal)
		}
	})
	if result.Encrypted {
		display.Text(appCtx, "AGE · 校验通过，已隐藏解密内容", display.TextProps{
			Type: display.TextSecondary, FontSize: fontPx(13),
		})
		return
	}
	var before string
	after := result.Final
	switch d.previewMode {
	case "原始配置":
		after = result.Original
	case "运行补丁差异":
		before = result.Original
	}
	doc := document(after, "preview.json")
	doc.ReadOnly = true
	box := surfaceCard(pal).Grow(1).MinHeight(0).Padding(10).Clip()
	box.Children(func() {
		if before == "" {
			appCtx.Key("inspect-view")
			editor.View(appCtx, doc).Grow(1).FillWidth().MinHeight(0)
			return
		}
		diff := &editor.DiffState{Old: document(before, "input.json").Buffer, New: doc.Buffer, Layout: editor.DiffSplit}
		appCtx.Key("inspect-diff")
		editor.DiffView(appCtx, diff).Grow(1).FillWidth().MinHeight(0)
	})
}
