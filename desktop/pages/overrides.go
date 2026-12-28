// SPDX-License-Identifier: AGPL-3.0-or-later
package pages

import (
	"encoding/json"
	"net/url"
	"path"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	desktop "github.com/YumeYucca/YumeBox/desktop/internal/ui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (r *routerView) loadOverrides(raw string) bool {
	if raw == "" {
		raw = "{}"
	}
	if raw == r.overrideData {
		return true
	}
	var lib model.OverrideLibrary
	if json.Unmarshal([]byte(raw), &lib) != nil {
		r.failure.Set("无法读取文件。")
		return false
	}
	r.overrideData = raw
	r.overrideLibrary.Set(&lib)
	return true
}

func (r *routerView) saveLibrary(lib *model.OverrideLibrary, profileID, openID string) {
	data, err := json.Marshal(lib)
	if err != nil || len(data) > 512<<10 {
		r.failure.Set("覆写保存失败，请检查配置和服务状态。")
		return
	}
	r.execute("override_library", Settings{Content: string(data), PreviousOverride: r.overrideData, ID: profileID, Name: openID})
}

func (r *routerView) openOverride(file model.OverrideFile, readonly bool) {
	doc := dashboard.Document(file.Content, "override."+file.Ext)
	doc.ReadOnly = readonly
	r.failure.Set("")
	r.editor.Set(&profileEdit{action: "override", id: file.ID, name: ui.NewSignal(file.Name), doc: doc, discard: ui.NewSignal(false)})
}

func (r *routerView) overrideCards(pal *dashboard.Palette, tr func(string) string) {
	desktop.OverrideCards(pal, tr, r.overrideLibrary.Get, r.locked, func(id string) bool {
		d := r.editor.Get()
		return d != nil && d.action == "override" && d.id == id
	}, func(id, name, ext string, builtin bool) {
		if builtin {
			for _, b := range override.BuiltIns() {
				if b.ID == id {
					r.execute("override_builtin", Settings{ID: id, Name: b.Filename})
					return
				}
			}
		} else if id == "" {
			r.openOverride(model.OverrideFile{Name: name, Ext: ext, Content: r.savedOverride.Peek()}, false)
		} else if file, ok := r.overrideLibrary.Peek().Find(id); ok {
			r.openOverride(file, false)
		}
	}, func(id, name string) { r.openEdit("override_delete", Settings{ID: id, Name: name}, Settings{}) })
}

func (r *routerView) overrideToolbar(pal *dashboard.Palette, tr func(string) string, layout ui.Reader[dashboard.Layout]) {
	submit := func() {
		if r.locked() {
			return
		}
		raw := strings.TrimSpace(r.overrideURL.Peek())
		if raw == "" {
			r.run("override_import")
			return
		}
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil || u.Scheme != "https" {
			r.failure.Set("覆写链接无效")
			return
		}
		name := path.Base(u.Path)
		if name == "." || name == "/" {
			name = u.Hostname()
		}
		r.execute("override_url", Settings{Name: name, Subscription: raw})
	}
	dashboard.ImportToolbar(pal, tr, r.overrideURL, layout, "override-url", "粘贴覆写链接", "覆写链接", submit, func() {
		dashboard.FileImportButton(pal, tr, r.overrideURL, func() float32 { return layout.Get().Tab }, "override-import", "打开本地覆写", "导入远程覆写", func(bool) func() bool { return r.locked }, submit)
	})
}

func (r *routerView) receiveOverrides(action string, draft Settings, content string) {
	if action == "override_builtin" {
		for _, b := range override.BuiltIns() {
			if b.ID == draft.ID {
				r.openOverride(model.OverrideFile{ID: b.ID, Name: r.tr(b.Name), Ext: b.Ext, Content: content}, true)
				return
			}
		}
		return
	}
	type item struct{ Name, Content string }
	files := []item{{draft.Name, content}}
	if action == "override_import" {
		files = nil
		if json.Unmarshal([]byte(content), &files) != nil || len(files) == 0 {
			r.failure.Set("请选择 YAML 或 JavaScript 覆写文件")
			return
		}
	}
	var imported []model.OverrideFile
	for _, entry := range files {
		file, err := override.ImportContent(entry.Name, entry.Content)
		if err != nil {
			r.failure.Set(err.Error())
			return
		}
		imported = append(imported, file)
	}
	r.saveLibrary(r.overrideLibrary.Peek().WithFiles(imported...), "", imported[0].ID)
}

func (r *routerView) overrideDialog(pal *dashboard.Palette, panel ui.Element, d *profileEdit, close func()) {
	title, action := d.name.Peek(), r.tr("保存")
	var save func()
	var body func()
	lib := r.overrideLibrary.Peek()
	switch d.action {
	case "bindings":
		title = r.tr("配置覆写")
		panel.Style(s.Width(540))
		order := desktop.NewOverrideOrder(model.Profile{ID: d.id, Name: d.name.Peek()}, lib, r.tr)
		body = func() {
			ui.Text(d.name).Style(muted)
			bindings := order.Render(r.tr, r.locked)
			save = func() { r.saveLibrary(lib.WithBindings(d.id, bindings()), d.id, "") }
		}
	case "override_delete":
		title, action = r.tr("确认删除覆写？"), r.tr("确认删除")
		body = func() {
			ui.Text(d.name).Style(muted)
			ui.Text(r.tr("删除后也会移除配置中的关联。")).Style(muted)
		}
		save = func() { r.saveLibrary(lib.WithoutFile(d.id), "", "") }
	default:
		panel.Style(s.Width(960), s.Height(700))
		body = func() { dashboard.CodeView(pal, d.doc) }
		if !d.doc.ReadOnly {
			save = func() {
				content := d.doc.Buffer.String()
				if d.id == "" {
					if err := override.Validate(content); err != nil {
						r.failure.Set(err.Error())
						return
					}
					r.execute("override_save", Settings{Content: content, PreviousOverride: r.savedOverride.Peek()})
				} else if file, ok := lib.Find(d.id); ok {
					file.Content = content
					if err := override.ValidateFile(file); err != nil {
						r.failure.Set(err.Error())
						return
					}
					r.saveLibrary(lib.WithFiles(file), "", "")
				}
			}
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(title).Style(heading, s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		if d.doc != nil && save != nil {
			ui.PrimaryButton(action).Key("override-editor-save").Disabled(r.locked).OnClick(save)
		}
		dashboard.Action(pal, "override-close", "x", r.tr("关闭"), pal.ToolIcon, r.busy, close)
	})
	if d.discard != nil {
		ui.Show(d.discard, func() {
			ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(r.tr("当前覆写有未保存的修改")).Style(s.Grow(1))
				ui.Button(r.tr("继续编辑")).OnClick(func() { d.discard.Set(false) })
				ui.Button(r.tr("放弃修改")).OnClick(func() { r.editor.Set(nil) })
			})
		})
	}
	body()
	ui.Show(func() bool { return r.failure.Get() != "" }, func() { ui.Text(func() string { return r.tr(r.failure.Get()) }).Style(s.TextColor(pal.Danger)) })
	if d.doc == nil {
		ui.Row().Style(row).Children(func() { ui.Spacer(); ui.PrimaryButton(action).Disabled(r.locked).OnClick(save) })
	}
}
