// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/YumeYucca/YumeBox/internal/connection"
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
	serviceSvc         ports.ServiceControl
	serviceStatus      *Signal[model.ServiceStatus]
	serviceChecked     time.Time
	serviceProbing     bool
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
	switches           map[string]*switchMotion
	sliders            map[string]*tabMotion
	resume             *pausedLocal
	afterCancel        completion
	changed            uint64
	background         context.Context
	shutdown           context.CancelFunc
	win                atomic.Pointer[mygo.Window]
	setWin             *mygo.Window
	confirm            *confirmation
	notifyAt           time.Time
	shownNotice        string
	*monitor
	geoRev               *Signal[int]
	providerItems        []model.Provider
	profileDrawer        *Signal[bool]
	profileDrawerWasOpen bool
	profileURL           *Signal[string]
	profileAddOpen       bool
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
	emptyAnims           map[string]*emptyAnim
}

type monitor struct {
	ruleKind                         *Signal[int]
	ruleQuery                        *Signal[string]
	inspectionRev                    *Signal[uint64]
	hideExit                         *Signal[bool]
	lastChecks                       *Signal[serviceHistory]
	checkRev                         *Signal[serviceRevisions]
	nodeRev                          *Signal[int]
	homeDelay                        *Signal[*int]
	connFrozen                       *Signal[*traffic.Metrics]
	connKind                         *Signal[int]
	connOrder                        *Signal[connection.Order]
	connFocus, connQuery             *Signal[string]
	logsSource                       *Signal[int]
	logsLevel, logsFilter, logsQuery *Signal[string]
	logsFrozen                       *Signal[*logSnapshot]
	events                           *Signal[[]engine.Event]
	pendingLogs                      *logBuffer
}

func newMonitor() *monitor {
	return &monitor{
		ruleKind:      NewSignal(0),
		ruleQuery:     NewSignal(""),
		inspectionRev: NewSignal(uint64(0)),
		hideExit:      NewSignal(true),
		lastChecks:    NewSignal(serviceHistory{}),
		checkRev:      NewSignal(serviceRevisions{}),
		nodeRev:       NewSignal(0),
		homeDelay:     NewSignal[*int](nil),
		connFrozen:    NewSignal[*traffic.Metrics](nil),
		connKind:      NewSignal(0),
		connOrder:     NewSignal(connection.Order{Column: connection.Download, Desc: true}),
		connFocus:     NewSignal(""),
		connQuery:     NewSignal(""),
		logsSource:    NewSignal(0),
		logsLevel:     NewSignal("全部"),
		logsFilter:    NewSignal("全部"),
		logsQuery:     NewSignal(""),
		logsFrozen:    NewSignal[*logSnapshot](nil),
		events:        NewSignalFunc([]engine.Event{}, slices.Equal),
	}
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
	history, err := db.History("local", 1)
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
	// A previous crash can also leave the system proxy applied; exiting
	// restores it normally, so do the same here instead of asking the user.
	if host.ProxyPending() {
		restoreCtx, restoreCancel := context.WithTimeout(context.Background(), 8*time.Second)
		_ = host.RestoreProxy(restoreCtx)
		restoreCancel()
	}
	coreSupervisor := service.NewSupervisor(process.New(db.RootDir()), serviceClient)
	a := &workspace{
		clock:         NewSignal(time.Now()),
		secrets:       secrets.New(mygoadapter.Vault{}),
		settingsSvc:   settings.New(db, mygoadapter.System{}),
		providersSvc:  providers.New(),
		kernels:       kernels.New(kernel.Manager{}, assets),
		serviceSvc:    serviceManager,
		serviceStatus: NewSignal(model.ServiceStatus{Supported: service.Supported()}),
		host:          host,
		backends:      NewSignal(&list),
		connected:     NewSignal(""),
		nextCheck:     make(map[string]time.Time),
		session:       newSession(),
		db:            db,
		root:          db.RootDir(),
		core:          engine.New(config.New(db.RootDir(), assets), coreSupervisor, host, kernel.Manager{}, db.RootDir(), assets),
		cfg:           NewSignal(cfg),
		library:       NewSignal(&library),
		local:         NewSignal(engine.State{Phase: engine.Idle}),
		page:          NewSignal("首页"),
		task:          NewSignal(""),
		notice:        NewSignal(""),
		collapsed:     NewSignal(cfg.Collapsed),
		sidebarWidth:  NewSignal(sidebarWidth(cfg.SidebarWidth)),
		remote:        NewSignal(false),
		form:          NewSignal[*draft](nil),
		order:         NewSignal(cfg.Order),
		layout:        NewSignal(cfg.Layout),
		metrics:       NewSignal(&traffic.Metrics{History: history}),
		search:        NewSignal(""),
		profileDrawer: NewSignal(false),
		profileURL:    NewSignal(""),
		rev:           NewSignal(uint64(0)),
		monitor:       newMonitor(),
		geoRev:        NewSignal(0),
		keys:          make(map[string]string),
		background:    ctx,
		shutdown:      cancel,
	}
	requestRefresh = a.invalidate
	if a.host.ProxyPending() {
		a.problem.Set("系统代理恢复失败")
	}
	return a, nil
}

// Polls continue while the main window is closed to the tray. Only the
// dispatch target crosses threads. Settings may open or close before delivery.
func (a *workspace) update(fn func()) {
	if w := a.win.Load(); w != nil {
		w.Update(func() {
			fn()
			if a.setWin != nil {
				a.setWin.Update(func() {})
			}
		})
	} else {
		fn()
	}
}

func (a *workspace) invalidate() {
	a.update(func() { a.rev.Update(func(v uint64) uint64 { return v + 1 }) })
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
	a.applyWindowMaterials()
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
