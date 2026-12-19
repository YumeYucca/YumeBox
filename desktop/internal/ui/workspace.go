// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/automation"
	"github.com/YumeYucca/YumeBox-Desktop/internal/kernel"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/YumeYucca/YumeBox-Desktop/internal/substore"
	"github.com/YumeYucca/YumeBox-Desktop/internal/traffic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type workspace struct {
	wallWatch   wallpaperWatch
	clock       *ui.Signal[time.Time]
	settingsTab *ui.Signal[string]
	sub         *substore.Service
	subConfig   substore.Config
	subRunning  *ui.Signal[bool]
	watch       networkWatch
	openAtLogin bool
	wifi        *ui.Signal[*automation.Policy]
	backends    *ui.Signal[*[]backend]
	connected   *ui.Signal[string]
	*session
	db                 *storage.Store
	core               *engine.Coordinator
	cfg                *ui.Signal[storage.Settings]
	library            *ui.Signal[*profile.Library]
	local              *ui.Signal[engine.State]
	page, task, notice *ui.Signal[string]
	collapsed, remote  *ui.Signal[bool]
	picture            *ui.Signal[*artwork]
	form               *ui.Signal[*draft]
	order, layout      *ui.Signal[string]
	metrics            *ui.Signal[*traffic.Metrics]
	search             *ui.Signal[string]
	keys               map[string]string
	resume             *pausedLocal
	afterCancel        completion
	changed            uint64
	background         context.Context
	shutdown           context.CancelFunc
	window             *ui.Context
	workers            sync.WaitGroup
	polling            bool
	failures           int
	tray               *mygo.Tray
	showWindow         func()
	trayState          trayState
	restartAt          time.Time
	restartAttempts    int
	nextCheck          map[string]time.Time
}

func openWorkspace(db *storage.Store, assets string) (*workspace, error) {
	if err := kernel.LoadFeed(db.Root); err != nil {
		fmt.Fprintln(os.Stderr, "内核索引缓存无效", err)
	}
	cfg := storage.Defaults()
	var library profile.Library
	if err := db.Load("settings", &cfg); err != nil {
		return nil, err
	}
	if cfg.Network == "TUN · IPv4（实验）" {
		cfg.Network = platform.Tun
	}
	if err := db.Load("profiles", &library); err != nil {
		return nil, err
	}
	var policy automation.Policy
	if err := db.Load("wifi", &policy); err != nil {
		return nil, err
	}
	if err := policy.Validate(); err != nil {
		return nil, err
	}
	var list []backend
	if err := db.Load("backends", &list); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	history, err := db.History("local", 30)
	if err != nil {
		cancel()
		return nil, err
	}
	subConfig := substore.Defaults()
	if err := db.Load("substore", &subConfig); err != nil {
		cancel()
		return nil, err
	}
	if subConfig.Validate() != nil {
		subConfig = substore.Defaults()
	}
	a := &workspace{
		clock: ui.NewSignal(time.Now()), settingsTab: ui.NewSignal("网络与运行"),
		sub:        &substore.Service{Root: filepath.Join(db.Root, "substore")},
		subConfig:  subConfig,
		subRunning: ui.NewSignal(false),
		watch:      networkWatch{status: ui.NewSignal("")},
		backends:   ui.NewSignal(&list),
		wifi:       ui.NewSignal(&policy),
		connected:  ui.NewSignal(""),
		nextCheck:  make(map[string]time.Time),
		session:    newSession(),
		db:         db,
		core:       engine.New(db.Root, assets),
		cfg:        ui.NewSignal(cfg),
		library:    ui.NewSignal(&library),
		local:      ui.NewSignal(engine.State{Phase: engine.Idle}),
		page:       ui.NewSignal("首页"),
		task:       ui.NewSignal(""),
		notice:     ui.NewSignal(""),
		collapsed:  ui.NewSignal(cfg.Collapsed),
		remote:     ui.NewSignal(false),
		picture:    ui.NewSignal(sky),
		form:       ui.NewSignal[*draft](nil),
		order:      ui.NewSignal(cfg.Order),
		layout:     ui.NewSignal(cfg.Layout),
		metrics:    ui.NewSignal(&traffic.Metrics{History: history}),
		search:     ui.NewSignal(""),
		keys:       make(map[string]string),
		background: ctx,
		shutdown:   cancel,
	}
	if cfg.Source == "moe" {
		a.picture.Set(wallpaper)
	}
	if cfg.Wallpaper != "" {
		if pic, _, err := loadArt(cfg.Wallpaper); err == nil {
			a.picture.Set(pic)
		} else {
			a.problem.Set("无法加载已保存的壁纸")
		}
	}
	if a.core.Proxy.Pending() {
		a.problem.Set("检测到遗留系统代理，请前往设置恢复")
	}
	return a, nil
}

func (a *workspace) preferences() storage.Settings {
	cfg := a.cfg.Peek()
	cfg.Order, cfg.Layout, cfg.Collapsed = a.order.Peek(), a.layout.Peek(), a.collapsed.Peek()
	return cfg
}

func (a *workspace) close() {
	a.shutdown()
	a.workers.Wait()
	a.sub.Stop()
	saved := storage.Defaults()
	if a.db.Load("settings", &saved) == nil && saved == a.cfg.Peek() {
		if err := a.db.Save("settings", a.preferences()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	if err := a.core.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	a.db.Close()
}
