// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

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

func (a *workspace) showInspection(d *draft, result *engine.Inspection) {
	mode := ui.NewSignal("最终配置")
	ui.Row().Style(row).Children(func() {
		action(a.tr("返回编辑"), func() { d.preview.Set(nil) })
		if !result.Encrypted {
			ui.SelectNamed(mode, []string{"原始配置", "覆写结果", "最终配置", "覆写差异", "运行补丁差异"}, a.tr).Style(stretch)
		}
	})
	if result.Encrypted {
		ui.Text("AGE · 校验通过，已隐藏解密内容")
		return
	}
	if len(result.Warnings) > 0 {
		ui.Text(strings.Join(result.Warnings, " · ")).Style(muted, s.SingleLine(true))
	}
	ui.DynamicOn(mode.Get, func(which string) {
		var before string
		after := result.Final
		switch which {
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
		if before == "" {
			editor.View(doc).Style(stretch, s.Width(s.Fill))
			return
		}
		diff := &editor.DiffState{Old: document(before, "input.json").Buffer, New: doc.Buffer, Layout: editor.DiffSplit, Connectors: true}
		editor.DiffView(diff).Style(stretch, s.Width(s.Fill))
	})
}

func (a *workspace) routeBuilder(add func(string, string, string)) {
	kind := ui.NewSignal(profile.RouteTypes[0])
	condition := ui.NewSignal("")
	target := ui.NewSignal("DIRECT")
	open := ui.NewSignal(false)
	action(a.tr("自定义路由"), func() { open.Set(!open.Peek()) })
	ui.Show(open.Get, func() {
		ui.Select(kind, profile.RouteTypes)
		ui.TextInput(condition).Placeholder("域名、网段或进程名")
		ui.TextInput(target).Placeholder("策略或代理组名称")
		action(a.tr("生成规则覆写"), func() {
			text, err := profile.Route(kind.Peek(), condition.Peek(), target.Peek())
			if err != nil {
				a.problem.Set(err.Error())
				return
			}
			a.problem.Set("")
			add(condition.Peek(), "yaml", text)
		}).Disabled(a.busy)
	})
}
