// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/profile"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (d *draft) dirty() bool {
	p := d.original
	if d.name.Peek() != p.Name || d.agent.Peek() != p.UserAgent || d.source.Peek() != p.Source || d.interval.Peek() != strconv.FormatInt(p.Interval/3600000, 10) || !reflect.DeepEqual(d.p.Files, p.Files) || len(p.Overrides) != len(d.p.Overrides) {
		return true
	}
	if !p.Encrypted() && d.docs[0].Buffer.String() != string(p.Content) {
		return true
	}
	for i, before := range p.Overrides {
		if before != d.p.Overrides[i] || before.Text != d.docs[i+1].Buffer.String() {
			return true
		}
	}
	return false
}

func (a *workspace) showInspection(pal *palette, d *draft, result *engine.Inspection) {
	modes := []string{"原始配置", "覆写结果", "最终配置", "覆写差异", "运行补丁差异"}
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		back := actionBtn("inspect-back", a.tr("返回编辑"), pal)
		back.OnClick(func() {
			d.preview.Set(nil)
		})
		if !result.Encrypted {
			popup("inspect-mode", &d.previewMode, modes, a.tr, 170, pal)
		}
	})
	if result.Encrypted {
		ui.Text("AGE · 校验通过，已隐藏解密内容").Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
		return
	}
	if len(result.Warnings) > 0 {
		ui.Text(strings.Join(result.Warnings, " · ")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…"))
	}
	var before string
	after := result.Final
	switch d.previewMode {
	case "原始配置":
		after = result.Original
	case "覆写结果":
		after = result.Overridden
	case "覆写差异":
		before, after = result.Original, result.Overridden
	case "运行补丁差异":
		before = result.Overridden
	}
	doc := document(after, "preview.json")
	doc.ReadOnly = true
	box := ui.Column().Style(s.Grow(1), s.MinHeight(0))
	box.Children(func() {
		if before == "" {
			editor.View(doc).Key("inspect-view").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
			return
		}
		diff := &editor.DiffState{Old: document(before, "input.json").Buffer, New: doc.Buffer, Layout: editor.DiffSplit}
		editor.DiffView(diff).Key("inspect-diff").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	})
}

func (a *workspace) routeBuilder(pal *palette, d *draft, add func(string, string, string)) {
	open := boundSignal(fmt.Sprintf("route-open-%p", d), &d.routeOpen)
	editorTab(pal, "route-builder", a.tr("自定义路由"), d.routeOpen, func() {
		d.routeOpen = true
		open.Set(true)
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(pal.overlay))
		floating(panel.Style(s.Width(380), s.Padding(20), s.Gap(10), s.Radius(14), s.Background(pal.popover)), pal).Children(func() {
			ui.Text(a.tr("自定义路由")).Style(s.FontSize(fontPx(15)), s.FontWeight(650), s.TextColor(pal.text))
			ui.Column().Style(s.Gap(8)).Children(func() {
				popup("route-kind", &d.routeKind, profile.RouteTypes, func(v string) string { return v }, 200, pal)
				textField("route-condition", &d.routeCondition, "域名、网段或进程名", 340, pal)
				textField("route-target", &d.routeTarget, "策略或代理组名称", 340, pal)
			})
			ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(10, 0, 0, 0)).Children(func() {
				cancel := actionBtn("route-cancel", a.tr("取消"), pal)
				cancel.OnClick(func() {
					open.Set(false)
				})
				gen := primaryBtn("route-generate", a.tr("生成规则覆写"), pal).Disabled(a.busy)
				gen.OnClick(func() {
					text, err := profile.Route(d.routeKind, d.routeCondition, d.routeTarget)
					if err != nil {
						a.problem.Set(err.Error())
						return
					}
					a.problem.Set("")
					open.Set(false)
					add(d.routeCondition, "yaml", text)
				})
			})
		}).Key("route-dialog")
	})
}
