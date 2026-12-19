// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) profiles() {
	ui.DynamicOn(a.form.Get, func(d *draft) {
		if d != nil {
			a.editView(d)
			return
		}
		ui.Row().Style(row).Children(func() {
			primary(a.tr("添加订阅"), func() { a.edit(profile.New("")) })
			action(a.tr("本地文件"), func() { a.pick("导入配置", a.importPath) })
			action(a.tr("二维码"), func() { a.pick("选择二维码图片", a.importQR) })
			action(a.tr("剪贴板"), func() {
				raw := strings.TrimSpace(mygo.Clipboard.ReadText())
				p := profile.New("")
				p.Source = raw
				if !p.Remote() {
					p.Source = ""
					p.Name = "剪贴板"
					p.Content = []byte(raw)
				}
				a.edit(p)
			})
		})
		ui.ScrollView().Style(stretch, s.Gap(16)).Children(func() {
			ui.DynamicOn(a.library.Get, func(lib *profile.Library) {
				if len(lib.Profiles) == 0 {
					ui.Column().Style(card, s.Align(s.Center), s.Padding(44)).Children(func() {
						ui.Image(icon).Style(s.Width(66), s.Height(66))
						ui.Text(a.tr("导入第一份配置")).Style(heading)
						ui.Text(a.tr("拖入 YAML 文件，或添加订阅链接。")).Style(muted)
					})
				}
				for i, p := range lib.Profiles {
					a.profileCard(lib, i, p)
				}
			})
		})
	})
}

func (a *workspace) profileCard(lib *profile.Library, i int, p profile.Profile) {
	active := p.ID == lib.Active
	kind, name := a.tr("本地文件"), "scroll-text"
	if p.Remote() {
		kind, name = a.tr("订阅"), "link"
	}
	if p.Encrypted() {
		kind += " · AGE"
	}
	box := ui.Column().Style(card, s.Padding(20, 23), s.Gap(16))
	if active {
		box.Style(s.BorderColor(accent.Alpha(.35)))
	}
	box.Children(func() {
		ui.Row().Style(row, s.Gap(14)).Children(func() {
			ui.Box().Style(s.Width(46), s.Height(46), s.Radius(18), s.Background(accent.Alpha(.12)), s.TextColor(accent), s.Align(s.Center), s.Justify(s.Center)).Children(func() { symbol(name, 22) })
			ui.Column().Style(stretch, s.Gap(5)).Children(func() {
				ui.Text(p.Name).Style(s.FontSize(19), s.FontWeight(s.Bold), s.SingleLine(true))
				info := kind + "  ·  " + a.tr("覆写") + " " + strconv.Itoa(len(p.Overrides))
				if p.UpdatedAt > 0 {
					info += "  ·  " + a.tr("更新") + " " + time.UnixMilli(p.UpdatedAt).Format("01/02 15:04")
				}
				ui.Text(info).Style(muted, s.SingleLine(true))
			})
			if active {
				ui.Row().Style(row, s.Gap(6), s.Radius(16), s.Padding(7, 12), s.Background(accent.Alpha(.12)), s.TextColor(accent)).Children(func() { symbol("circle-check-big", 16); ui.Text(a.tr("当前配置")).Style(s.FontWeight(s.Semibold)) })
			} else {
				primary(a.tr("启用"), func() { next := *lib; next.Active = p.ID; a.changeLibrary(next, nil, "") }).Disabled(a.busy)
			}
		})
		if p.Remote() || p.Total > 0 {
			used := p.Upload + p.Download
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Row().Style(row).Children(func() {
					amount := formatBytes(used)
					if p.Total > 0 {
						amount += "  /  " + formatBytes(p.Total)
					}
					ui.Text(a.tr("已用")).Style(muted)
					ui.Text(amount).Style(s.FontWeight(s.Semibold), stretch, s.SingleLine(true))
					if p.Expire > 0 {
						ui.Text(time.UnixMilli(p.Expire).Format("2006.01.02") + "  " + a.tr("到期")).Style(muted)
					}
				})
				if p.Total > 0 {
					fraction := min(100, max(0, float32(used)*100/float32(p.Total)))
					ui.Box().Style(s.Height(8), s.Radius(4), s.Background(wash)).Children(func() { ui.Box().Style(s.Width(s.Percent(fraction)), s.Height(8), s.Radius(4), s.Background(accent)) })
				}
			})
		}
		ui.Row().Style(row, s.Gap(8)).Children(func() {
			action(a.tr("编辑"), func() { a.edit(p) }).Disabled(a.busy)
			if p.Remote() {
				action(a.tr("更新"), func() { a.update(p) }).Disabled(a.busy)
			}
			ui.Spacer()
			small := func(icon, key string, fn func()) ui.Element {
				return roundAction(icon, a.tr(key), fn).Style(s.Width(36), s.Height(36), s.Radius(18), s.Background(wash), s.BorderWidth(0)).Disabled(a.busy)
			}
			small("copy", "复制", func() { a.edit(p.Clone()) })
			small("up", "上移", func() { a.changeLibrary(lib.Move(i, i-1), nil, "") }).Disabled(func() bool { return i == 0 || a.busy.Get() })
			small("down", "下移", func() { a.changeLibrary(lib.Move(i, i+1), nil, "") }).Disabled(func() bool { return i == len(lib.Profiles)-1 || a.busy.Get() })
			confirm := ui.NewSignal(false)
			ui.Show(confirm, func() {
				action(a.tr("取消"), func() { confirm.Set(false) })
				action(a.tr("确认删除"), func() { a.changeLibrary(lib.Remove(p.ID), nil, "") }).Style(s.TextColor(s.Hex("#cf5366"))).Disabled(a.busy)
			}, func() { small("delete", "删除", func() { confirm.Set(true) }).Style(s.TextColor(s.Hex("#cf5366"))) })
		})
	})
}
