// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
)

// scheduleSettingsSave writes the settings as they are a moment after the
// last interaction, coalescing rapid changes into one write.
func (a *workspace) scheduleSettingsSave() {
	a.settings.saveGen++
	gen := a.settings.saveGen
	a.after(200*time.Millisecond, func() {
		if a.settings.saveGen != gen || a.background.Err() != nil {
			return
		}
		version := a.settingsVersion
		next := a.preferences()
		currentLogin := a.openAtLogin
		if a.settings.loginPending {
			currentLogin = a.settings.loginBefore
		}
		openAtLogin := a.openAtLogin
		restart := a.settings.networkRestart
		a.settings.networkRestart = false
		a.workers.Add(1)
		go func() {
			defer a.workers.Done()
			err := a.settingsSvc.Save(a.background, version, next, currentLogin, openAtLogin)
			a.update(func() {
				if version != a.settingsVersion {
					return
				}
				if err != nil {
					if currentLogin != openAtLogin && a.openAtLogin == openAtLogin {
						a.openAtLogin = currentLogin
						if a.settings.network != nil {
							a.settings.network.login = currentLogin
						}
					}
					a.settings.loginPending = false
					a.problem.Set(err.Error())
					if a.setWin != nil {
						a.settings.toast.Set(err.Error())
					}
					return
				}
				if currentLogin != openAtLogin && a.openAtLogin == openAtLogin {
					a.settings.loginPending = false
				}
				if restart && a.local.Peek().Phase == engine.Running && !a.conflict(runtimeChange) {
					a.start()
					a.notice.Set("网络设置已应用，正在重启内核")
				}
			})
		}()
	})
}
