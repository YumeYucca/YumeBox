// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"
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
			if a.remote.Get() {
				return available()
			}
			if compact.Get() {
				return available() - compactNetworkWidth - toolbarGap
			}
			return available() - fullWidth - toolbarGap
		})
		ui.Dynamic(func() {
			if a.remote.Get() {
				return
			}
			// The standby core cannot enable either network mode without a profile.
			if _, ok := a.library.Get().Current(); !ok && a.local.Get().Phase == engine.Running {
				toolbarAction(pal, "standby-stop", "square-filled", a.tr("停止代理")).
					Disabled(a.blocked(stopTask)).OnClick(a.stop)
				return
			}
			a.networkControls(pal, switches, font, compact.Get())
		})
		ui.Dynamic(func() { a.powerButton(pal, layout, true) })
	})
}

func (a *workspace) networkControls(pal *palette, switches [len(networkSwitches)]navigationItem, font s.Attr, compact bool) {
	ui.Row().Key("network-switches").Role(ui.RoleGroup).Label(a.tr("出站网络")).Style(
		s.Height(toolbarH), s.Padding(2), s.Radius(toolbarH/2), s.NoShrink(true), s.Align(s.Center), s.Background(pal.chip),
	).Children(func() {
		for i, item := range networkSwitches {
			part := switches[i]
			on := func() bool {
				st := a.local.Get()
				return st.Phase == engine.Running && networkOn(st.Mode, item.mode)
			}
			hint := func() string {
				if item.mode == model.Tun && !on() && !a.tunAvailable(a.cfg.Get().Kernel) {
					return a.tr("当前内核不支持 TUN")
				}
				return a.tr(item.title)
			}
			btn := ui.ButtonBase().Key("quick-network-"+item.mode).Role(ui.RoleToggleButton).Checked(on).
				Label(part.title).Tooltip(hint).Style(
				s.Height(toolbarH-4), s.Radius((toolbarH-4)/2), s.Gap(5), s.TextColor(pal.text),
				s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.rowSelected)),
				ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
			)
			if compact {
				btn.Style(s.Width(toolbarH))
			} else {
				btn.Style(s.Padding(0, 10))
			}
			btn.Children(func() {
				symbol(part.icon, 16).Style(s.TextColor(func() s.Color {
					if on() {
						return pal.success
					}
					return pal.textMuted
				}), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}))
				if !compact {
					ui.Text(part.title).Style(font)
				}
			})
			btn.Disabled(func() bool {
				return a.running(runtimeChange) || item.mode == model.Tun && !on() && !a.tunAvailable(a.cfg.Get().Kernel)
			}).OnClick(func() { a.toggleNetwork(item.mode) })
		}
	})
}

func (a *workspace) powerButton(pal *palette, layout ui.Reader[dashboardLayout], showStart bool) {
	if a.remote.Get() {
		headerAction(pal, layout, "home-remote", "link", a.tr("断开远端")).Disabled(a.blocked(runtimeChange)).OnClick(a.detach)
		return
	}
	st := a.local.Get()
	mode, icon, title := a.cfg.Get().Network, "play-filled", a.tr("启动代理")
	if _, ok := a.library.Get().Current(); !ok {
		a.importButton(pal, layout)
		return
	}
	if st.Phase == engine.Running {
		mode, icon, title = st.Mode, "square-filled", a.tr("停止代理")
	} else if !showStart {
		return
	}
	power := headerAction(pal, layout, "home-network", icon, title).Tooltip(title + " · " + a.networkLabel(mode))
	if st.Phase == engine.Running {
		power.Disabled(a.blocked(stopTask)).OnClick(a.stop)
	} else {
		power.Disabled(func() bool { return a.running(runtimeChange) || a.networkDisabled(mode) }).OnClick(a.start)
	}
}
