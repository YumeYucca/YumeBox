// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) profiles(c *ui.Context, pal *palette) {
	if d := a.form.Get(); d != nil {
		a.editView(c, pal, d)
		return
	}
	ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
		add := primaryBtn(c, "profile-add", a.tr("添加订阅"), pal).Disabled(a.busy.Get())
		if add.Clicked() {
			a.edit(profile.New(""))
		}
		local := actionBtn(c, "profile-local", a.tr("本地文件"), pal).Disabled(a.busy.Get())
		if local.Clicked() {
			a.pick("导入配置", a.importPath)
		}
		qr := actionBtn(c, "profile-qr", a.tr("二维码"), pal).Disabled(a.busy.Get())
		if qr.Clicked() {
			a.pick("选择二维码图片", a.importQR)
		}
		clip := actionBtn(c, "profile-clipboard", a.tr("剪贴板"), pal).Disabled(a.busy.Get())
		if clip.Clicked() {
			raw := strings.TrimSpace(mygo.Clipboard.ReadText())
			p := profile.New("")
			p.Source = raw
			if !p.Remote() {
				p.Source = ""
				p.Name = "剪贴板"
				p.Content = []byte(raw)
			}
			a.edit(p)
		}
	})
	ui.Scroll(c.Key("profiles")).Grow(1).MinHeight(0).Children(func() {
		lib := a.library.Get()
		if lib == nil || len(lib.Profiles) == 0 {
			ui.Column(c).Background(pal.chip).Radius(12).AlignItems(ui.Center).Padding(40, 20).Gap(10).Children(func() {
				ui.Image(c, icon).Size(56, 56)
				ui.Text(c, a.tr("导入第一份配置")).FontSize(15).FontWeight(650).TextColor(pal.text)
				ui.Text(c, a.tr("拖入 YAML 文件，或添加订阅链接。")).FontSize(13).TextColor(pal.textMuted)
			})
			return
		}
		ui.Column(c).Gap(12).Children(func() {
			for i, p := range lib.Profiles {
				a.profileCard(c, pal, lib, i, p)
			}
		})
	})
}

func (a *workspace) profileCard(c *ui.Context, pal *palette, lib *profile.Library, i int, p profile.Profile) {
	active := p.ID == lib.Active
	kind, name := a.tr("本地文件"), "scroll-text"
	if p.Remote() {
		kind, name = a.tr("订阅"), "link"
	}
	if p.Encrypted() {
		kind += " · AGE"
	}
	box := ui.Column(c).Radius(12).Background(pal.chip).Padding(12, 14).Gap(12)
	if active {
		box.Border(1, pal.accent.Alpha(.35))
	}
	box.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Box(c).Size(38, 38).Radius(10).Background(pal.accent.Alpha(.12)).TextColor(pal.accent).Center().Children(func() {
				symbol(c, name, 18)
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, p.Name).FontSize(14).FontWeight(650).TextColor(pal.text).SingleLine().Ellipsis("…")
				info := kind + "  ·  " + a.tr("覆写") + " " + strconv.Itoa(len(p.Overrides))
				if p.UpdatedAt > 0 {
					info += "  ·  " + a.tr("更新") + " " + time.UnixMilli(p.UpdatedAt).Format("01/02 15:04")
				}
				ui.Text(c, info).FontSize(12).TextColor(pal.textMuted).SingleLine().Ellipsis("…")
			})
			if active {
				ui.Row(c).Gap(5).Padding(4, 9).Radius(10).Background(pal.accent.Alpha(.12)).TextColor(pal.accent).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, checkIcon).Size(13, 13)
					ui.Text(c, a.tr("当前配置")).FontSize(12).FontWeight(500)
				})
			} else {
				enable := primaryBtn(c, "profile-enable-"+p.ID, a.tr("启用"), pal).Disabled(a.busy.Get())
				if enable.Clicked() {
					next := *lib
					next.Active = p.ID
					a.changeLibrary(next, nil, "")
				}
			}
		})
		if p.Remote() || p.Total > 0 {
			used := p.Upload + p.Download
			ui.Column(c).Gap(6).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					amount := formatBytes(used)
					if p.Total > 0 {
						amount += "  /  " + formatBytes(p.Total)
					}
					ui.Text(c, a.tr("已用")).FontSize(12).TextColor(pal.textMuted)
					ui.Text(c, amount).FontSize(12).FontWeight(550).TextColor(pal.text).Grow(1).SingleLine()
					if p.Expire > 0 {
						ui.Text(c, time.UnixMilli(p.Expire).Format("2006.01.02")+"  "+a.tr("到期")).FontSize(12).TextColor(pal.textMuted)
					}
				})
				if p.Total > 0 {
					fraction := min(1, max(0, float32(used)/float32(p.Total)))
					ui.Box(c).Height(6).Radius(3).Background(pal.card).Children(func() {
						ui.Box(c).Height(6).Radius(3).Width(fraction).Background(pal.accent)
					})
				}
			})
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			edit := actionBtn(c, "profile-edit-"+p.ID, a.tr("编辑"), pal).Disabled(a.busy.Get())
			if edit.Clicked() {
				a.edit(p)
			}
			if p.Remote() {
				update := actionBtn(c, "profile-update-"+p.ID, a.tr("更新"), pal).Disabled(a.busy.Get())
				if update.Clicked() {
					a.updateProfile(p)
				}
			}
			ui.Spacer(c)
			small := func(key, iconName, label string, fn func(), disabled bool) ui.Element {
				b := roundAction(c, pal, key, iconName, label).Disabled(disabled)
				if b.Clicked() {
					fn()
				}
				return b
			}
			small("profile-copy-"+p.ID, "copy", a.tr("复制"), func() { a.edit(p.Clone()) }, a.busy.Get())
			small("profile-up-"+p.ID, "up", a.tr("上移"), func() { a.changeLibrary(lib.Move(i, i-1), nil, "") }, a.busy.Get() || i == 0)
			small("profile-down-"+p.ID, "down", a.tr("下移"), func() { a.changeLibrary(lib.Move(i, i+1), nil, "") }, a.busy.Get() || i == len(lib.Profiles)-1)
			del := roundAction(c, pal, "profile-del-"+p.ID, "delete", a.tr("删除")).Disabled(a.busy.Get())
			del.TextColor(pal.danger)
			if del.Clicked() {
				removed := p
				a.confirm = &confirmation{
					open: true, title: a.tr("删除配置"), detail: removed.Name, action: a.tr("确认删除"),
					run: func() { a.changeLibrary(lib.Remove(removed.ID), nil, "") },
				}
			}
		})
	})
}
