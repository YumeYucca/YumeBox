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

//go:build !js

package ui

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/appupdate"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
	"github.com/YumeYucca/YumeBox/desktop/resources"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Launch binds the application lifecycle to the MyGo event loop.
func Launch(openStore func() (ports.Store, error), build appupdate.Build) error {
	app := mygo.App
	app.SetName("YumeBox")
	if !app.RequestSingleInstanceLock() {
		return nil
	}
	db, err := openStore()
	if err != nil {
		return err
	}
	a, err := openWorkspace(db, assetsDir())
	if err != nil {
		db.Close()
		return err
	}
	defer a.close()
	a.versionLabel = build.Label()
	if err := ui.RegisterFont(resources.OPPOSans, model.DefaultFont); err != nil {
		log.Printf("register %s: %v", model.DefaultFont, err)
	}
	configureRemoteIcons()
	a.themeSource(a.cfg.Peek().Theme)
	var openMain func() *mygo.Window
	ready := false
	var pendingOpen []string
	show := func() {
		if !ready {
			return
		}
		w := a.win.Load()
		if w == nil || w.IsDestroyed() {
			w = openMain()
		}
		if w.IsMinimized() {
			w.Restore()
		}
		w.Show()
		w.Focus()
	}
	open := func(arg string) {
		if !ready {
			pendingOpen = append(pendingOpen, arg)
			return
		}
		show()
		w := a.win.Load()
		if w == nil {
			return
		}
		w.Update(func() {
			if strings.Contains(arg, "://") {
				a.openLink(arg)
			} else if filepath.IsAbs(arg) {
				a.importPath(arg)
			}
		})
	}
	openMain = func() *mygo.Window {
		w := mygo.NewWindow(framed(mygo.WindowOptions{
			Title: "YumeBox", StateKey: "dashboard",
			Width: 888, Height: 560, MinWidth: 650, MinHeight: 550,
			Content: ui.View(a.dashboardView),
		}))
		a.win.Store(w)
		return w
	}
	app.OnSecondInstance(func(args []string, dir string) {
		show()
		if len(args) > 1 {
			open(args[1])
		}
	})
	app.OnActivate(func(bool) { show() })
	app.OnOpenURL(open)
	app.OnOpenFile(open)
	app.OnWindowAllClosed(func() {
		if !a.cfg.Peek().Tray || a.tray == nil {
			app.Quit()
		}
	})
	app.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	app.WhenReady(func() {
		cfg := a.cfg.Peek()
		login := app.OpenAtLogin()
		a.settingsSvc.ObserveLogin(login)
		if cfg.OpenAtLogin != login {
			cfg.OpenAtLogin = login
			a.cfg.Set(cfg)
			a.scheduleSettingsSave()
		}
		followWindowButtons(a.invalidate)
		ready = true
		a.startUpdates(build)
		a.showWindow = show
		opts := mygo.TrayOptions{ID: "yumebox", Icon: iconPNG, ToolTip: "YumeBox", Menu: a.trayMenu()}
		if runtime.GOOS == "darwin" {
			opts.Icon = resources.MacTrayIcon
			opts.IconIsTemplate = true
		}
		tray, err := mygo.NewTray(opts)
		if err != nil {
			log.Print(err)
		} else {
			a.tray = tray
			tray.OnClick(show)
		}
		silent := a.cfg.Peek().SilentStart && a.tray != nil && len(pendingOpen) == 0 && len(os.Args) <= 1
		if !silent {
			show()
		}
		mygo.Theme.OnUpdated(a.applySettingsMaterial)
		a.ticks()
		a.startup()
		for _, arg := range pendingOpen {
			open(arg)
		}
		pendingOpen = nil
		if len(os.Args) > 1 {
			open(os.Args[1])
		}
	})
	return app.Run()
}
