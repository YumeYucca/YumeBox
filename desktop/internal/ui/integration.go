// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/proxy"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

	"github.com/egoist/mygo"
)

// External pages get a new in-memory session, no bridge and no privileges.
func (a *workspace) openPanel(title, address string) {
	mygo.NewWindow(mygo.WindowOptions{Title: "YumeBox · " + title, Width: 1060, Height: 720, URL: address, Page: mygo.PageOptions{Untrusted: true, DevTools: mygo.DevToolsDisabled, Session: mygo.NewEphemeralSession()}})
}

func (a *workspace) externalPage(address string) {
	if err := mygo.Shell.OpenExternal(address); err != nil {
		a.problem.Set(err.Error())
	}
}

type trayState struct {
	data                                     *proxy.Snapshot
	library                                  *profile.Library
	label, language, network, status, kernel string
}

func (a *workspace) refreshTray() {
	if a.tray == nil {
		return
	}
	current := trayState{a.data.Peek(), a.library.Peek(), a.launchLabel(), a.language(), a.cfg.Peek().Network, a.status(), a.cfg.Peek().Kernel}
	if current != a.trayState {
		a.trayState = current
		a.tray.SetMenu(a.trayMenu())
	}
}

func (a *workspace) trayMenu() *mygo.Menu {
	invoke := func(label string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.window != nil {
				a.window.Post(fn)
			}
		}}
	}
	show := func(page string) { a.showWindow(); a.navigate(page) }
	items := []*mygo.MenuItem{{Label: a.tr(a.status()), Disabled: true}, invoke(a.tr("打开主窗口"), a.showWindow), invoke(a.tr(a.launchLabel()), func() {
		if a.launchLabel() == "导入配置" {
			a.showWindow()
		}
		a.toggle()
	})}
	state := a.local.Peek()
	if !a.remote.Peek() {
		modes := []string{platform.System, platform.CoreOnly}
		if a.tunAvailable(a.cfg.Peek().Kernel) {
			modes = append(modes, platform.Tun)
		}
		var networks []*mygo.MenuItem
		for _, mode := range modes {
			item := invoke(a.tr(mode), func() { a.setTrayNetwork(mode) })
			item.Checked = mode == a.cfg.Peek().Network
			item.Type = mygo.MenuItemCheckbox
			networks = append(networks, item)
		}
		items = append(items, &mygo.MenuItem{Label: a.tr("运行模式"), Submenu: networks})
		if state.Phase == engine.Running && !state.Preview {
			items = append(items, invoke(a.tr("重载"), func() { a.start(false) }))
		}
		lib := a.library.Peek()
		var profiles []*mygo.MenuItem
		for _, p := range lib.Profiles {
			item := invoke(p.Name, func() {
				if a.library.Peek() != lib || a.remote.Peek() || a.busy.Peek() {
					return
				}
				next := *lib
				next.Active = p.ID
				a.changeLibrary(next, nil, "")
			})
			item.Checked = p.ID == lib.Active
			item.Type = mygo.MenuItemCheckbox
			profiles = append(profiles, item)
		}
		if len(profiles) > 0 {
			items = append(items, &mygo.MenuItem{Label: a.tr("配置"), Submenu: profiles})
		}
		if p, ok := lib.Current(); ok && p.Remote() {
			items = append(items, invoke(a.tr("更新")+" · "+p.Name, func() {
				if a.library.Peek() == lib && !a.remote.Peek() {
					a.update(p)
				}
			}))
		}
	}
	if snap := a.data.Peek(); snap != nil && !state.Preview {
		if state.AccessMode == "" {
			var modes []*mygo.MenuItem
			for _, mode := range []struct{ id, key string }{{"rule", "规则"}, {"global", "全局"}, {"direct", "直连"}} {
				item := invoke(a.tr(mode.key), func() {
					if a.data.Peek() == snap {
						a.mode(mode.id)
					}
				})
				item.Type = mygo.MenuItemCheckbox
				item.Checked = strings.EqualFold(snap.Mode, mode.id)
				modes = append(modes, item)
			}
			items = append(items, &mygo.MenuItem{Label: a.tr("代理"), Submenu: modes})
		}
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

func (a *workspace) setTrayNetwork(mode string) {
	if a.remote.Peek() || a.busy.Peek() {
		return
	}
	cfg := a.preferences()
	if cfg.Network == mode {
		return
	}
	cfg.Network = mode
	if err := a.db.Save("settings", cfg); err != nil {
		a.problem.Set(err.Error())
		return
	}
	a.cfg.Set(cfg)
	if a.local.Peek().Phase == engine.Running && !a.local.Peek().Preview {
		a.start(false)
	}
}
