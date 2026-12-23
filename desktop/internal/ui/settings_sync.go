// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) watchDisplaySettings() {
	for _, option := range []*Signal[string]{a.order, a.layout, a.logsLevel, a.logsFilter} {
		watchPreference(option, a.scheduleSettingsSave)
	}
	for _, tab := range []*Signal[int]{a.ruleKind, a.connKind, a.logsSource} {
		watchPreference(tab, a.scheduleSettingsSave)
	}
	watchPreference(a.hideExit, a.scheduleSettingsSave)
	watchPreference(a.connOrder, a.scheduleSettingsSave)
}

func watchPreference[T comparable](value *Signal[T], save func()) {
	initial := true
	ui.Watch(value.Get, func(_, _ T) {
		if !initial {
			save()
		}
		initial = false
	})
}

func (a *workspace) scheduleSettingsSave() {
	a.settings.saveGen++
	gen := a.settings.saveGen
	a.after(200*time.Millisecond, func() {
		if a.settings.saveGen != gen || a.background.Err() != nil {
			return
		}
		next := a.preferences()
		a.workers.Go(func() {
			err := a.settingsSvc.Save(a.background, gen, next)
			a.update(func() {
				if gen != a.settings.saveGen || a.background.Err() != nil {
					return
				}
				if err != nil {
					cfg := a.cfg.Peek()
					cfg.OpenAtLogin = mygo.App.OpenAtLogin()
					a.cfg.Set(cfg)
					if d := a.settings.network; d != nil && d.login != cfg.OpenAtLogin {
						d.login = cfg.OpenAtLogin
						a.invalidate()
					}
					a.problem.Set(err.Error())
					if a.setWin != nil {
						a.settings.toast.Set(err.Error())
					}
					return
				}
				a.settings.savedGen = gen
				a.applyPendingNetwork()
			})
		})
	})
}

// A profile switch or service installation can outlast the debounce interval.
// Leave the request queued until the runtime is available again.
func (a *workspace) applyPendingNetwork() {
	if !a.settings.networkRestart && !a.settings.proxyPending && !a.settings.tunnelPending {
		return
	}
	if a.settings.savedGen != a.settings.saveGen || a.activeJob(runtimeChange) != nil {
		return
	}
	restart := a.settings.networkRestart || (a.settings.tunnelPending && model.UsesTun(a.activeNetwork()))
	proxy := a.settings.proxyPending
	a.settings.networkRestart, a.settings.proxyPending, a.settings.tunnelPending = false, false, false
	if a.remote.Peek() || a.local.Peek().Phase != engine.Running {
		return
	}
	if restart {
		a.start()
		a.notice.Set("网络设置已应用，正在重启内核")
	} else if proxy && model.UsesSystemProxy(a.local.Peek().Mode) {
		options := a.cfg.Peek().Proxy
		a.run(runtimeTask, "系统代理", func(ctx context.Context) (completion, error) {
			state, err := a.core.SetSystemProxy(ctx, true, options)
			return func() { a.local.Set(state) }, err
		})
	}
}
