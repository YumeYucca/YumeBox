// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/features/kernels"
	"github.com/YumeYucca/YumeBox/internal/features/providers"
	"github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/features/settings"
	"github.com/YumeYucca/YumeBox/internal/infra/config"
	"github.com/YumeYucca/YumeBox/internal/infra/kernel"
	mygoadapter "github.com/YumeYucca/YumeBox/internal/infra/mygo"
	"github.com/YumeYucca/YumeBox/internal/infra/platform"
	"github.com/YumeYucca/YumeBox/internal/infra/process"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
	"github.com/YumeYucca/YumeBox/internal/profile"
	"github.com/YumeYucca/YumeBox/internal/traffic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type workspace struct {
	clock       *Signal[time.Time]
	openAtLogin bool
	backends    *Signal[*[]backend]
	connected   *Signal[string]
	*session
	db                 ports.Store
	root               string
	secrets            ports.SecretService
	settingsSvc        *settings.Service
	providersSvc       *providers.Service
	kernels            *kernels.Service
	host               ports.HostNetwork
	core               *engine.Coordinator
	cfg                *Signal[model.Settings]
	library            *Signal[*profile.Library]
	local              *Signal[engine.State]
	page, task, notice *Signal[string]
	collapsed, remote  *Signal[bool]
	form               *Signal[*draft]
	order, layout      *Signal[string]
	metrics            *Signal[*traffic.Metrics]
	search             *Signal[string]
	rev                *Signal[uint64]
	keys               map[string]string
	sidebarWidth       *Signal[float32]
	sideDrag           float32
	sideDragging       bool
	sideAnim           *ui.Animated
	resume             *pausedLocal
	afterCancel        completion
	changed            uint64
	background         context.Context
	shutdown           context.CancelFunc
	win                *mygo.Window
	setWin             *mygo.Window
	confirm            *confirmation
	notifyAt           time.Time
	shownNotice        string
	connKind           int
	connFocus          string
	connConfirm        bool
	trafficDays        string
	trafficDim         string
	trafficDetail      []model.Breakdown
	trafficLoaded      bool
	resourcesTab       int
	geoRev             int
	logsLevel          string
	logsFilter         string
	logsEntries        []engine.Event
	logsEntriesLoaded  bool
	providerKind       string
	providerItems      []model.Provider
	providerLoaded     bool
	backendSelected    string
	backendName        string
	editorConfirm      bool
	attachmentName     string
	settings           settingsWindowState
	workers            sync.WaitGroup
	polling            bool
	failures           int
	tray               *mygo.Tray
	showWindow         func()
	trayState          trayState
	restartAt          time.Time
	restartAttempts    int
	nextCheck          map[string]time.Time
	emptyAnims         map[string]*emptyAnim
}

func openWorkspace(db ports.Store, assets string) (*workspace, error) {
	cfg, err := db.LoadSettings()
	if err != nil {
		return nil, err
	}
	library, err := db.LoadProfiles()
	if err != nil {
		return nil, err
	}
	list, err := db.LoadBackends()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	history, err := db.History("local", 30)
	if err != nil {
		cancel()
		return nil, err
	}
	host := platform.Host{Root: db.RootDir()}
	a := &workspace{
		clock:        NewSignal(time.Now()),
		secrets:      secrets.New(mygoadapter.Vault{}),
		settingsSvc:  settings.New(db, mygoadapter.System{}),
		providersSvc: providers.New(),
		kernels:      kernels.New(kernel.Manager{}, assets),
		host:         host,
		backends:     NewSignal(&list),
		connected:    NewSignal(""),
		nextCheck:    make(map[string]time.Time),
		session:      newSession(),
		db:           db,
		root:         db.RootDir(),
		core:         engine.New(config.New(db.RootDir(), assets), process.New(db.RootDir()), host, kernel.Manager{}, db.RootDir(), assets),
		cfg:          NewSignal(cfg),
		library:      NewSignal(&library),
		local:        NewSignal(engine.State{Phase: engine.Idle}),
		page:         NewSignal("首页"),
		task:         NewSignal(""),
		notice:       NewSignal(""),
		collapsed:    NewSignal(cfg.Collapsed),
		sidebarWidth: NewSignal(sidebarWidth(cfg.SidebarWidth)),
		remote:       NewSignal(false),
		form:         NewSignal[*draft](nil),
		order:        NewSignal(cfg.Order),
		layout:       NewSignal(cfg.Layout),
		metrics:      NewSignal(&traffic.Metrics{History: history}),
		search:       NewSignal(""),
		rev:          NewSignal(uint64(0)),
		connKind:     0, connFocus: "", trafficDays: "近 7 天", trafficDim: "日期",
		resourcesTab: 0, logsLevel: "全部", logsFilter: "全部",
		providerKind: "代理",
		keys:         make(map[string]string),
		background:   ctx,
		shutdown:     cancel,
	}
	requestRefresh = a.invalidate
	if a.host.ProxyPending() {
		a.problem.Set("检测到遗留系统代理，请前往设置恢复")
	}
	return a, nil
}

func (a *workspace) update(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
	} else {
		fn()
	}
	if a.setWin != nil {
		a.setWin.Update(func() {})
	}
}

func (a *workspace) invalidate() {
	bump := func() { a.rev.Update(func(v uint64) uint64 { return v + 1 }) }
	if a.win != nil {
		a.win.Update(bump)
	} else {
		bump()
	}
}

func (a *workspace) after(d time.Duration, fn func()) {
	time.AfterFunc(d, func() { a.update(fn) })
}

func (a *workspace) themeSource(theme string) {
	source := mygo.ThemeSystem
	switch theme {
	case "浅色":
		source = mygo.ThemeLight
	case "深色":
		source = mygo.ThemeDark
	}
	mygo.Theme.SetSource(source)
}

func (a *workspace) theme(cfg model.Settings) {
	rememberTheme(cfg)
	a.themeSource(cfg.Theme)
	a.invalidate()
}

func (a *workspace) preferences() model.Settings {
	cfg := a.cfg.Peek()
	cfg.Order, cfg.Layout, cfg.Collapsed, cfg.SidebarWidth = a.order.Peek(), a.layout.Peek(), a.collapsed.Peek(), a.sidebarWidth.Peek()
	return cfg
}

func sidebarWidth(w float32) float32 {
	if w < model.MinSidebarWidth {
		return model.DefaultSidebarWidth
	}
	return min(w, model.MaxSidebarWidth)
}

// setSidebarWidth moves the sidebar's live width, clamped to its range.
func (a *workspace) setSidebarWidth(w float32) {
	a.sidebarWidth.Set(min(max(w, model.MinSidebarWidth), model.MaxSidebarWidth))
}

// persistSidebarWidth saves the sidebar's width and updates the loaded
// settings so an orderly close does not write an older one over it.
func (a *workspace) persistSidebarWidth() {
	cfg := a.preferences()
	if err := a.db.SaveSettings(cfg); err != nil {
		a.problem.Set(err.Error())
		return
	}
	a.cfg.Set(cfg)
}

func (a *workspace) close() {
	a.shutdown()
	a.workers.Wait()
	if saved, err := a.db.LoadSettings(); err == nil && saved == a.cfg.Peek() {
		if err := a.db.SaveSettings(a.preferences()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	if err := a.core.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	a.db.Close()
}
