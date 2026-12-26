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
	var items [len(networkSwitches)]dashboard.NetworkSwitch
	for i, item := range networkSwitches {
		items[i] = dashboard.NetworkSwitch{ID: item.mode, Title: switches[i].title, Icon: switches[i].icon,
			On:     func() bool { st := a.local.Get(); return st.Phase == engine.Running && networkOn(st.Mode, item.mode) },
			Toggle: func() { a.toggleNetwork(item.mode) }}
	}
	dashboard.NetworkControls(dashboard.Colors(pal.dark), a.tr("出站网络"), items[:], font, compact, a.blocked(runtimeChange))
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
		hint := func() string {
			mode := a.local.Get().Mode
			if current.Get() == start {
				mode = a.connectMode()
			}
			return title() + " · " + a.networkLabel(mode)
		}
		dashboard.PowerButton(dashboard.Colors(pal.dark), func() float32 { return layout.Get().tab }, title, hint,
			func() *ui.SVG { return current.Get().icon }, func() s.Color { return current.Get().tone }, disabled, func() { current.Peek().run() })
	})
}
