// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/YumeYucca/YumeBox/internal/infra/store"

	"github.com/egoist/mygo"
)

// Launch binds the application lifecycle to the MyGo event loop.
func Launch() error {
	app := mygo.App
	app.SetName("YumeBox")
	if !app.RequestSingleInstanceLock() {
		return nil
	}
	root, err := store.Directory()
	if err != nil {
		return err
	}
	db, err := store.Open(root)
	if err != nil {
		db.Close()
		return err
	}
	a, err := openWorkspace(db, assetsDir())
	if err != nil {
		db.Close()
		return err
	}
	// Stop the core and close storage on every exit path, including mygo's
	// forced stop and OS session end, not only after Run returns.
	var closeOnce sync.Once
	closeWorkspace := func() { closeOnce.Do(a.close) }
	app.OnQuit(closeWorkspace)
	defer closeWorkspace()
	a.themeSource(a.cfg.Peek().Theme)
	var openMain func()
	show := func() {
		if a.win == nil || a.win.IsDestroyed() {
			openMain()
		}
		a.win.Show()
		a.win.Focus()
	}
	open := func(arg string) {
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if strings.Contains(arg, "://") {
				a.openLink(arg)
			} else if filepath.IsAbs(arg) {
				a.importPath(arg)
			}
		})
	}
	openMain = func() {
		work := mygo.Screen.PrimaryDisplay().WorkArea
		width, height := 1000, 680
		if work.Width > 0 {
			width = min(width, work.Width*9/10)
		}
		if work.Height > 0 {
			height = min(height, work.Height*9/10)
		}
		a.win = mygo.NewWindow(framed(mygo.WindowOptions{
			Title: "YumeBox", StateKey: "dashboard-v4",
			Width: width, Height: height, MinWidth: min(900, width), MinHeight: min(580, height),
			Content: appView(a.dashboardView),
		}))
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
		a.openAtLogin = mygo.App.OpenAtLogin()
		followWindowButtons()
		openMain()
		a.ticks()
		a.probeService()
		a.showWindow = show
		tray, err := mygo.NewTray(mygo.TrayOptions{ID: "yumebox", Icon: iconPNG, ToolTip: "YumeBox", Menu: a.trayMenu()})
		if err != nil {
			log.Print(err)
		} else {
			a.tray = tray
			tray.OnClick(show)
		}
		if len(os.Args) > 1 {
			open(os.Args[1])
		}
		a.startup()
	})
	return app.Run()
}
