// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
)

var networkSwitches = [...]struct{ mode, title string }{
	{model.System, "系统代理"},
	{model.Tun, "虚拟网卡"},
}

// A saved preference can differ from the running mode after a failed switch.
func (a *workspace) activeNetwork() string {
	st := a.local.Peek()
	if a.remote.Peek() || st.Phase != engine.Running {
		return ""
	}
	return st.Mode
}

func (a *workspace) networkDisabled(mode string) bool {
	return a.busy.Peek() || a.remote.Peek() ||
		mode == model.Tun && a.activeNetwork() != mode && !a.tunAvailable(a.cfg.Peek().Kernel)
}

func (a *workspace) networkSwitch(mode, label string) {
	on := a.activeNetwork() == mode
	disabled := a.networkDisabled(mode)
	sw := a.switchControl("network-"+mode, on, label, func(bool) {
		a.toggleNetwork(mode)
	})
	if disabled {
		sw = sw.Disabled(true)
	}
	if a.remote.Get() {
		sw.Tooltip(a.tr("外部控制器"))
	} else if mode == model.Tun && !on && !a.tunAvailable(a.cfg.Get().Kernel) {
		sw.Tooltip(a.tr("当前内核不支持 TUN"))
	}
}

func (a *workspace) toggleNetwork(mode string) {
	if a.networkDisabled(mode) {
		return
	}
	if a.activeNetwork() == mode {
		a.stop()
		return
	}
	if _, ok := a.library.Peek().Current(); !ok {
		a.after(0, func() {
			a.showWindow()
			a.edit(profile.New(""))
			// No launch will publish a new state to reset the settings switch.
			a.invalidate()
		})
		return
	}
	a.restartAttempts = 0
	a.launchNetwork(mode)
}
