// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/profile"
	"github.com/YumeYucca/YumeBox/resources"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/google/uuid"
)

func (a *workspace) editView(pal *palette, d *draft) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		cancel := actionBtn("editor-cancel", a.tr("取消"), pal).Disabled(a.busy)
		cancel.OnClick(func() {
			if d.dirty() {
				d.confirmDiscard = true
			} else {
				a.form.Set(nil)
			}
		})
		name := strings.TrimSpace(d.name.Get())
		if name == "" {
			name = a.tr("新建配置")
		}
		ui.Text(name).Style(s.FontSize(fontPx(17)), s.FontWeight(650), s.TextColor(pal.text), s.Grow(1), s.SingleLine(true))
		if d.preview.Get() == nil {
			check := actionBtn("editor-preview", a.tr("校验预览"), pal).Disabled(a.busy)
			check.OnClick(func() {
				a.submit(d, true)
			})
		}
		save := primaryBtn("editor-save", a.tr("保存"), pal).Disabled(a.busy)
		save.OnClick(func() {
			a.submit(d, false)
		})
	})
	if d.confirmDiscard {
		raised(ui.Row().Style(s.Padding(10, 12), s.Radius(10), s.Background(pal.chip), s.Align(s.Center), s.Gap(10)), pal).Children(func() {
			ui.Text(a.tr("当前配置有未保存的修改")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.text), s.Grow(1))
			keep := actionBtn("editor-keep", a.tr("继续编辑"), pal)
			keep.OnClick(func() {
				d.confirmDiscard = false
			})
			drop := actionBtn("editor-drop", a.tr("放弃修改"), pal).Disabled(a.busy)
			drop.OnClick(func() {
				a.form.Set(nil)
			})
		})
	}
	if result := d.preview.Get(); result != nil {
		a.showInspection(pal, d, result)
		return
	}
	a.tabBar(pal, []navigationItem{{"订阅与来源", "link"}, {"原始配置", "scroll-text"}, {"本地附件", "folder"}}, d.section.Get(), func(i int) {
		d.section.Set(i)
	})
	switch d.section.Get() {
	case 0:
		a.sourceEditor(pal, d)
	case 1:
		a.documentEditor(pal, d)
	case 2:
		ui.ScrollView().Key("draft-files").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Background(pal.card), s.Radius(12), s.Padding(12)).Children(func() { a.attachments(pal, d) })
		})
	}
}

func (a *workspace) sourceEditor(pal *palette, d *draft) {
	ui.ScrollView().Key("draft-source").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			settingsGroup(pal, "", "", func() {
				settingRow(pal, a.tr("订阅链接"), "", func() {
					textField("source", d.source, a.tr("订阅 URL · 本地文件留空"), 320, pal)
				})
				settingRow(pal, a.tr("配置名称"), "", func() {
					textField("name", d.name, a.tr("留空时使用订阅名称"), 260, pal)
				})
				settingRow(pal, a.tr("更新间隔（小时）"), "", func() {
					textField("interval", d.interval, "24", 76, pal)
				})
				settingRow(pal, a.tr("高级选项"), "", func() {
					toggle(d.advanced, pal)
				})
			})
			if d.advanced.Get() || d.p.Encrypted() {
				settingsGroup(pal, "", "", func() {
					settingRow(pal, "User-Agent", "", func() {
						textField("agent", d.agent, a.tr("自定义 User-Agent"), 260, pal)
					})
					settingRow(pal, a.tr("AGE 密钥"), "", func() {
						secureField("age-key", d.key, a.tr("AGE 密钥（可选）"), 260, pal)
					})
					if d.p.Encrypted() {
						settingRow(pal, a.tr("密钥操作"), "", func() {
							a.keyActions(pal, func() string { return "age-" + d.p.ID }, d.key)
						})
					}
				})
			}
		})
	})
}

func editorTab(pal *palette, key, label string, selected bool, fn func()) {
	row := ui.Row().Key(key).Style(s.Height(28), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Radius(6), s.Width(s.Fill))
	if selected {
		row.Style(s.Background(pal.rowSelected))
		chosen(row, pal)
	} else {
		row.Style(s.Hover(s.Background(pal.rowHover)))
	}
	row.OnClick(func() {
		fn()
	})
	row.Children(func() {
		ui.Text(label).Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
	})
}

func (a *workspace) documentEditor(pal *palette, d *draft) {
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Gap(14)).Children(func() {
		ui.ScrollView().Key("draft-tabs").Style(s.Width(196), s.NoShrink(true), s.Padding(10), s.Gap(6), s.Radius(12), s.Background(pal.chip)).Children(func() {
			editorTab(pal, "tab-config", "config.yaml", d.tab.Get() == 0, func() { d.tab.Set(0) })
			ui.Text(a.tr("覆写 · 按顺序执行")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.Padding(6, 0, 2, 0))
			for i, item := range d.p.Overrides {
				i, item := i, item
				editorTab(pal, "tab-override-"+item.ID, item.Name, d.tab.Get() == i+1, func() { d.tab.Set(i + 1) })
			}
			add := func(name, ext, text string) {
				d.p.Overrides = append(d.p.Overrides, profile.Override{ID: "cfg-" + uuid.NewString(), Name: name, Ext: ext, Text: text})
				d.docs = append(d.docs, document(text, "override."+ext))
				d.tab.Set(len(d.docs) - 1)
				d.section.Set(1)
				next := *d
				a.form.Set(&next)
			}
			for _, ext := range []string{"yaml", "js"} {
				ext := ext
				editorTab(pal, "add-"+ext, "+ "+strings.ToUpper(ext), false, func() {
					text := "{}"
					if ext == "js" {
						text = "function main(config) {\n  return config;\n}"
					}
					add(fmt.Sprintf("覆写 %d · %s", len(d.docs), ext), ext, text)
				})
			}
			a.routeBuilder(pal, d, add)
			ui.Text(a.tr("内置模板")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.Padding(6, 0, 2, 0))
			for _, v := range []struct{ title, file string }{{"添加直连规则", "add_direct_rules.yaml"}, {"防止 DNS 泄漏", "prevent_dns_leak.js"}, {"Pudding Dog", "pudding_dog.yaml"}, {"ACL4SSR", "acl4ssr_online_full.yaml"}} {
				v := v
				editorTab(pal, "tpl-"+v.file, a.tr(v.title), false, func() {
					b, err := resources.Files.ReadFile("builtin/" + v.file)
					if err != nil {
						a.problem.Set(err.Error())
						return
					}
					add(v.title, filepath.Ext(v.file)[1:], string(b))
				})
			}
		})
		paned(ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(pal.card), s.Radius(12), s.Padding(12), s.Gap(8), s.Overflow(s.Clip)), pal).Children(func() {
			tab := d.tab.Get()
			if tab < 0 || tab >= len(d.docs) {
				return
			}
			if tab == 0 && !d.p.Encrypted() {
				ui.Row().Style(s.Padding(2, 6), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(symbols["scroll-text"]).Style(s.Width(15), s.Height(15), s.TextColor(pal.textMuted))
					ui.Text("config.yaml").Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted), s.Grow(1))
					ui.Text("YAML").Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
				})
			}
			if tab == 0 && d.p.Encrypted() {
				ui.Text("AGE 加密配置 · 默认仅本次会话使用").Style(s.FontSize(fontPx(13)), s.TextColor(pal.text))
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					a.keyActions(pal, func() string { return "age-" + d.p.ID }, d.key)
				})
				return
			}
			if tab > 0 {
				i := tab - 1
				move := func(n int) {
					j := i + n
					os := d.p.Overrides
					os[i], os[j] = os[j], os[i]
					d.docs[i+1], d.docs[j+1] = d.docs[j+1], d.docs[i+1]
					d.tab.Set(j + 1)
					next := *d
					a.form.Set(&next)
				}
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					label := "禁用"
					if d.p.Overrides[i].Disabled {
						label = "启用"
					}
					toggleOverride := actionBtn("override-toggle", a.tr(label), pal)
					toggleOverride.OnClick(func() {
						d.p.Overrides[i].Disabled = !d.p.Overrides[i].Disabled
						next := *d
						a.form.Set(&next)
					})
					up := actionBtn("override-up", "↑", pal).Disabled(i == 0)
					up.OnClick(func() {
						move(-1)
					})
					down := actionBtn("override-down", "↓", pal).Disabled(i+1 == len(d.p.Overrides))
					down.OnClick(func() {
						move(1)
					})
					remove := actionBtn("override-remove", a.tr("移除"), pal)
					remove.OnClick(func() {
						d.tab.Set(0)
						d.docs = append(d.docs[:tab], d.docs[tab+1:]...)
						d.p.Overrides = append(d.p.Overrides[:i], d.p.Overrides[i+1:]...)
						next := *d
						a.form.Set(&next)
					})
				})
			}
			editor.View(d.docs[tab]).Key(fmt.Sprintf("editor-%d", tab)).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		})
	})
}
