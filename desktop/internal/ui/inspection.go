// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"reflect"
	"strconv"
	"strings"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/profile"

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

func (a *workspace) showInspection(c *ui.Context, pal *palette, d *draft, result *engine.Inspection) {
	modes := []string{"原始配置", "覆写结果", "最终配置", "覆写差异", "运行补丁差异"}
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		back := actionBtn(c, "inspect-back", a.tr("返回编辑"), pal)
		if back.Clicked() {
			d.preview.Set(nil)
		}
		if !result.Encrypted {
			popup(c, "inspect-mode", &d.previewMode, modes, a.tr, 170, pal)
		}
	})
	if result.Encrypted {
		ui.Text(c, "AGE · 校验通过，已隐藏解密内容").FontSize(13).TextColor(pal.textMuted)
		return
	}
	if len(result.Warnings) > 0 {
		ui.Text(c, strings.Join(result.Warnings, " · ")).FontSize(12).TextColor(pal.textMuted).SingleLine().Ellipsis("…")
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
	box := ui.Column(c).Grow(1).MinHeight(0)
	box.Children(func() {
		if before == "" {
			editor.View(c.Key("inspect-view"), doc).Grow(1).FillWidth().MinHeight(0)
			return
		}
		diff := &editor.DiffState{Old: document(before, "input.json").Buffer, New: doc.Buffer, Layout: editor.DiffSplit}
		editor.DiffView(c.Key("inspect-diff"), diff).Grow(1).FillWidth().MinHeight(0)
	})
}

func (a *workspace) routeBuilder(c *ui.Context, pal *palette, d *draft, add func(string, string, string)) {
	editorTab(c, pal, "route-builder", a.tr("自定义路由"), d.routeOpen, func() { d.routeOpen = true })
	ui.DialogBase(c.Key("route-dialog"), &d.routeOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.overlay)
		floating(panel.Width(380).Padding(20).Gap(10).Radius(14).Background(pal.popover), pal).Children(func() {
			ui.Text(c, a.tr("自定义路由")).FontSize(15).FontWeight(650).TextColor(pal.text)
			ui.Column(c).Gap(8).Children(func() {
				popup(c, "route-kind", &d.routeKind, profile.RouteTypes, func(v string) string { return v }, 200, pal)
				textField(c, "route-condition", &d.routeCondition, "域名、网段或进程名", 340, pal)
				textField(c, "route-target", &d.routeTarget, "策略或代理组名称", 340, pal)
			})
			ui.Row(c).Gap(8).Justify(ui.End).Margin(10, 0, 0, 0).Children(func() {
				cancel := actionBtn(c, "route-cancel", a.tr("取消"), pal)
				if cancel.Clicked() {
					d.routeOpen = false
				}
				gen := primaryBtn(c, "route-generate", a.tr("生成规则覆写"), pal).Disabled(a.busy.Get())
				if gen.Clicked() {
					text, err := profile.Route(d.routeKind, d.routeCondition, d.routeTarget)
					if err != nil {
						a.problem.Set(err.Error())
						return
					}
					a.problem.Set("")
					d.routeOpen = false
					add(d.routeCondition, "yaml", text)
				}
			})
		})
	})
}
