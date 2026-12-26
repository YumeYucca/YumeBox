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
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const compactNetworkWidth = float32(4 + len(networkSwitches)*toolbarH)

func (a *workspace) homeToolbar(pal *palette, layout ui.Reader[dashboardLayout]) {
	var switches [len(networkSwitches)]navigationItem
	font := s.Of(s.FontSize(fontPx(12.5)), s.FontWeight(500), s.SingleLine(true))
	fullWidth := float32(4)
	for i, item := range networkSwitches {
		switches[i] = navigationItem{a.tr(item.title), "globe"}
		if item.mode == model.Tun {
			switches[i] = navigationItem{"TUN", "shield"}
		}
		fullWidth += 2*10 + 16 + 5 + ui.Current().ShapeText(switches[i].title, font, 0).Width + 2
	}
	external := ui.NewMemo(func() bool { return a.remote.Get() || a.running(remoteTask) })
	available := func() float32 {
		d := layout.Get()
		return d.tools - d.tab - toolbarGap
	}
	compact := ui.NewMemo(func() bool {
		return available() < miniTabsWidth(len(routingModes))+toolbarGap+fullWidth
	})

	ui.Spacer()
	ui.Row().Key("home-controls").Style(s.NoShrink(true), s.Height(toolbarH), s.Gap(toolbarGap), s.Align(s.Center)).Children(func() {
		a.routingControl(pal, func() float32 {
			if external.Get() {
				return layout.Get().tools
			}
			if compact.Get() {
				return available() - compactNetworkWidth - toolbarGap
			}
			return available() - fullWidth - toolbarGap
		})
		ui.Show(func() bool { return !external.Get() }, func() {
			ui.Show(func() bool {
				_, ok := a.library.Get().Current()
				return ok
			}, func() {
				ui.DynamicOn(compact.Get, func(small bool) { a.networkControls(pal, switches, font, small) })
			})
			a.powerButton(pal, layout, true)
		})
	})
}

func (a *workspace) networkControls(pal *palette, switches [len(networkSwitches)]navigationItem, font s.Attr, compact bool) {
	ui.Row().Key("network-switches").Role(ui.RoleGroup).Label(a.tr("出站网络")).Style(
		s.Height(toolbarH), s.Padding(2), s.Radius(toolbarH/2), s.NoShrink(true), s.Align(s.Center), s.Background(pal.track),
	).Children(func() {
		for i, item := range networkSwitches {
			part := switches[i]
			on := func() bool {
				st := a.local.Get()
				return st.Phase == engine.Running && networkOn(st.Mode, item.mode)
			}
			btn := ui.ButtonBase().Key("quick-network-"+item.mode).Role(ui.RoleToggleButton).Checked(on).
				Label(part.title).Tooltip(part.title).Style(
				s.Height(toolbarH-4), s.Radius((toolbarH-4)/2), s.Gap(5), s.TextColor(pal.text),
				s.Hover(s.Background(pal.trackHover)), s.Pressed(s.Background(pal.trackPressed)),
				ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
			)
			if compact {
				btn.Style(s.Width(toolbarH))
			} else {
				btn.Style(s.Padding(0, 10))
			}
			btn.Children(func() {
				symbol(part.icon, 16).Style(
					s.TextColor(pal.toolIcon), s.When(on, s.TextColor(pal.toolActive)),
					ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
				)
				if !compact {
					ui.Text(part.title).Style(font)
				}
			})
			btn.Disabled(a.blocked(runtimeChange)).OnClick(func() { a.toggleNetwork(item.mode) })
		}
	})
}

func (a *workspace) powerButton(pal *palette, layout ui.Reader[dashboardLayout], showStart bool) {
	configured := ui.NewMemo(func() bool {
		_, ok := a.library.Get().Current()
		return ok
	})
	type action struct {
		title string
		icon  *ui.SVG
		tone  s.Color
		scope taskScope
		run   func()
	}
	start := &action{a.tr("启动代理"), symbols["power"], pal.toolActive, runtimeChange, func() {
		a.changeNetwork(a.connectMode())
	}}
	stop := &action{a.tr("停止代理"), symbols["square"], pal.danger, stopTask, a.stop}
	current := ui.NewMemo(func() *action {
		if local := a.local.Get(); local.Phase == engine.Running && local.Mode != model.CoreOnly {
			return stop
		}
		return start
	})
	ui.Dynamic(func() {
		if !configured.Get() {
			a.importButton(pal, layout)
			return
		}
		if !showStart && current.Get() == start {
			return
		}
		title := func() string { return current.Get().title }
		disabled := func() bool { return a.running(current.Get().scope) }
		headerPill(layout).Key("home-network").Label(title).Tooltip(func() string {
			mode := a.local.Get().Mode
			if current.Get() == start {
				mode = a.connectMode()
			}
			return title() + " · " + a.networkLabel(mode)
		}).Style(pal.toolButton(), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion})).
			Disabled(disabled).
			OnClick(func() { current.Peek().run() }).Children(func() {
			move := ui.Animate(&ui.Transition{Position: true, Animation: dashboard.HomeMotion})
			ui.Icon(func() *ui.SVG { return current.Get().icon }).ContentTransition(dashboard.HomeContent).
				Style(s.Width(16), s.Height(16), s.NoShrink(true), move,
					s.TextColor(func() s.Color {
						if disabled() {
							return pal.textFaint
						}
						return current.Get().tone
					}))
			ui.Text(title).ContentTransition(dashboard.HomeContent).Style(pageTabFont(), s.MinWidth(0), s.Ellipsis("…"), move)
		})
	})
}
