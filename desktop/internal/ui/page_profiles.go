// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) profiles(pal *palette) {
	if d := a.form.Get(); d != nil {
		a.editView(pal, d)
		return
	}
	ui.Row().Style(s.Padding(0, pageInset), s.Gap(12), s.Wrap(true), s.Align(s.Center)).Children(func() {
		// Keep all import actions on one baseline, even when the row wraps.
		action := func(key, title string, primary bool) ui.Element {
			return buttonElement(key, a.tr(title), "", primary, max(toolbarH, fontPx(24)), 8, false, pal).Disabled(a.busy)
		}
		add := action("profile-add", "添加订阅", true)
		add.OnClick(func() {
			a.edit(profile.New(""))
		})
		ui.Spacer()
		local := action("profile-local", "本地文件", false)
		local.OnClick(func() {
			a.pick("导入配置", a.importPath)
		})
		qr := action("profile-qr", "二维码", false)
		qr.OnClick(func() {
			a.pick("选择二维码图片", a.importQR)
		})
		clip := action("profile-clipboard", "剪贴板", false).Tooltip(a.tr("粘贴订阅链接"))
		clip.OnClick(func() {
			raw := strings.TrimSpace(mygo.Clipboard.ReadText())
			p := profile.New("")
			p.Source = raw
			if !p.Remote() {
				p.Source = ""
				p.Name = a.tr("剪贴板")
				p.Content = []byte(raw)
			}
			a.edit(p)
		})
	})
	lib := a.library.Get()
	if lib == nil || len(lib.Profiles) == 0 {
		a.emptyStateFill(pal, pal.card, "profiles", emptySceneInbox, a.tr("导入第一份配置"), a.tr("拖入 YAML 文件，或添加订阅链接。"), nil)
		return
	}
	scrollArea("profiles", func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			for i, p := range lib.Profiles {
				a.profileCard(pal, lib, i, p)
			}
		})
	})
}

func (a *workspace) profileCard(pal *palette, lib *profile.Library, i int, p profile.Profile) {
	active := p.ID == lib.Active
	kind, name := a.tr("本地文件"), "scroll-text"
	if p.Remote() {
		kind, name = a.tr("订阅"), "link"
	}
	if p.Encrypted() {
		kind += " · AGE"
	}
	box := workspaceCard(pal).Style(s.Padding(16, 18))
	if active {
		box.Style(pal.selectionFill(), s.BorderWidth(1), s.BorderColor(pal.rowSelBorder))
	}
	box.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Box().Style(s.Width(38), s.Height(38), s.Radius(10), s.Background(pal.text.Alpha(.065)), s.TextColor(pal.text), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				symbol(name, 18)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(p.Name).Style(s.FontSize(fontPx(14)), s.FontWeight(650), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				info := kind
				if p.UpdatedAt > 0 {
					info += "  ·  " + a.tr("更新") + " " + time.UnixMilli(p.UpdatedAt).Format("01/02 15:04")
				}
				ui.Text(info).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
			if active {
				ui.Row().Style(s.Gap(5), s.Padding(4, 9), s.Radius(10), s.Background(pal.text.Alpha(.065)), s.TextColor(pal.text), s.Align(s.Center)).Children(func() {
					ui.Icon(checkIcon).Style(s.Width(13), s.Height(13))
					ui.Text(a.tr("当前配置")).Style(s.FontSize(fontPx(12)), s.FontWeight(500))
				})
			} else {
				enable := primaryBtn("profile-enable-"+p.ID, a.tr("启用"), pal).Disabled(a.busy)
				enable.OnClick(func() {
					next := *lib
					next.Active = p.ID
					a.changeLibrary(next, nil, "")
				})
			}
		})
		if p.Remote() || p.Total > 0 {
			used := p.Upload + p.Download
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					amount := formatBytes(used)
					if p.Total > 0 {
						amount += "  /  " + formatBytes(p.Total)
					}
					ui.Text(a.tr("已用")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
					ui.Text(amount).Style(s.FontSize(fontPx(12)), s.FontWeight(550), s.TextColor(pal.text), s.Grow(1), s.SingleLine(true))
					if p.Expire > 0 {
						ui.Text(time.UnixMilli(p.Expire).Format("2006.01.02")+"  "+a.tr("到期")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
					}
				})
				if p.Total > 0 {
					fraction := min(1, max(0, float32(used)/float32(p.Total)))
					ui.Box().Style(s.Height(6), s.Radius(3), s.Background(pal.card)).Children(func() {
						ui.Box().Style(s.Height(6), s.Radius(3), s.Width(fraction), s.Background(pal.accent))
					})
				}
			})
		}
		ui.Row().Style(s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
			edit := actionBtn("profile-edit-"+p.ID, a.tr("编辑"), pal).Disabled(a.busy)
			edit.OnClick(func() {
				a.edit(p)
			})
			if p.Remote() {
				update := actionBtn("profile-update-"+p.ID, a.tr("更新"), pal).Disabled(a.busy)
				update.OnClick(func() {
					a.updateProfile(p)
				})
			}
			ui.Spacer()
			small := func(key, iconName, label string, fn func(), disabled func() bool) ui.Element {
				b := roundAction(pal, key, iconName, label).Disabled(disabled)
				b.OnClick(func() {
					fn()
				})
				return b
			}
			small("profile-copy-"+p.ID, "copy", a.tr("复制"), func() { a.edit(p.Clone()) }, func() bool { return a.busy.Get() })
			small("profile-up-"+p.ID, "up", a.tr("上移"), func() { a.changeLibrary(lib.Move(i, i-1), nil, "") }, func() bool { return a.busy.Get() || i == 0 })
			small("profile-down-"+p.ID, "down", a.tr("下移"), func() { a.changeLibrary(lib.Move(i, i+1), nil, "") }, func() bool { return a.busy.Get() || i == len(lib.Profiles)-1 })
			del := roundAction(pal, "profile-del-"+p.ID, "delete", a.tr("删除")).Disabled(a.busy)
			del.Style(s.TextColor(pal.danger))
			del.OnClick(func() {
				removed := p
				a.confirm = &confirmation{
					open: true, title: a.tr("删除配置"), detail: removed.Name, action: a.tr("确认删除"),
					run: func() { a.changeLibrary(lib.Remove(removed.ID), nil, "") },
				}
			})
		})
	})
}
