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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type NetworkSwitch struct {
	ID, Title, Icon string
	On              func() bool
	Toggle          func()
}

func NetworkControls(pal *Palette, label string, items []NetworkSwitch, font s.Attr, compact bool, disabled func() bool) {
	ui.Row().Key("network-switches").Role(ui.RoleGroup).Label(label).Style(
		s.Height(toolbarH), s.Padding(2), s.Radius(toolbarH/2), s.NoShrink(true), s.Align(s.Center), s.Background(pal.Track),
	).Children(func() {
		for _, part := range items {
			on := part.On
			btn := ui.ButtonBase().Key("quick-network-"+part.ID).Role(ui.RoleToggleButton).Checked(on).
				Label(part.Title).Tooltip(part.Title).Style(
				s.Height(toolbarH-4), s.Radius((toolbarH-4)/2), s.Gap(5), s.TextColor(pal.Text),
				s.Hover(s.Background(pal.TrackHover)), s.Pressed(s.Background(pal.TrackPressed)),
				ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
			)
			if compact {
				btn.Style(s.Width(toolbarH))
			} else {
				btn.Style(s.Padding(0, 10))
			}
			btn.Children(func() {
				Symbol(part.Icon, 16).Style(
					s.TextColor(pal.ToolIcon), s.When(on, s.TextColor(pal.ToolActive)),
					ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
				)
				if !compact {
					ui.Text(part.Title).Style(font)
				}
			})
			btn.Disabled(disabled).OnClick(part.Toggle)
		}
	})
}

func PowerButton(pal *Palette, width func() float32, title, hint func() string, icon func() *ui.SVG, tone func() s.Color, disabled func() bool, run func()) {
	ui.ButtonBase().Style(s.Width(width), s.Height(toolbarH), s.Radius(toolbarH/2), s.Gap(5), s.Padding(0, 8)).Key("home-network").Label(title).Tooltip(hint).Style(pal.toolButton(), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion})).
		Disabled(disabled).
		OnClick(run).Children(func() {
		move := ui.Animate(&ui.Transition{Position: true, Animation: HomeMotion})
		ui.Icon(func() *ui.SVG { return icon() }).ContentTransition(HomeContent).
			Style(s.Width(16), s.Height(16), s.NoShrink(true), move,
				s.TextColor(func() s.Color {
					if disabled() {
						return pal.TextFaint
					}
					return tone()
				}))
		ui.Text(title).ContentTransition(HomeContent).Style(PageTabFont(), s.MinWidth(0), s.Ellipsis("…"), move)
	})
}

func groupTitle(pal *Palette, title string) {
	ui.Row().Style(s.Gap(10), s.Padding(0, 4), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(s.FontSize(fontPx(12)), s.FontWeight(600), s.TextColor(pal.TextMuted), s.SingleLine(true))
		ui.Box().Style(s.Height(1), s.Grow(1), s.Background(pal.Divider))
	})
}

func SettingsGroup(pal *Palette, title, note string, fn func()) {
	SettingsGroupWithInset(pal, title, note, func() float32 { return 20 }, fn)
}

func SettingsGroupWithInset(pal *Palette, title, note string, inset func() float32, fn func()) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		if title != "" {
			groupTitle(pal, title)
		}
		if fn != nil {
			ui.Column().Style(s.Radius(12), s.Padding(func() s.Edges {
				x := inset()
				return s.Pad(4, x, 4, x)
			})).Material(Surface{Fill: pal.Panel}).Children(fn)
		}
		if note != "" {
			ui.Text(note).Style(s.FontSize(fontPx(12)), s.TextColor(pal.TextFaint), s.LineHeight(1.4), s.Padding(0, 4))
		}
	})
}

func SettingRow(pal *Palette, divider bool, label, detail string, control func()) {
	if divider {
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(pal.Divider))
	}
	ui.Row().Key("row-"+label).Style(s.Padding(11, 0), s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(fontPx(82)), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(label).Style(s.FontSize(fontPx(13.5)), s.TextColor(pal.Text))
			if detail != "" {
				ui.Text(detail).Style(s.FontSize(fontPx(12)), s.TextColor(pal.TextMuted), s.LineHeight(1.35))
			}
		})
		if control != nil {
			ui.Row().Style(s.MaxWidth(s.Fill), s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(control)
		}
	})
}
