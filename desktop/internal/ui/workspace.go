// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"reflect"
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
	"github.com/YumeYucca/YumeBox/internal/infra/service"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
	"github.com/YumeYucca/YumeBox/internal/profile"
	"github.com/YumeYucca/YumeBox/internal/traffic"

	"github.com/egoist/mygo"
)

type workspace struct {
	clock       *Signal[time.Time]
	openAtLogin bool
	backends    *Signal[*[]backend]
	connected   *Signal[string]
	*session
	db                   ports.Store
	root                 string
	secrets              ports.SecretService
	settingsSvc          *settings.Service
	providersSvc         *providers.Service
	kernels              *kernels.Service
	serviceSvc           ports.ServiceControl
	serviceStatus        *Signal[model.ServiceStatus]
	serviceChecked       time.Time
	serviceProbing       bool
	host                 ports.HostNetwork
	core                 *engine.Coordinator
	cfg                  *Signal[model.Settings]
	library              *Signal[*profile.Library]
	local                *Signal[engine.State]
	page, task, notice   *Signal[string]
	remote               *Signal[bool]
	form                 *Signal[*draft]
	order, layout        *Signal[string]
	metrics              *Signal[*traffic.Metrics]
	search               *Signal[string]
	rev                  *Signal[uint64]
	keys                 map[string]string
	resume               *pausedLocal
	afterCancel          completion
	changed              uint64
	background           context.Context
	shutdown             context.CancelFunc
	win                  *mygo.Window
	setWin               *mygo.Window
	confirm              *confirmation
	notifyAt             time.Time
	shownNotice          string
	connKind             int
	connKindSeen         int
	connFocus            string
	connConfirm          bool
	emptyAnims           map[string]*emptyAnim
	geoRev               int
	logsLevel            string
	logsFilter           string
	logsQuery            string
	logsPaused           bool
	logsFrozen           []model.LogEntry
	logsEntries          []engine.Event
	logsEntriesLoaded    bool
	providerItems        []model.Provider
	proxyOpen            map[string]bool
	profileDrawer        *Signal[bool]
	profileDrawerWasOpen bool
	profileURL           *Signal[string]
	profileAddOpen       bool
	profileInfo          *profileInfoDraft
	profileInfoOpen      *Signal[bool]
	profileFile          *profileFileDraft
	profileDetailID      string
	profileDetailOpen    *Signal[bool]
	sidebarWidth         float32
	sidebarWidthSeen     float32
	backendSelected      string
	backendName          string
	attachmentName       string
	settings             settingsWindowState
	workers              sync.WaitGroup
	polling              bool
	failures             int
	tray                 *mygo.Tray
	showWindow           func()
	trayState            trayState
	restartAt            time.Time
	restartAttempts      int
	nextCheck            map[string]time.Time
}

func openWorkspace(db ports.Store, assets string) (*workspace, error) {
	// A previous run may have been killed before stopping its kernel.
	process.Cleanup(assets)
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
	history, err := db.History("local", 365)
	if err != nil {
		cancel()
		return nil, err
	}
	host := platform.Host{Root: db.RootDir()}
	serviceManager := service.NewManager(db.RootDir())
	serviceClient := service.NewClient(db.RootDir())
	// A previous GUI crash can leave a privileged kernel running; stop it just
	// like process.Cleanup stops orphaned local kernels.
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	_ = serviceClient.StopKernel(cleanupCtx)
	cleanupCancel()
	coreSupervisor := service.NewSupervisor(process.New(db.RootDir()), serviceClient)
	a := &workspace{
		clock:             NewSignal(time.Now()),
		secrets:           secrets.New(mygoadapter.Vault{}),
		settingsSvc:       settings.New(db, mygoadapter.System{}),
		providersSvc:      providers.New(),
		kernels:           kernels.New(kernel.Manager{}, assets),
		serviceSvc:        serviceManager,
		serviceStatus:     NewSignal(model.ServiceStatus{Supported: service.Supported()}),
		host:              host,
		backends:          NewSignal(&list),
		connected:         NewSignal(""),
		nextCheck:         make(map[string]time.Time),
		session:           newSession(),
		db:                db,
		root:              db.RootDir(),
		core:              engine.New(config.New(db.RootDir(), assets), coreSupervisor, host, kernel.Manager{}, db.RootDir(), assets),
		cfg:               NewSignal(cfg),
		library:           NewSignal(&library),
		local:             NewSignal(engine.State{Phase: engine.Idle}),
		page:              NewSignal("首页"),
		task:              NewSignal(""),
		notice:            NewSignal(""),
		remote:            NewSignal(false),
		form:              NewSignal[*draft](nil),
		order:             NewSignal(cfg.Order),
		layout:            NewSignal(cfg.Layout),
		metrics:           NewSignal(&traffic.Metrics{History: history}),
		search:            NewSignal(""),
		profileDrawer:     NewSignal(false),
		profileURL:        NewSignal(""),
		profileInfoOpen:   NewSignal(false),
		profileDetailOpen: NewSignal(false),
		sidebarWidth:      clampSidebarWidth(cfg.SidebarWidth),
		sidebarWidthSeen:  clampSidebarWidth(cfg.SidebarWidth),
		rev:               NewSignal(uint64(0)),
		connKind:          0, connFocus: "",
		logsLevel:  "全部",
		logsFilter: "全部",
		keys:       make(map[string]string),
		background: ctx,
		shutdown:   cancel,
	}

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
	if a.setWin != nil {
		a.setWin.Update(func() {})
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
	if activeThemeSource.Load() != source {
		activeThemeSource.Store(source)
		mygo.Theme.SetSource(source)
	}
}

func (a *workspace) theme(cfg model.Settings) {
	rememberTheme(cfg)
	a.themeSource(cfg.Theme)
	a.invalidate()
}

func (a *workspace) preferences() model.Settings {
	cfg := a.cfg.Peek()
	cfg.Order, cfg.Layout = a.order.Peek(), a.layout.Peek()
	cfg.SidebarWidth = clampSidebarWidth(a.sidebarWidth)
	cfg.Collapsed = false
	return cfg
}

func clampSidebarWidth(w float32) float32 {
	if w < model.MinSidebarWidth {
		return model.DefaultSidebarWidth
	}
	return min(w, model.MaxSidebarWidth)
}

// syncSidebarPreference saves a resize once the drag settles.
func (a *workspace) syncSidebarPreference() {
	width := clampSidebarWidth(a.sidebarWidth)
	if width == a.sidebarWidthSeen {
		return
	}
	a.sidebarWidthSeen = width
	a.scheduleSettingsSave()
}

func (a *workspace) close() {
	a.shutdown()
	// Stop the kernel before waiting on workers: a worker may be talking to
	// the controller, and the kernel must not outlive the app.
	if err := a.core.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	a.workers.Wait()
	if saved, err := a.db.LoadSettings(); err == nil && reflect.DeepEqual(saved, a.cfg.Peek()) {
		if err := a.db.SaveSettings(a.preferences()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	a.db.Close()
}
