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
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"

	"github.com/egoist/mygo"
)

type trayState struct {
	data                      *proxy.Snapshot
	library                   *profile.Library
	language, network, status string
	runtime                   *job
	libraryJob                *job
	snapshot                  *job
	retrying, remote          bool
}

func (a *workspace) refreshTray() {
	if a.tray == nil {
		return
	}
	current := trayState{
		data: a.data.Peek(), library: a.library.Peek(), language: a.language(),
		network: a.activeNetwork(), status: a.status(),
		runtime: a.activeJob(runtimeTask), libraryJob: a.activeJob(libraryTask), snapshot: a.activeJob(snapshotTask),
		retrying: !a.restartAt.IsZero(), remote: a.remote.Peek(),
	}
	if current != a.trayState {
		a.trayState = current
		a.tray.SetMenu(a.trayMenu())
	}
}

func (a *workspace) trayMenu() *mygo.Menu {
	invoke := func(label string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) {
			a.update(fn)
		}}
	}
	show := func(page string) { a.showWindow(); a.navigate(page) }
	items := []*mygo.MenuItem{{Label: a.tr(a.status()), Disabled: true}, invoke(a.tr("打开主窗口"), a.showWindow)}
	if j := a.activeJob(runtimeTask); j != nil && j.scope&stopTask == 0 {
		items = append(items, invoke(a.tr("取消")+" · "+a.tr(j.title), func() { a.cancelJob(j) }))
	} else if retry := a.restartAt; !retry.IsZero() {
		items = append(items, invoke(a.tr("取消"), func() {
			if retry == a.restartAt {
				a.restartAt = time.Time{}
				a.restartAttempts = 0
			}
		}))
	}
	if a.remote.Peek() {
		disconnect := invoke(a.tr("断开远端"), a.detach)
		disconnect.Disabled = a.activeJob(runtimeChange) != nil
		items = append(items, disconnect)
	} else {
		active := a.activeNetwork()
		for _, control := range networkSwitches {
			item := invoke(a.tr(control.title), func() {
				if a.networkDisabled() || active != a.activeNetwork() {
					return
				}
				a.toggleNetwork(control.mode)
			})
			item.Checked = networkOn(active, control.mode)
			item.Disabled = a.networkDisabled()
			item.Type = mygo.MenuItemCheckbox
			items = append(items, item)
		}
		if active != "" {
			reload := invoke(a.tr("重载"), func() {
				if !a.remote.Peek() && active == a.activeNetwork() {
					a.start()
				}
			})
			reload.Disabled = a.activeJob(runtimeChange) != nil
			items = append(items, reload)
		}
		items = append(items, mygo.Separator())
		lib := a.library.Peek()
		var profiles []*mygo.MenuItem
		for _, p := range lib.Profiles {
			item := invoke(p.Name, func() { a.selectProfile(p.ID) })
			item.Disabled = a.activeJob(runtimeChange) != nil && a.activeJob(switchTask) == nil
			item.Checked = p.ID == lib.Active
			item.Type = mygo.MenuItemCheckbox
			profiles = append(profiles, item)
		}
		if len(profiles) > 0 {
			items = append(items, &mygo.MenuItem{Label: a.tr("配置"), Submenu: profiles})
		}
		if p, ok := lib.Current(); ok && p.Remote() {
			refresh := invoke(a.tr("更新")+" · "+p.Name, func() {
				if a.library.Peek() == lib && !a.remote.Peek() {
					a.updateProfile(p)
				}
			})
			refresh.Disabled = a.activeJob(libraryTask) != nil
			items = append(items, refresh)
		}
	}
	if snap := a.data.Peek(); snap != nil {
		var modes []*mygo.MenuItem
		for _, mode := range routingModes {
			item := invoke(a.tr(mode.key), func() {
				if a.data.Peek() == snap {
					a.mode(mode.id)
				}
			})
			item.Type = mygo.MenuItemCheckbox
			item.Disabled = a.activeJob(snapshotTask) != nil
			item.Checked = strings.EqualFold(snap.Mode, mode.id)
			modes = append(modes, item)
		}
		items = append(items, &mygo.MenuItem{Label: a.tr("代理"), Submenu: modes})
		var groups []*mygo.MenuItem
		for _, name := range snap.Groups {
			group := snap.Proxies[name]
			if !strings.EqualFold(group.Type, "Selector") || len(group.All) == 0 {
				continue
			}
			var nodes []*mygo.MenuItem
			for _, node := range group.All {
				item := invoke(string(node), func() {
					if a.data.Peek() == snap {
						a.switchNode(name, string(node))
					}
				})
				item.Disabled = a.activeJob(snapshotTask) != nil
				item.Checked = string(node) == group.Now
				item.Type = mygo.MenuItemCheckbox
				nodes = append(nodes, item)
			}
			groups = append(groups, &mygo.MenuItem{Label: name, Submenu: nodes})
		}
		if len(groups) > 0 {
			items = append(items, &mygo.MenuItem{Label: a.tr("代理组"), Submenu: groups})
		}
	}
	items = append(items, mygo.Separator(), invoke(a.tr("设置"), func() { show("设置") }), &mygo.MenuItem{Label: a.tr("完全退出"), Role: mygo.RoleQuit})
	return mygo.NewMenu(items)
}
