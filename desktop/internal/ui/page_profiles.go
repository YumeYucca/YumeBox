// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package ui

import (
	"fmt"
	"math"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) profiles(pal *palette) {
	// Activating a profile keeps the slice. With, Move and Remove replace it.
	rows := ui.NewMemoFunc(func() []profile.Profile {
		return a.library.Get().Profiles
	}, func(prev, next []profile.Profile) bool {
		return len(prev) == len(next) && (len(prev) == 0 || &prev[0] == &next[0])
	})
	scroll := a.scrolls.forPage("profiles")
	ui.Dynamic(func() {
		profiles := rows.Get()
		if len(profiles) == 0 {
			a.emptyStateFill(pal, pal.card, "profiles", emptySceneInbox, a.tr("导入第一份配置"), a.tr("拖入 YAML 文件，或添加订阅链接。"), nil)
			return
		}
		scrollArea("profiles", scroll, func() {
			ui.Column().Style(s.PaddingTop(pageInset), s.Gap(workspaceCardGap)).Children(func() {
				a.cardGrid(len(profiles), 160+fontPx(240), func(i int) {
					p := profiles[i]
					a.profileCard(pal, p)
					// The menu is a sibling so it never activates the card.
					a.profileMenu(pal, p)
				})
			})
		})
	})
}

func (a *workspace) profileSource(p profile.Profile) string {
	source := a.tr("本地文件")
	if p.Remote() {
		source = a.tr("订阅")
	}
	if p.Encrypted() {
		source += " · AGE"
	}
	return source
}

func (a *workspace) profileCard(pal *palette, p profile.Profile) {
	active := ui.NewMemo(func() bool { return a.library.Get().Active == p.ID })
	card := workspaceCard(pal).Key("profile-"+p.ID).Style(
		s.Grow(1), s.Padding(12, 16, 16, 16), s.Gap(10),
	).Role(ui.RoleRadio).Label(p.Name).Checked(active.Get).Focusable()
	card.MaterialFunc(func() ui.Material {
		surface := pal.interactiveCard()
		if active.Get() {
			surface.outline, surface.outlinePx = pal.text, 1
		}
		return surface
	})
	card.OnClick(func() { a.selectProfile(p.ID) })
	source := a.profileSource(p)
	hint := source
	if p.UpdatedAt > 0 {
		at := time.UnixMilli(p.UpdatedAt)
		source += "  ·  " + at.Format("01/02 15:04")
		hint += " · " + a.tr("更新时间") + " " + at.Format(time.DateTime)
	}
	card.Children(func() {
		ui.Row().Style(s.MinHeight(32), s.PaddingRight(36), s.Align(s.Center)).Children(func() {
			ui.Text(p.Name).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(16)), s.FontWeight(650),
				s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).Tooltip(p.Name + " · " + hint)
		})
		a.profileSummary(pal, p, source)
	})
}

func (a *workspace) profileSummary(pal *palette, p profile.Profile, source string) {
	if p.Total <= 0 {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(source).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(13)), s.TextColor(pal.textMuted),
				s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			a.profileExpiry(pal, p.Expire)
		})
		return
	}

	// The number is remaining traffic in the quota's unit. The wave tracks consumption.
	used := p.Upload + p.Download
	remaining := max(0, p.Total-used)
	ratio := min(1, max(0, float64(used)/float64(p.Total)))
	scale, unit := traffic.ByteScale(p.Total)
	precision := 2
	if scale == 1 {
		precision = 0
	}
	number := fmt.Sprintf("%.*f", precision, float64(remaining)/scale)
	total := fmt.Sprintf("/ %.*f %s", precision, float64(p.Total)/scale, unit)
	valueColor, waveColor := pal.text, pal.accent
	if ratio >= .8 {
		valueColor, waveColor = pal.attention, pal.attention
	}
	left := a.tr("剩余") + " " + number + " " + unit
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(5), s.Align(s.Baseline)).
			Tooltip(left).Children(func() {
			ui.Text(a.tr("剩余")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true))
			ui.Text(number).Style(s.FontSize(fontPx(22)), s.FontWeight(650), s.FontFeatures("tnum"),
				s.TextColor(valueColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			ui.Text(total).Style(s.MinWidth(0), s.FontSize(fontPx(13)), s.FontFeatures("tnum"),
				s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		})
		a.profileExpiry(pal, p.Expire)
	})
	profileWave(pal, waveColor, float32(ratio), left)
}

func (a *workspace) profileExpiry(pal *palette, expire int64) {
	if expire <= 0 {
		return
	}
	date := time.UnixMilli(expire)
	// Compare local calendar dates, including across daylight saving changes.
	day := func(t time.Time) int64 {
		y, m, d := t.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
	}
	end := day(date)
	ui.DynamicOn(func() int64 {
		now := a.clock.Get()
		if !now.Before(date) {
			return -1
		}
		return end - day(now)
	}, func(days int64) {
		color := pal.text
		if days <= 10 {
			color = pal.attention
		}
		var label string
		switch {
		case days < 0:
			label = a.tr("已过期")
		case days == 0:
			label = a.tr("今天到期")
		case days < 60:
			label = fmt.Sprintf(a.tr("%d 天后到期"), days)
		case days < 365:
			label = fmt.Sprintf(a.tr("%d 个月后到期"), days/30)
		default:
			label = fmt.Sprintf(a.tr("%d 年后到期"), days/365)
		}
		ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(2)).Tooltip(date.Format(time.DateTime)).Children(func() {
			ui.Text(label).Style(s.FontSize(fontPx(12)), s.FontWeight(700), s.TextColor(color))
			ui.Text(date.Format(time.DateOnly)).Style(s.FontSize(fontPx(11)), s.FontFeatures("tnum"), s.TextColor(pal.textMuted))
		})
	})
}

func profileWave(pal *palette, color s.Color, ratio float32, left string) {
	var points [][2]float32
	ui.Box().Style(s.Height(12)).Label(left).Tooltip(left).Draw(func(p *ui.Painter, r ui.Rect) {
		const stroke, gap, wavelength = 3, 7, 22
		center := r.Y + r.H/2
		head := r.W * ratio
		start := float32(0)
		if head > stroke {
			phase := 0.0
			if p.Hovered() && !p.ReduceMotion() {
				phase = float64(p.Now().UnixMilli()%2000) / 2000
				p.AnimationFrameRate(30)
			}
			steps := max(8, int(head/2))
			points = points[:0]
			for i := 0; i <= steps; i++ {
				x := head * float32(i) / float32(steps)
				taper := min(1, min(x, head-x)/12)
				y := center - 3.6*taper*float32(math.Sin(2*math.Pi*(float64(x)/wavelength-phase)))
				points = append(points, [2]float32{r.X + x, y})
			}
			p.StrokePolyline(points, stroke, color)
			start = head + gap
		}
		if start < r.W {
			p.Fill(ui.Rect{X: r.X + start, Y: center - stroke/2, W: r.W - start, H: stroke}, pal.text.Alpha(.12), stroke/2)
		}
	})
}

func (a *workspace) profileMenu(pal *palette, p profile.Profile) {
	trigger := roundButton(pal, "profile-more-"+p.ID, a.tr("更多")).Style(
		s.Position(s.Absolute), s.Top(10), s.Right(10), s.ZIndex(1), s.Width(36), s.Height(36), s.Radius(12),
	).Children(func() { symbol("ellipsis", 20) })
	actionMenu(trigger, pal, s.End, max(168, fontPx(156)), func(m *ui.MenuParts) {
		item := func(icon, title string) ui.Element {
			label := a.tr(title)
			return m.Item().Label(label).Style(
				navRow(pal), s.TextColor(pal.text), s.Focused(s.Background(pal.rowHover)), s.Disabled(s.TextColor(pal.textFaint)),
			).Children(func() {
				symbol(icon, 16)
				ui.Text(label).Style(s.FontSize(fontPx(13)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
		}
		if !p.Encrypted() {
			item("edit", "编辑文件").Disabled(a.blocked(draftTask)).OnClick(func() { a.edit(p) })
		}
		item("settings", "编辑配置").Disabled(a.blocked(draftTask)).OnClick(func() { a.beginDraft(p, profileSettings) })
		locked := func() bool {
			d := a.form.Get()
			return d != nil && d.p.ID == p.ID || a.running(libraryTask)
		}
		if p.Remote() {
			item("rotate", "更新").Disabled(locked).OnClick(func() { a.updateProfile(p) })
		}
		workspaceRule(pal)
		item("delete", "删除").Style(s.TextColor(pal.danger)).Disabled(locked).OnClick(func() {
			a.confirm = &confirmation{
				open: true, title: a.tr("确认删除配置？"), detail: p.Name, action: a.tr("确认删除"),
				run: func() {
					if d := a.form.Peek(); d != nil && d.p.ID == p.ID {
						a.problem.Set("请先保存或放弃当前编辑")
						return
					}
					a.changeLibrary(a.library.Peek().Remove(p.ID), libraryChange{removedID: p.ID})
				},
			}
			a.invalidate()
		})
	})
}
