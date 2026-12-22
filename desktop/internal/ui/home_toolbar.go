// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/profile"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) homeToolbar(pal *palette, width func() float32) {
	ui.Spacer()
	ui.Row().Key("home-controls").Style(s.NoShrink(true), s.Height(toolbarH), s.MarginLeft(toolbarGap), s.Gap(toolbarGap), s.Align(s.Center)).Children(func() {
		a.routingControl(pal, func() float32 {
			room := width() - pauseWidth - toolbarGap
			if !a.remote.Get() {
				room -= float32(len(networkSwitches)*(toolbarH+toolbarGap) + 1 + toolbarGap)
			}
			return room
		})
		ui.Dynamic(func() {
			if !a.remote.Get() {
				ui.Box().Style(s.Width(1), s.Height(18), s.Background(pal.divider))
				for i, item := range networkSwitches {
					icon := [...]string{"globe", "shield"}[i]
					btn := toolbarAction(pal, "quick-network-"+item.mode, icon, a.tr(item.title))
					if a.local.Get().Phase == engine.Running && a.activeNetwork() == item.mode {
						btn.Style(s.Background(pal.success.Alpha(.12)), s.TextColor(pal.success))
					}
					btn.Disabled(a.busy.Get() || a.networkDisabled(item.mode)).OnClick(func() { a.toggleNetwork(item.mode) })
				}
			}
			a.powerButton(pal)
		})
	})
}

func (a *workspace) powerButton(pal *palette) {
	button := func(key, icon, title string) ui.Element {
		return toolbarAction(pal, key, icon, title).Style(
			s.Width(pauseWidth), s.Background(pal.text), s.TextColor(pal.card),
			s.Hover(s.Background(pal.text.Mix(pal.card, .10)), s.TextColor(pal.card)),
			s.Pressed(s.Background(pal.text.Mix(pal.card, .18))),
		)
	}
	if a.remote.Get() {
		button("home-remote", "link", a.tr("断开远端")).Disabled(a.busy).OnClick(a.detach)
		return
	}
	st := a.local.Get()
	mode, icon, title := a.cfg.Get().Network, "play-filled", a.tr("启动代理")
	if st.Phase == engine.Running {
		mode, icon, title = st.Mode, "square-filled", a.tr("停止代理")
	} else if _, ok := a.library.Get().Current(); !ok {
		button("home-add", "plus", a.tr("添加配置")).Disabled(a.busy).OnClick(func() { a.edit(profile.New("")) })
		return
	}
	button("home-network", icon, title).Tooltip(title + " · " + a.tr(mode)).
		Disabled(a.busy.Get() || a.networkDisabled(mode)).OnClick(func() { a.toggleNetwork(mode) })
}
