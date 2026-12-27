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

package dashboard

import (
	"fmt"
	"math"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Profiles struct {
	Library                        func() *model.Library
	Remote                         func(model.Profile) bool
	Clock                          func() time.Time
	Tr                             func(string) string
	Width                          func() float32
	Scroll                         func(func())
	Empty                          func()
	Select                         func(string)
	Selecting                      func() string
	EditFile, Edit, Update, Delete func(model.Profile)
	EditLocked                     func() bool
	Locked                         func(model.Profile) bool
}

func CardGrid(width func() float32, count int, minWidth float32, render func(int)) {
	ui.DynamicOn(func() bool {
		return width() >= 2*minWidth+12
	}, func(wide bool) {
		cols := 1
		if wide {
			cols = 2
		}
		for start := 0; start < count; start += cols {
			ui.Row().Style(s.Gap(12), s.Align(s.Stretch)).Children(func() {
				for col := range cols {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
						if i := start + col; i < count {
							render(i)
						}
					})
				}
			})
		}
	})
}

func (a *Profiles) Render(pal *Palette) {
	// Activating a profile keeps the slice. With, Move and Remove replace it.
	rows := ui.NewMemoFunc(func() []model.Profile {
		return a.Library().Profiles
	}, func(prev, next []model.Profile) bool {
		return len(prev) == len(next) && (len(prev) == 0 || &prev[0] == &next[0])
	})
	ui.Dynamic(func() {
		profiles := rows.Get()
		if len(profiles) == 0 {
			a.Empty()
			return
		}
		a.Scroll(func() {
			ui.Column().Style(s.PaddingTop(18), s.Gap(12)).Children(func() {
				CardGrid(a.Width, len(profiles), 160+fontPx(240), func(i int) {
					p := profiles[i]
					a.profileCard(pal, p)
					// The menu is a sibling so it never activates the card.
					a.profileMenu(pal, p)
				})
			})
		})
	})
}

func (a *Profiles) profileSource(p model.Profile) string {
	source := a.Tr("本地文件")
	if a.Remote(p) {
		source = a.Tr("订阅")
	}
	if p.Encrypted() {
		source += " · AGE"
	}
	return source
}

func (a *Profiles) profileCard(pal *Palette, p model.Profile) {
	active := ui.NewMemo(func() bool { return a.Library().Active == p.ID })
	card := ui.Column().Style(s.Radius(24), s.MinWidth(0)).Key("profile-"+p.ID).Style(
		s.Grow(1), s.Padding(12, 16, 16, 16), s.Gap(10),
	).Role(ui.RoleRadio).Label(p.Name).Checked(active.Get).Focusable()
	card.MaterialFunc(func() ui.Material {
		surface := Surface{Fill: pal.Panel, Hover: pal.Panel.Mix(pal.Text, .04), Pressed: pal.RowSelected}
		if active.Get() {
			surface.Outline, surface.OutlinePx = pal.Text, 1
		}
		return surface
	})
	card.OnClick(func() { a.Select(p.ID) })
	source := a.profileSource(p)
	hint := source
	if p.UpdatedAt > 0 {
		at := time.UnixMilli(p.UpdatedAt)
		source += "  ·  " + at.Format("01/02 15:04")
		hint += " · " + a.Tr("更新时间") + " " + at.Format(time.DateTime)
	}
	card.Children(func() {
		ui.Row().Style(s.MinHeight(32), s.PaddingRight(36), s.Align(s.Center)).Children(func() {
			if a.Selecting != nil {
				ui.Show(func() bool { return a.Selecting() == p.ID }, func() {
					ui.Text(a.Tr("处理中")).Style(s.NoShrink(true), s.MarginRight(8), s.FontSize(12), s.TextColor(pal.Accent))
				})
			}
			ui.Show(active.Get, func() {
				ui.Text("✓").Style(s.NoShrink(true), s.MarginRight(6), s.FontSize(16), s.TextColor(pal.Accent))
			})
			ui.Text(p.Name).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(16)), s.FontWeight(650),
				s.TextColor(pal.Text), s.SingleLine(true), s.Ellipsis("…")).Tooltip(p.Name + " · " + hint)
		})
		a.profileSummary(pal, p, source)
	})
}

func (a *Profiles) profileSummary(pal *Palette, p model.Profile, source string) {
	if p.Total <= 0 {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(source).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(13)), s.TextColor(pal.TextMuted),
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
	valueColor, waveColor := pal.Text, pal.Accent
	if ratio >= .8 {
		valueColor, waveColor = pal.Attention, pal.Attention
	}
	left := a.Tr("剩余") + " " + number + " " + unit
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(5), s.Align(s.Baseline)).
			Tooltip(left).Children(func() {
			ui.Text(a.Tr("剩余")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.TextMuted), s.SingleLine(true))
			ui.Text(number).Style(s.FontSize(fontPx(22)), s.FontWeight(650), s.FontFeatures("tnum"),
				s.TextColor(valueColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			ui.Text(total).Style(s.MinWidth(0), s.FontSize(fontPx(13)), s.FontFeatures("tnum"),
				s.TextColor(pal.TextMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		})
		a.profileExpiry(pal, p.Expire)
	})
	profileWave(pal, waveColor, float32(ratio), left)
}

func (a *Profiles) profileExpiry(pal *Palette, expire int64) {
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
		now := a.Clock()
		if !now.Before(date) {
			return -1
		}
		return end - day(now)
	}, func(days int64) {
		color := pal.Text
		if days <= 10 {
			color = pal.Attention
		}
		var label string
		switch {
		case days < 0:
			label = a.Tr("已过期")
		case days == 0:
			label = a.Tr("今天到期")
		case days < 60:
			label = fmt.Sprintf(a.Tr("%d 天后到期"), days)
		case days < 365:
			label = fmt.Sprintf(a.Tr("%d 个月后到期"), days/30)
		default:
			label = fmt.Sprintf(a.Tr("%d 年后到期"), days/365)
		}
		ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(2)).Tooltip(date.Format(time.DateTime)).Children(func() {
			ui.Text(label).Style(s.FontSize(fontPx(12)), s.FontWeight(700), s.TextColor(color))
			ui.Text(date.Format(time.DateOnly)).Style(s.FontSize(fontPx(11)), s.FontFeatures("tnum"), s.TextColor(pal.TextMuted))
		})
	})
}

func profileWave(pal *Palette, color s.Color, ratio float32, left string) {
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
			p.Fill(ui.Rect{X: r.X + start, Y: center - stroke/2, W: r.W - start, H: stroke}, pal.Text.Alpha(.12), stroke/2)
		}
	})
}

func (a *Profiles) profileMenu(pal *Palette, p model.Profile) {
	trigger := roundButton(pal, "profile-more-"+p.ID, a.Tr("更多")).Style(
		s.Position(s.Absolute), s.Top(10), s.Right(10), s.ZIndex(1), s.Width(36), s.Height(36), s.Radius(12),
	).Children(func() { Symbol("ellipsis", 20) })
	open := ui.NewSignal(false)
	trigger.Style(s.When(open, s.Background(pal.RowSelected)))
	m := trigger.MenuBase(open)
	m.Popup(func(panel ui.Element) {
		panel.Scrollbars(false).Style(s.Width(max(168, fontPx(156))), s.Padding(5), s.Radius(13), s.Gap(2), s.Background(pal.Popover), s.Shadow(
			s.BoxShadow{Spread: 1, Color: pal.CardBorder, Inset: true}, s.BoxShadow{Y: 1, Blur: 3, Color: pal.CardShadow}, s.BoxShadow{Y: 8, Blur: 24, Color: pal.FloatShadow}))
		item := func(icon, title string) ui.Element {
			label := a.Tr(title)
			return m.Item().Label(label).Style(
				s.Height(max(34, fontPx(26))), s.NoShrink(true), s.Padding(0, 10, 0, 9), s.Gap(7), s.Align(s.Center), s.Justify(s.Start), s.Radius(8),
				s.Hover(s.Background(pal.RowHover)), s.Pressed(s.Background(pal.RowPressed)), s.TextColor(pal.Text), s.Focused(s.Background(pal.RowHover)), s.Disabled(s.TextColor(pal.TextFaint)),
			).Children(func() {
				Symbol(icon, 16)
				ui.Text(label).Style(s.FontSize(fontPx(13)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
		}

		if !p.Encrypted() && a.EditFile != nil {
			item("edit", "编辑文件").Disabled(a.EditLocked).OnClick(func() { a.EditFile(p) })
		}
		item("settings", "编辑配置").Disabled(a.EditLocked).OnClick(func() { a.Edit(p) })
		locked := func() bool { return a.Locked(p) }
		if a.Remote(p) {
			item("rotate", "更新").Disabled(locked).OnClick(func() { a.Update(p) })
		}
		workspaceRule(pal)
		item("delete", "删除").Style(s.TextColor(pal.Danger)).Disabled(locked).OnClick(func() { a.Delete(p) })
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6, EdgeMargin: 8})
}
