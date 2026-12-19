// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Launch binds the application lifecycle to the MyGo event loop.
func Launch() error {
	app := mygo.App
	app.SetName("YumeBox Desktop")
	if !app.RequestSingleInstanceLock() {
		return nil
	}
	root, err := storage.Directory()
	if err != nil {
		return err
	}
	db, err := storage.Open(root)
	if err != nil {
		return err
	}
	a, err := openWorkspace(db, assetsDir())
	if err != nil {
		db.Close()
		return err
	}
	defer a.close()
	var win *mygo.Window
	show := func() {
		if win != nil {
			win.Show()
			win.Focus()
		}
	}
	open := func(arg string) {
		if a.window == nil {
			return
		}
		a.window.Post(func() {
			if strings.Contains(arg, "://") {
				a.openLink(arg)
			} else if filepath.IsAbs(arg) {
				a.importPath(arg)
			}
		})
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
	app.WhenReady(func() {
		a.openAtLogin = mygo.App.OpenAtLogin()
		win = mygo.NewWindow(mygo.WindowOptions{Title: "YumeBox Desktop", StateKey: "dashboard", TitleBarStyle: mygo.TitleBarHiddenInset, TitleBarHeight: 42, Width: 1180, Height: 760, MinWidth: 650, MinHeight: 550, Content: ui.View(a.mountDashboard)})
		a.showWindow = show
		tray, err := mygo.NewTray(mygo.TrayOptions{Icon: iconPNG, ToolTip: "YumeBox Desktop", Menu: a.trayMenu()})
		off := mygo.Power.OnResume(func() {
			if a.window != nil {
				a.window.Post(a.resetWatch)
			}
		})
		win.OnClosed(off)
		if err != nil {
			log.Print(err)
		} else {
			a.tray = tray
			tray.OnClick(show)
			win.OnClose(func(e *mygo.CloseEvent) {
				if !e.Quitting && a.cfg.Peek().Tray && tray.Visible() {
					e.PreventDefault()
					win.Hide()
				}
			})
		}
		if len(os.Args) > 1 {
			open(os.Args[1])
		}
	})
	return app.Run()
}
