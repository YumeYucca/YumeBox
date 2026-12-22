// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	s "github.com/egoist/mygo/style"
)

func (a *workspace) editView(pal *palette, d *draft) {
	ui.Row().Style(s.Padding(0, pageInset), s.Gap(8), s.Align(s.Center)).Children(func() {
		cancel := actionBtn("editor-cancel", a.tr("取消"), pal).Disabled(a.busy.Get())
		cancel.OnClick(func() {
			if d.dirty() {
				d.confirmDiscard.Set(true)
			} else {
				a.clearDraft()
			}
		})
		name := strings.TrimSpace(d.name.Get())
		if name == "" {
			name = a.tr("新建配置")
		}
		ui.Text(name).Style(s.FontSize(fontPx(17)), s.FontWeight(650), s.TextColor(pal.text), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(name)
		if d.preview.Get() == nil {
			check := actionBtn("editor-preview", a.tr("校验预览"), pal).Disabled(a.busy.Get())
			check.OnClick(func() { a.submit(d, true) })
		}
		save := primaryBtn("editor-save", a.tr("保存"), pal).Disabled(a.busy.Get())
		save.OnClick(func() { a.submit(d, false) })
	})
	if d.confirmDiscard.Get() {
		raised(ui.Row().Style(s.Margin(0, pageInset), s.Wrap(true), s.Padding(10, 12), s.Radius(10), s.Background(pal.chip), s.Align(s.Center), s.Gap(10)), pal).Children(func() {
			ui.Text(a.tr("当前配置有未保存的修改")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.text), s.Grow(1))
			keep := actionBtn("editor-keep", a.tr("继续编辑"), pal)
			keep.OnClick(func() { d.confirmDiscard.Set(false) })
			drop := actionBtn("editor-drop", a.tr("放弃修改"), pal).Disabled(a.busy.Get())
			drop.OnClick(func() { a.clearDraft() })
		})
	}
	if result := d.preview.Get(); result != nil {
		a.showInspection(pal, d, result)
		return
	}
	ui.Column().Style(s.Padding(0, pageInset)).Children(func() {
		a.tabBar(pal, "配置", []navigationItem{{title: "订阅与来源", icon: "link"}, {title: "原始配置", icon: "scroll-text"}, {title: "本地附件", icon: "folder"}}, d.section, tabEqual)
	})
	ui.Dynamic(func() {
		switch d.section.Get() {
		case 0:
			a.sourceEditor(pal, d)
		case 1:
			a.documentEditor(pal, d)
		case 2:
			scrollArea("draft-files", func() {
				ui.Column().Style(s.Background(pal.card), s.Radius(12), s.Padding(12)).Children(func() { a.attachments(pal, d) })
			})
		}
	})
}

func (a *workspace) sourceEditor(pal *palette, d *draft) {
	scrollArea("draft-source", func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			settingsGroup(pal, "", "", func() {
				settingRow(pal, a.tr("订阅链接"), "", func() {
					textField("source", d.source, a.tr("订阅 URL · 本地文件留空"), 320, pal).Style(
						s.Width(func() float32 { return min(460, max(260, (a.paneWidth()-2*pageInset)*.55)) }),
					)
				})
				settingRow(pal, a.tr("配置名称"), "", func() {
					textField("name", d.name, a.tr("留空时使用订阅名称"), 260, pal)
				})
				settingRow(pal, a.tr("更新间隔（小时）"), "", func() {
					textField("interval", d.interval, "24", 76, pal)
				})
				settingRow(pal, a.tr("高级选项"), "", func() {
					a.switchControl("advanced", d.advanced.Get(), a.tr("高级选项"), d.advanced.Set)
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

func (a *workspace) documentEditor(pal *palette, d *draft) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Gap(8)).Children(func() {
		if d.p.Encrypted() {
			ui.Text("AGE 加密配置 · 默认仅本次会话使用").Style(s.FontSize(fontPx(13)), s.Padding(0, pageInset), s.TextColor(pal.text))
			ui.Row().Style(s.Gap(8), s.Padding(0, pageInset), s.Wrap(true)).Children(func() {
				a.keyActions(pal, func() string { return "age-" + d.p.ID }, d.key)
			})
			return
		}
		ui.Row().Style(s.Padding(2, pageInset), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Icon(symbols["scroll-text"]).Style(s.Width(15), s.Height(15), s.TextColor(pal.textMuted))
			ui.Text("config.yaml").Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted), s.Grow(1))
			ui.Text("YAML").Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
		})
		editor.View(d.docs[0]).Key(fmt.Sprintf("editor-%p", d)).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	})
}
