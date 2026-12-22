// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/profile"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) importButton(pal *palette, layout ui.Reader[dashboardLayout]) {
	if a.editorDraft() != nil {
		headerAction(pal, layout, "profile-resume", "edit", a.tr("继续编辑")).OnClick(a.focusEditor)
		return
	}
	headerAction(pal, layout, "profile-import", "plus", a.tr("导入")).
		Tooltip(a.tr("导入配置")).Disabled(a.blocked(draftTask)).OnClick(a.showProfileImport)
}

func (a *workspace) showProfileImport() {
	if a.editWin != nil {
		a.focusEditor()
		return
	}
	a.navigate("配置")
	if a.form.Peek() == nil {
		a.profileDrawer.Set(true)
	}
}

func (a *workspace) profileImportDialog(pal *palette) {
	var back bool
	// DialogBase also requests dismissal on Escape and backdrop clicks.
	ui.Watch(a.profileDrawer.Get, func(open, wasOpen bool) {
		if open || !wasOpen {
			return
		}
		d := a.form.Peek()
		if d != nil && d.mode == profileCode {
			return
		}
		if a.activeJob(draftTask) != nil {
			a.profileDrawer.Set(true)
			return
		}
		if d != nil && d.dirty() {
			back = false
			a.profileDrawer.Set(true)
			d.confirmDiscard.Set(true)
			return
		}
		a.form.Set(nil)
		a.problem.Set("")
	})
	ui.DialogBase(a.profileDrawer, func(backdrop, panel ui.Element) {
		title := func() string {
			if d := a.form.Get(); d != nil && d.mode == profileSettings {
				if d.newLocal() {
					return a.tr("新建本地配置")
				}
				return a.tr("编辑信息")
			}
			return a.tr("导入配置")
		}
		backdrop.Style(s.Align(s.End), s.Padding(paneInset+6), s.Background(pal.overlay))
		slide := s.TranslatePercent(105, 0)
		floating(panel.Key("profile-import-panel").Label(title).Style(
			s.Width(max(360, fontPx(310))), s.MaxWidth(s.Fill), s.Height(s.Fill), s.MinHeight(0),
			s.Background(pal.card), s.Radius(workspaceCardRadius), s.Overflow(s.Clip),
			s.Enter(slide), s.Exit(slide), ui.Animate(&ui.Transition{Pose: true, Animation: pageMotion, ExitDuration: 150 * time.Millisecond}),
		), pal)
		ui.DynamicOn(a.form.Get, func(d *draft) {
			sources := func() {
				a.form.Set(nil)
				a.problem.Set("")
			}
			ui.Row().Style(s.NoShrink(true), s.Padding(16, 14, 16, 18), s.Align(s.Center), s.Gap(8)).Children(func() {
				if d != nil && (d.mode == importSettings || d.newLocal()) {
					roundButton(pal, "profile-import-back", a.tr("返回")).Disabled(a.blocked(draftTask)).Children(func() {
						ui.Icon(chevronLeftIcon).Style(s.Width(18), s.Height(18))
					}).OnClick(func() {
						if d.dirty() {
							back = true
							d.confirmDiscard.Set(true)
							return
						}
						sources()
					})
				}
				workspaceTitle(pal, title()).Style(s.Grow(1))
				roundAction(pal, "profile-import-close", "x", a.tr("关闭")).Disabled(a.blocked(draftTask)).OnClick(func() { a.profileDrawer.Set(false) })
			})
			if d == nil {
				scrollArea("profile-sources", ui.NewScrollState(), func() { a.importSources(pal) })
				return
			}
			a.importForm(pal, d, func() {
				if back {
					sources()
				} else {
					a.clearDraft()
				}
			})
		})
		ui.Dynamic(func() {
			if message, danger, label, dismiss := a.feedbackMessage(draftTask); message != "" {
				ui.Row().Style(s.NoShrink(true), s.Padding(0, pageInset, pageInset, pageInset)).Children(func() { a.feedback(pal, message, danger, label, dismiss) })
			}
		})
	})
}

func (a *workspace) importSources(pal *palette) {
	option := func(key, icon, title, detail string, run func()) {
		label := a.tr(title)
		scope := draftTask
		if key == "profile-local" || key == "profile-qr" {
			scope |= dialogTask
		}
		ui.ButtonBase().Key(key).Label(label).Disabled(a.blocked(scope)).Style(
			s.Width(s.Fill), s.Padding(16, 14), s.Gap(12), s.Align(s.Center), s.Justify(s.Start),
			s.Radius(compactCardRadius), s.TextColor(pal.text), s.Background(pal.chip),
			s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.rowSelected)),
			ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
		).Children(func() {
			symbol(icon, 20)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(label).Style(s.FontSize(fontPx(14)), s.FontWeight(600))
				ui.Text(detail).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
			})
			symbol("right", 16).Style(s.TextColor(pal.textMuted))
		}).OnClick(run)
	}
	ui.Column().Style(s.Gap(workspaceCardGap)).Children(func() {
		option("profile-add", "link", "订阅链接", "HTTP / HTTPS", func() { a.reviewImport(profile.New("")) })
		option("profile-local", "folder", "本地文件", "YAML / YML", func() { a.pick(draftTask, a.tr("打开本地配置"), a.importPath) })
		option("profile-qr", "qr", "二维码", "PNG / JPEG", func() { a.pick(draftTask, a.tr("选择二维码图片"), a.importQR) })
		option("profile-clipboard", "copy", "剪贴板", a.tr("订阅链接")+" / YAML", a.importClipboard)
		option("profile-new", "edit", "新建本地配置", a.tr("原始配置"), func() { a.beginDraft(profile.New(""), profileSettings) })
	})
}

func (d *draft) newLocal() bool {
	return d.mode == profileSettings && len(d.p.Content) == 0 && d.p.Source == ""
}

func (a *workspace) importForm(pal *palette, d *draft, discard func()) {
	subscription := d.p.Remote() || d.mode == importSettings && len(d.p.Content) == 0
	encrypted := d.p.Encrypted()
	scrollArea("profile-import-form", ui.NewScrollState(), func() {
		ui.Column().Style(s.Gap(16)).Disabled(a.blocked(draftTask)).Children(func() {
			input := func(label string, makeField func()) {
				ui.Column().Style(s.Gap(7)).Children(func() {
					ui.Text(a.tr(label)).Style(s.FontSize(fontPx(13)), s.FontWeight(550), s.TextColor(pal.text))
					ui.Row().Style(s.MinWidth(0)).Children(makeField)
				})
			}
			if subscription {
				input("订阅链接", func() { textField("import-url", d.source, "https://", 0, pal) })
			} else if !d.newLocal() {
				headerTitle(pal, a.tr("原始配置"), formatBytes(int64(len(d.p.Content))))
			}
			input("配置名称", func() {
				hint := a.tr("配置名称")
				if subscription {
					hint = a.tr("留空时使用订阅名称")
				}
				textField("import-name", d.name, hint, 0, pal)
			})
			if encrypted {
				input("AGE 密钥", func() { secureField("import-key", d.key, a.tr("AGE 密钥"), 0, pal) })
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					a.keyActions(pal, func() string { return "age-" + d.p.ID }, d.key)
				})
			}
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Text(a.tr("高级选项")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.text), s.Grow(1))
				a.switchControl("advanced", d.advanced.Peek(), a.tr("高级选项"), d.advanced.Set)
			})
			ui.Show(d.advanced, func() {
				if !subscription && !d.newLocal() {
					input("订阅链接", func() { textField("source", d.source, a.tr("订阅 URL · 本地文件留空"), 0, pal) })
				}
				if !d.newLocal() {
					input("更新间隔（小时）", func() { textField("interval", d.interval, "24", 0, pal) })
					input("User-Agent", func() { textField("agent", d.agent, a.tr("自定义 User-Agent"), 0, pal) })
				}
				if !encrypted && subscription {
					input("AGE 密钥", func() { secureField("age-key", d.key, a.tr("AGE 密钥（可选）"), 0, pal) })
				}
				a.attachments(pal, d)
			})
		})
	})
	a.discardPrompt(pal, d, discard)
	ui.Row().Style(s.NoShrink(true), s.Padding(pageInset), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
		incomplete := func() bool {
			if a.running(draftTask) || encrypted && d.key.Get() == "" {
				return true
			}
			if subscription {
				return strings.TrimSpace(d.source.Get()) == ""
			}
			return strings.TrimSpace(d.name.Get()) == ""
		}
		if d.newLocal() {
			ui.Spacer()
			primaryBtn("import-edit", a.tr("编辑文件"), pal).Disabled(incomplete).OnClick(func() { a.submit(d, editContent) })
			return
		}
		if !encrypted {
			actionBtn("import-edit", a.tr("编辑文件"), pal).Disabled(incomplete).OnClick(func() { a.submit(d, editContent) })
		}
		actionBtn("profile-preview", a.tr("校验预览"), pal).Disabled(incomplete).OnClick(func() { a.submit(d, previewContent) })
		ui.Spacer()
		label := "保存"
		if d.mode == importSettings {
			label = "导入"
		}
		primaryBtn("import-save", a.tr(label), pal).Disabled(func() bool {
			return incomplete() || a.running(libraryTask)
		}).OnClick(func() { a.submit(d, saveProfile) })
	})
}
