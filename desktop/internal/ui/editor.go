// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/profile"
	"github.com/YumeYucca/YumeBox/resources"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/google/uuid"
)

func (a *workspace) editView(c *ui.Context, pal *palette, d *draft) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		cancel := actionBtn(c, "editor-cancel", a.tr("取消"), pal).Disabled(a.busy.Get())
		if cancel.Clicked() {
			if d.dirty() {
				d.confirmDiscard = true
			} else {
				a.form.Set(nil)
			}
		}
		name := strings.TrimSpace(d.name.Get())
		if name == "" {
			name = a.tr("新建配置")
		}
		ui.Text(c, name).FontSize(17).FontWeight(650).TextColor(pal.text).Grow(1).SingleLine()
		if d.preview.Get() == nil {
			check := actionBtn(c, "editor-preview", a.tr("校验预览"), pal).Disabled(a.busy.Get())
			if check.Clicked() {
				a.submit(d, true)
			}
		}
		save := primaryBtn(c, "editor-save", a.tr("保存"), pal).Disabled(a.busy.Get())
		if save.Clicked() {
			a.submit(d, false)
		}
	})
	if d.confirmDiscard {
		raised(ui.Row(c).Padding(10, 12).Radius(10).Background(pal.chip).AlignItems(ui.Center).Gap(10), pal).Children(func() {
			ui.Text(c, a.tr("当前配置有未保存的修改")).FontSize(13).TextColor(pal.text).Grow(1)
			keep := actionBtn(c, "editor-keep", a.tr("继续编辑"), pal)
			if keep.Clicked() {
				d.confirmDiscard = false
			}
			drop := actionBtn(c, "editor-drop", a.tr("放弃修改"), pal).Disabled(a.busy.Get())
			if drop.Clicked() {
				a.form.Set(nil)
			}
		})
	}
	if result := d.preview.Get(); result != nil {
		a.showInspection(c, pal, d, result)
		return
	}
	a.tabBar(c, pal, []navigationItem{{"订阅与来源", "link"}, {"原始配置", "scroll-text"}, {"本地附件", "folder"}}, d.section.Get(), func(i int) {
		d.section.Set(i)
	})
	switch d.section.Get() {
	case 0:
		a.sourceEditor(c, pal, d)
	case 1:
		a.documentEditor(c, pal, d)
	case 2:
		ui.Scroll(c.Key("draft-files")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).Background(pal.card).Radius(12).Padding(12).Children(func() { a.attachments(c, pal, d) })
		})
	}
}

func (a *workspace) sourceEditor(c *ui.Context, pal *palette, d *draft) {
	ui.Scroll(c.Key("draft-source")).Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).Gap(16).Children(func() {
			settingsGroup(c, pal, "", "", func() {
				settingRow(c, pal, a.tr("订阅链接"), "", func() {
					textField(c, "source", d.source.Ptr(), a.tr("订阅 URL · 本地文件留空"), 320, pal)
				})
				settingRow(c, pal, a.tr("配置名称"), "", func() {
					textField(c, "name", d.name.Ptr(), a.tr("留空时使用订阅名称"), 260, pal)
				})
				settingRow(c, pal, a.tr("更新间隔（小时）"), "", func() {
					textField(c, "interval", d.interval.Ptr(), "24", 76, pal)
				})
				settingRow(c, pal, a.tr("高级选项"), "", func() {
					toggle(c.Key("advanced"), d.advanced.Ptr(), pal)
				})
			})
			if d.advanced.Get() || d.p.Encrypted() {
				settingsGroup(c, pal, "", "", func() {
					settingRow(c, pal, "User-Agent", "", func() {
						textField(c, "agent", d.agent.Ptr(), a.tr("自定义 User-Agent"), 260, pal)
					})
					settingRow(c, pal, a.tr("AGE 密钥"), "", func() {
						secureField(c, "age-key", d.key.Ptr(), a.tr("AGE 密钥（可选）"), 260, pal)
					})
					if d.p.Encrypted() {
						settingRow(c, pal, a.tr("密钥操作"), "", func() {
							a.keyActions(c, pal, func() string { return "age-" + d.p.ID }, d.key)
						})
					}
				})
			}
		})
	})
}

func editorTab(c *ui.Context, pal *palette, key, label string, selected bool, fn func()) {
	row := ui.Row(c.Key(key)).Height(28).Padding(0, 8).Gap(8).AlignItems(ui.Center).Radius(6).FillWidth()
	if selected {
		row.Background(pal.rowSelected)
		chosen(row, pal)
	} else if row.Hovered() {
		row.Background(pal.rowHover)
	}
	if row.Clicked() {
		fn()
	}
	row.Children(func() {
		ui.Text(c, label).FontSize(12.5).TextColor(pal.text).SingleLine().Ellipsis("…").MinWidth(0)
	})
}

func (a *workspace) documentEditor(c *ui.Context, pal *palette, d *draft) {
	ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Gap(14).Children(func() {
		ui.Scroll(c.Key("draft-tabs")).Width(196).Shrink(0).Padding(10).Gap(6).Radius(12).Background(pal.chip).Children(func() {
			editorTab(c, pal, "tab-config", "config.yaml", d.tab.Get() == 0, func() { d.tab.Set(0) })
			ui.Text(c, a.tr("覆写 · 按顺序执行")).FontSize(12).TextColor(pal.textMuted).Padding(6, 0, 2, 0)
			for i, item := range d.p.Overrides {
				i, item := i, item
				editorTab(c, pal, "tab-override-"+item.ID, item.Name, d.tab.Get() == i+1, func() { d.tab.Set(i + 1) })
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
				editorTab(c, pal, "add-"+ext, "+ "+strings.ToUpper(ext), false, func() {
					text := "{}"
					if ext == "js" {
						text = "function main(config) {\n  return config;\n}"
					}
					add(fmt.Sprintf("覆写 %d · %s", len(d.docs), ext), ext, text)
				})
			}
			a.routeBuilder(c, pal, d, add)
			ui.Text(c, a.tr("内置模板")).FontSize(12).TextColor(pal.textMuted).Padding(6, 0, 2, 0)
			for _, v := range []struct{ title, file string }{{"添加直连规则", "add_direct_rules.yaml"}, {"防止 DNS 泄漏", "prevent_dns_leak.js"}, {"Pudding Dog", "pudding_dog.yaml"}, {"ACL4SSR", "acl4ssr_online_full.yaml"}} {
				v := v
				editorTab(c, pal, "tpl-"+v.file, a.tr(v.title), false, func() {
					b, err := resources.Files.ReadFile("builtin/" + v.file)
					if err != nil {
						a.problem.Set(err.Error())
						return
					}
					add(v.title, filepath.Ext(v.file)[1:], string(b))
				})
			}
		})
		paned(ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Background(pal.card).Radius(12).Padding(12).Gap(8).Clip(), pal).Children(func() {
			tab := d.tab.Get()
			if tab < 0 || tab >= len(d.docs) {
				return
			}
			if tab == 0 && !d.p.Encrypted() {
				ui.Row(c).Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, symbols["scroll-text"]).Size(15, 15).TextColor(pal.textMuted)
					ui.Text(c, "config.yaml").FontSize(12.5).TextColor(pal.textMuted).Grow(1)
					ui.Text(c, "YAML").FontSize(12).TextColor(pal.textMuted)
				})
			}
			if tab == 0 && d.p.Encrypted() {
				ui.Text(c, "AGE 加密配置 · 默认仅本次会话使用").FontSize(13).TextColor(pal.text)
				ui.Row(c).Gap(8).Wrap().Children(func() {
					a.keyActions(c, pal, func() string { return "age-" + d.p.ID }, d.key)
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
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					label := "禁用"
					if d.p.Overrides[i].Disabled {
						label = "启用"
					}
					toggleOverride := actionBtn(c, "override-toggle", a.tr(label), pal)
					if toggleOverride.Clicked() {
						d.p.Overrides[i].Disabled = !d.p.Overrides[i].Disabled
						next := *d
						a.form.Set(&next)
					}
					up := actionBtn(c, "override-up", "↑", pal).Disabled(i == 0)
					if up.Clicked() {
						move(-1)
					}
					down := actionBtn(c, "override-down", "↓", pal).Disabled(i+1 == len(d.p.Overrides))
					if down.Clicked() {
						move(1)
					}
					remove := actionBtn(c, "override-remove", a.tr("移除"), pal)
					if remove.Clicked() {
						d.tab.Set(0)
						d.docs = append(d.docs[:tab], d.docs[tab+1:]...)
						d.p.Overrides = append(d.p.Overrides[:i], d.p.Overrides[i+1:]...)
						next := *d
						a.form.Set(&next)
					}
				})
			}
			editor.View(c.Key(fmt.Sprintf("editor-%d", tab)), d.docs[tab]).Grow(1).FillWidth().MinHeight(0)
		})
	})
}
