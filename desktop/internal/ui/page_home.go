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
	"context"

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"

	"github.com/egoist/mygo/ui"
)

var networkSwitches = [...]struct{ mode, title string }{
	{model.System, "系统代理"},
	{model.Tun, "虚拟网卡"},
}

func networkOn(active, option string) bool {
	return option == model.System && model.UsesSystemProxy(active) || option == model.Tun && model.UsesTun(active)
}

func (a *workspace) networkLabel(mode string) string {
	if mode == model.SystemTun {
		return a.tr("系统代理") + " + TUN"
	}
	return a.tr(mode)
}

// A saved preference can differ from the running mode after a failed switch.
func (a *workspace) activeNetwork() string {
	st := a.local.Peek()
	if a.remote.Peek() || st.Phase != engine.Running {
		return ""
	}
	return st.Mode
}

func (a *workspace) networkDisabled() bool {
	return a.activeJob(runtimeChange) != nil || a.remote.Peek()
}

func (a *workspace) networkSwitch(mode, label string) {
	selected := NewSignal(networkOn(a.activeNetwork(), mode))
	sw := a.switchSignal("network-"+mode, selected, label, func(bool) {
		// SwitchBase toggles first. Wait for the kernel to confirm the new mode.
		selected.Set(networkOn(a.activeNetwork(), mode))
		a.toggleNetwork(mode)
	})
	ui.Watch(func() bool {
		st := a.local.Get()
		return !a.remote.Get() && st.Phase == engine.Running && networkOn(st.Mode, mode)
	}, func(on, _ bool) {
		selected.Set(on)
		sw.Repaint()
	})
	sw.Disabled(func() bool {
		return a.running(runtimeChange) || a.remote.Get()
	})
	sw.Tooltip(func() string {
		if a.remote.Get() {
			return a.tr("外部控制器")
		}
		return ""
	})
}

func (a *workspace) toggleNetwork(mode string) {
	if a.networkDisabled() {
		return
	}
	if _, ok := a.library.Peek().Current(); !ok {
		a.after(0, func() {
			a.showWindow()
			a.showProfileImport()
		})
		return
	}
	active := a.activeNetwork()
	system, tun := model.UsesSystemProxy(active), model.UsesTun(active)
	if mode == model.System {
		system = !system
	} else {
		tun = !tun
	}
	a.changeNetwork(model.NetworkMode(system, tun))
}

func (a *workspace) changeNetwork(mode string) {
	active := a.activeNetwork()
	if mode == active || a.remote.Peek() {
		return
	}
	a.restartAttempts = 0
	if active != "" && model.UsesTun(active) == model.UsesTun(mode) {
		// The desktop can change the system proxy without replacing the kernel.
		options := a.cfg.Peek().Proxy
		scope := runtimeTask
		if mode == model.CoreOnly {
			scope |= stopTask
		}
		a.run(scope, "系统代理", func(ctx context.Context) (completion, error) {
			state, err := a.core.SetSystemProxy(ctx, model.UsesSystemProxy(mode), options)
			if err != nil {
				if state.Phase == engine.Running && state.Mode != active {
					_ = a.settingsSvc.SaveNetwork(state.Mode)
					return func() {
						a.local.Set(state)
						a.setNetworkMode(state.Mode)
					}, err
				}
				return nil, err
			}
			err = a.settingsSvc.SaveNetwork(state.Mode)
			return func() {
				a.local.Set(state)
				if err == nil {
					a.setNetworkMode(state.Mode)
				}
			}, err
		})
		return
	}
	a.launchNetwork(mode, model.UsesTun(active) != model.UsesTun(mode))
}
