// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/resources"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/google/uuid"
)

func (a *workspace) editView(d *draft) {
	confirm := ui.NewSignal(false)
	ui.Row().Style(row).Children(func() {
		action(a.tr("取消"), func() {
			if d.dirty() {
				confirm.Set(true)
				return
			}
			a.form.Set(nil)
		}).Disabled(a.busy)
		ui.Text(func() string {
			if name := strings.TrimSpace(d.name.Get()); name != "" {
				return name
			}
			return a.tr("新建配置")
		}).Style(stretch, sectionTitle, s.SingleLine(true))
		ui.Show(func() bool { return d.preview.Get() == nil }, func() { action(a.tr("校验预览"), func() { a.submit(d, true) }).Disabled(a.busy) })
		primary(a.tr("保存"), func() { a.submit(d, false) }).Disabled(a.busy)
	})
	ui.Show(confirm, func() {
		ui.Row().Style(row, s.Background(sheet), s.Radius(12), s.Padding(8, 12)).Children(func() {
			ui.Text(a.tr("当前配置有未保存的修改")).Style(stretch)
			action(a.tr("继续编辑"), func() { confirm.Set(false) })
			action(a.tr("放弃修改"), func() { a.form.Set(nil) }).Disabled(a.busy)
		})
	})
	ui.DynamicOn(d.preview.Get, func(result *engine.Inspection) {
		if result != nil {
			a.showInspection(d, result)
			return
		}
		a.tabBar([]navigationItem{{"订阅与来源", "link"}, {"原始配置", "scroll-text"}, {"本地附件", "folder"}}, d.section.Get, d.section.Set)
		ui.DynamicOn(d.section.Get, func(part int) {
			switch part {
			case 0:
				a.sourceEditor(d)
			case 1:
				a.documentEditor(d)
			case 2:
				ui.ScrollView().Style(stretch).Children(func() { ui.Column().Style(card).Children(func() { a.attachments(d) }) })
			}
		})
	})
}

func (a *workspace) sourceEditor(d *draft) {
	ui.ScrollView().Style(stretch, s.Gap(14)).Children(func() {
		ui.Column().Style(card, s.Gap(15), s.Padding(24)).Children(func() {

			a.sectionHeading("link", "订阅链接", mint)
			ui.TextInput(d.source).Label(a.tr("订阅链接")).Placeholder(a.tr("订阅 URL · 本地文件留空")).Style(input)
			ui.Text(a.tr("配置名称")).Style(muted)
			ui.TextInput(d.name).Label(a.tr("配置名称")).Placeholder(a.tr("留空时使用订阅名称")).Style(input)
			ui.Row().Style(row).Children(func() {
				ui.Text(a.tr("更新间隔（小时）")).Style(stretch)
				ui.TextInput(d.interval).Style(s.Width(76), s.Height(36))
			})
			ui.Box().Style(s.Height(1), s.Background(divider))
			ui.Row().Style(row).Children(func() {
				ui.Switch(d.advanced, a.tr("高级选项"))
				ui.Spacer()
				action(a.tr("编辑 YAML 与覆写"), func() { d.section.Set(1) })
			})
			ui.Show(func() bool { return d.advanced.Get() || d.p.Encrypted() }, func() {
				ui.TextInput(d.agent).Placeholder(a.tr("自定义 User-Agent")).Style(input)
				ui.TextInput(d.key).Password(true).Placeholder(a.tr("AGE 密钥（可选）")).Style(input)
				if d.p.Encrypted() {
					ui.Row().Style(row).Children(func() { a.keyActions(func() string { return "age-" + d.p.ID }, d.key) })
				}
			})
		})
	})
}

func (a *workspace) documentEditor(d *draft) {
	ui.Row().Style(stretch, s.MinHeight(0), s.Align(s.Stretch), s.Gap(14)).Children(func() {
		ui.ScrollView().Style(s.Width(196), s.Gap(8), s.Background(sheet), s.Radius(18), s.Padding(12)).Children(func() {
			tabButton := func(label string, index int) {
				action(label, func() { d.tab.Set(index) }).Style(s.Justify(s.Start), s.SingleLine(true), s.Dynamic(func() s.Attr {
					if d.tab.Get() == index {
						return s.Of(s.Background(accent.Alpha(.12)), s.TextColor(accent))
					}
					return s.Of(s.Background(s.Transparent), s.TextColor(ink))
				}))
			}
			tabButton("config.yaml", 0)
			ui.Text(a.tr("覆写 · 按顺序执行")).Style(muted, s.Margin(8, 0, 2, 0))
			for i, item := range d.p.Overrides {
				tabButton(item.Name, i+1)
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
				action("+ "+strings.ToUpper(ext), func() {
					text := "{}"
					if ext == "js" {
						text = "function main(config) {\n  return config;\n}"
					}
					add(fmt.Sprintf("覆写 %d · %s", len(d.docs), ext), ext, text)
				})
			}
			a.routeBuilder(add)
			ui.Text(a.tr("内置模板")).Style(muted)
			for _, v := range []struct{ title, file string }{{"添加直连规则", "add_direct_rules.yaml"}, {"防止 DNS 泄漏", "prevent_dns_leak.js"}, {"Pudding Dog", "pudding_dog.yaml"}, {"ACL4SSR", "acl4ssr_online_full.yaml"}} {
				action(a.tr(v.title), func() {
					b, err := resources.Files.ReadFile("builtin/" + v.file)
					if err != nil {
						a.problem.Set(err.Error())
						return
					}
					add(v.title, filepath.Ext(v.file)[1:], string(b))
				})
			}

		})
		ui.Column().Style(card, stretch, s.MinHeight(0), s.Padding(12), s.Gap(8), s.Overflow(s.Clip)).Children(func() {
			ui.DynamicOn(d.tab.Get, func(tab int) {
				if tab < 0 || tab >= len(d.docs) {
					return
				}
				if tab == 0 && !d.p.Encrypted() {
					ui.Row().Style(row, s.Padding(3, 7)).Children(func() {
						symbol("scroll-text", 16)
						ui.Text("config.yaml").Style(muted)
						ui.Spacer()
						ui.Text("YAML").Style(muted)
					})
				}
				if tab == 0 && d.p.Encrypted() {
					ui.Text("AGE 加密配置 · 默认仅本次会话使用")
					ui.Row().Style(row).Children(func() { a.keyActions(func() string { return "age-" + d.p.ID }, d.key) })
					return
				}
				if tab > 0 {
					ui.Row().Style(row).Children(func() {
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
						label := "禁用"
						if d.p.Overrides[i].Disabled {
							label = "启用"
						}
						action(a.tr(label), func() { d.p.Overrides[i].Disabled = !d.p.Overrides[i].Disabled; next := *d; a.form.Set(&next) })
						action("↑", func() { move(-1) }).Disabled(i == 0)
						action("↓", func() { move(1) }).Disabled(i+1 == len(d.p.Overrides))
						action(a.tr("移除"), func() {
							d.tab.Set(0)
							d.docs = append(d.docs[:tab], d.docs[tab+1:]...)
							d.p.Overrides = append(d.p.Overrides[:i], d.p.Overrides[i+1:]...)
							next := *d
							a.form.Set(&next)
						})
					})
				}
				editor.View(d.docs[tab]).Style(stretch, s.Width(s.Fill), s.Radius(10))
			})
		})
	})
}
