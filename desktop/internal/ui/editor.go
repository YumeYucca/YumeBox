// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
)

func (a *workspace) editView(pal *palette, d *draft) {
	if !d.adding {
		ui.Row(appCtx).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			cancel := actionBtn("editor-cancel", a.tr("取消"), pal).Disabled(a.busy.Get())
			if cancel.Clicked() {
				if d.dirty() {
					d.confirmDiscard.Set(true)
				} else {
					a.clearDraft()
				}
			}
			name := strings.TrimSpace(d.name.Get())
			if name == "" {
				name = a.tr("新建配置")
			}
			workspaceTitle(pal, name).Grow(1).SingleLine().Ellipsis("…").Tooltip(name)
			a.draftActions(pal, d)
		})
	}
	if d.confirmDiscard.Get() {
		feedback.Alert(appCtx, a.tr("当前配置有未保存的修改"), feedback.AlertProps{
			Type: feedback.Warning, Variant: feedback.Outlined,
		})
		ui.Row(appCtx).Gap(8).Wrap().Children(func() {
			keep := actionBtn("editor-keep", a.tr("继续编辑"), pal)
			if keep.Clicked() {
				d.confirmDiscard.Set(false)
			}
			drop := actionBtn("editor-drop", a.tr("放弃修改"), pal).Disabled(a.busy.Get())
			if drop.Clicked() {
				a.clearDraft()
			}
		})
	}
	a.draftContent(pal, d)
	if d.adding {
		workspaceRule(pal)
		ui.Row(appCtx).Shrink(0).Justify(ui.End).Wrap().Gap(8).Children(func() {
			a.draftActions(pal, d)
		})
	}
}

func (a *workspace) draftActions(pal *palette, d *draft) {
	if d.preview.Get() == nil {
		preview := actionBtn("editor-preview", a.tr("校验预览"), pal).Disabled(a.busy.Get())
		if preview.Clicked() {
			a.submit(d, true)
		}
	}
	save := primaryBtn("editor-save", a.tr("保存"), pal).Disabled(a.busy.Get())
	if save.Clicked() {
		a.submit(d, false)
	}
}

func (a *workspace) draftContent(pal *palette, d *draft) {
	if result := d.preview.Get(); result != nil {
		a.showInspection(pal, d, result)
		return
	}
	a.tabBar(pal, []navigationItem{{"订阅与来源", "link"}, {"原始配置", "scroll-text"}, {"本地附件", "folder"}}, d.section.Ptr())
	switch d.section.Get() {
	case 0:
		a.sourceEditor(pal, d)
	case 1:
		a.documentEditor(pal, d)
	case 2:
		scrollArea("draft-files", nil, func() {
			surfaceCard(pal).Children(func() { a.attachments(pal, d) })
		}).Grow(1).MinHeight(0)
	}
}

func (a *workspace) sourceEditor(pal *palette, d *draft) {
	scrollArea("draft-source", nil, func() {
		contentColumn(520).Padding(2, 2, 8, 2).Gap(14).Children(func() {
			profileField(pal, a.tr("订阅链接"), func() {
				textField("source", d.source, a.tr("订阅 URL · 本地文件留空"), 0, pal).Label(a.tr("订阅链接")).FillWidth().Grow(0)
			})
			profileField(pal, a.tr("配置名称"), func() {
				textField("name", d.name, a.tr("留空时使用订阅名称"), 0, pal).Label(a.tr("配置名称")).FillWidth().Grow(0)
			})
			profileField(pal, a.tr("更新间隔（小时）"), func() {
				textField("interval", d.interval, "24", 96, pal).Label(a.tr("更新间隔（小时）"))
			})
			workspaceRule(pal)
			ui.Row(appCtx).AlignItems(ui.Center).Gap(8).Children(func() {
				display.Text(appCtx, a.tr("高级选项"), display.TextProps{FontSize: fontPx(14)}).Grow(1)
				toggleSwitch("advanced", d.advanced.Ptr(), a.tr("高级选项"))
			})
			if d.advanced.Get() || d.p.Encrypted() {
				profileField(pal, "User-Agent", func() {
					textField("agent", d.agent, a.tr("自定义 User-Agent"), 0, pal).FillWidth().Grow(0)
				})
				profileField(pal, a.tr("AGE 密钥"), func() {
					secureField("age-key", d.key, a.tr("AGE 密钥（可选）"), 0, pal).FillWidth().Grow(0)
				})
				if d.p.Encrypted() {
					ui.Row(appCtx).Gap(8).Wrap().Children(func() {
						a.keyActions(pal, func() string { return "age-" + d.p.ID }, d.key)
					})
				}
			}
		})
	}).Grow(1).MinHeight(0)
}

func profileField(pal *palette, label string, input func()) {
	ui.Column(appCtx).Gap(6).Children(func() {
		display.Text(appCtx, label, display.TextProps{
			Type: display.TextSecondary, Strong: true, FontSize: fontPx(13),
		})
		input()
	})
}

func (a *workspace) documentEditor(pal *palette, d *draft) {
	surfaceCard(pal).Grow(1).MinHeight(0).Padding(12).Gap(8).Clip().Children(func() {
		if d.p.Encrypted() {
			display.Text(appCtx, "AGE 加密配置 · 默认仅本次会话使用", display.TextProps{FontSize: fontPx(13)})
			ui.Row(appCtx).Gap(8).Wrap().Children(func() {
				a.keyActions(pal, func() string { return "age-" + d.p.ID }, d.key)
			})
			return
		}
		ui.Row(appCtx).Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(appCtx, symbols["scroll-text"]).FontSize(15).TextColor(pal.textMuted)
			display.Text(appCtx, "config.yaml", display.TextProps{
				Type: display.TextSecondary, FontSize: fontPx(12.5),
			}).Grow(1)
			display.Text(appCtx, "YAML", display.TextProps{
				Type: display.TextSecondary, FontSize: fontPx(12),
			})
		})
		appCtx.Key("editor-config")
		editor.View(appCtx, d.docs[0]).Grow(1).FillWidth().MinHeight(0)
	})
}
