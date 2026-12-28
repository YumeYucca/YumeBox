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
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/kernels"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/settings"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	mygoadapter "github.com/YumeYucca/YumeBox/desktop/internal/infra/mygo"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/platform"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/process"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/service"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"

	"github.com/egoist/mygo"
)

type workspace struct {
	browser   *browserHost
	clock     *Signal[time.Time]
	connected *Signal[string]
	*session
	db             ports.Store
	root           string
	secrets        ports.SecretService
	settingsSvc    *settings.Service
	providersSvc   *providers.Service
	kernels        *kernels.Service
	geo            geo.Manager
	serviceStatus  *Signal[model.ServiceStatus]
	serviceChecked time.Time
	serviceProbing *Signal[bool]
	core           ports.CoreService
	cfg            *Signal[model.Settings]
	library        *Signal[*profile.Library]
	local          *Signal[engine.State]
	page, notice   *Signal[string]
	remote         *Signal[bool]
	form           *Signal[*draft]
	order, layout  *Signal[string]
	metrics        *Signal[*traffic.Metrics]
	search         *Signal[string]
	rev            *Signal[uint64]
	keys           map[string]string
	switches       map[string]*switchMotion
	sliders        dashboard.Tabs
	resume         *pausedLocal
	lastNetwork    string
	stopPending    bool
	changed        uint64
	background     context.Context
	shutdown       context.CancelFunc
	win            atomic.Pointer[mygo.Window]
	onHome         atomic.Bool
	setWin         *mygo.Window
	editWin        *mygo.Window
	confirm        *confirmation
	*monitor
	geoRev               *Signal[int]
	kernelList           *Signal[[]model.KernelInfo]
	kernelProgress       *Signal[kernelDownloadState]
	kernelProbeScheduled bool
	subscriptionURL      *Signal[string]
	resourceQuery        *Signal[string]
	providerItems        *Signal[providerList]
	profileDialogOpen    *Signal[bool]
	overrideDialogOpen   *Signal[bool]
	overrideDraft        *Signal[*overrideBindingDraft]
	overrideURL          *Signal[string]
	overrideWindows      *Signal[map[string]*mygo.Window]
	overrideAssets       string
	controllerGen        uint64
	scrolls              pageScrolls
	settings             settingsWindowState
	versionLabel         string
	updateSettings       func(*palette)
	updateAvailable      *Signal[string]
	workers              sync.WaitGroup
	polling              bool
	failures             int
	tray                 *mygo.Tray
	showWindow           func()
	trayState            trayState
	restartAt            time.Time
	restartAttempts      int
	nextCheck            map[string]time.Time
	missingKey           map[string]bool
	secretEdited         bool
	secretLoaded         string
	emptyAnims           map[string]*emptyAnim
}

type monitor struct {
	ruleKind                         *Signal[int]
	ruleQuery                        *Signal[string]
	ruleOrder                        *Signal[panel.RuleOrder]
	ruleSetOrder                     *Signal[panel.RuleOrder]
	inspectionRev                    *Signal[uint64]
	hideExit                         *Signal[bool]
	lastChecks                       *Signal[serviceHistory]
	checkRev                         *Signal[serviceRevisions]
	nodeRev                          *Signal[int]
	homeDelay                        *Signal[*int]
	connFrozen                       *Signal[*traffic.Metrics]
	connKind                         *Signal[int]
	connOrder                        *Signal[connection.Order]
	connSelected                     *Signal[*connection.Record]
	processIcons                     processIconCache
	connFocus                        *Signal[connectionKey]
	connQuery                        *Signal[string]
	logsSource                       *Signal[int]
	logsLevel, logsFilter, logsQuery *Signal[string]
	logsFrozen                       *Signal[*logSnapshot]
	events                           *Signal[[]engine.Event]
	pendingLogs                      *panel.LogBuffer
}

func newMonitor(cfg model.Settings) *monitor {
	column := connection.Column(cfg.ConnectionSort)
	if column < connection.Host || column > connection.Rule {
		column = connection.Download
	}
	return &monitor{
		ruleKind:      NewSignal(min(max(cfg.RuleTab, 0), len(ruleTabs)-1)),
		ruleQuery:     NewSignal(""),
		ruleOrder:     NewSignal(panel.RuleOrder{}),
		ruleSetOrder:  NewSignal(panel.RuleOrder{}),
		inspectionRev: NewSignal(uint64(0)),
		hideExit:      NewSignal(cfg.HideExit),
		lastChecks:    NewSignal(serviceHistory{}),
		checkRev:      NewSignal(serviceRevisions{}),
		nodeRev:       NewSignal(0),
		homeDelay:     NewSignal[*int](nil),
		connFrozen:    NewSignal[*traffic.Metrics](nil),
		connKind:      NewSignal(min(max(cfg.ConnectionTab, 0), len(connectionTabs)-1)),
		connOrder:     NewSignal(connection.Order{Column: column, Desc: cfg.ConnectionDesc}),
		connSelected:  NewSignal[*connection.Record](nil),
		connFocus:     NewSignal(connectionKey{}),
		connQuery:     NewSignal(""),
		logsSource:    NewSignal(min(max(cfg.LogTab, 0), len(logTabs)-1)),
		logsLevel:     NewSignal(cfg.LogLevel),
		logsFilter:    NewSignal(cfg.EventFilter),
		logsQuery:     NewSignal(""),
		logsFrozen:    NewSignal[*logSnapshot](nil),
		events:        NewSignalFunc([]engine.Event{}, slices.Equal),
	}
}

// newDashboardWorkspace initializes all controller-backed pages. Opening a
// native workspace adds the supervisor, store, tray and operating-system
// integrations only after the platform has prepared them.
func newDashboardWorkspace(ctx context.Context, cfg model.Settings, session *session, page *Signal[string], metrics *Signal[*traffic.Metrics]) *workspace {
	return &workspace{
		overrideURL:     NewSignal(""),
		overrideWindows: NewSignalFunc(make(map[string]*mygo.Window), maps.Equal),

		background:    ctx,
		cfg:           NewSignal(cfg),
		session:       session,
		page:          page,
		metrics:       metrics,
		clock:         NewSignal(time.Now()),
		monitor:       newMonitor(cfg),
		providersSvc:  providers.New(),
		remote:        NewSignal(cfg.ControllerEnabled),
		local:         NewSignal(engine.State{Phase: engine.Idle}),
		notice:        NewSignal(""),
		rev:           NewSignal(uint64(0)),
		search:        NewSignal(""),
		order:         NewSignal(cfg.Order),
		layout:        NewSignal(cfg.Layout),
		resourceQuery: NewSignal(""),
		geoRev:        NewSignal(0),
		providerItems: NewSignalFunc(providerList{}, sameProviderRows),
	}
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
	ctx, cancel := context.WithCancel(context.Background())
	source := "local"
	if cfg.ControllerEnabled {
		source = cfg.ControllerAddress
	}
	history, err := db.History(source, 1)
	if err != nil {
		cancel()
		return nil, err
	}
	host := &platform.Host{Root: db.RootDir()}
	serviceManager := service.NewManager(db.RootDir())
	serviceClient := service.NewClient(db.RootDir())
	// A previous GUI crash can leave a privileged kernel running.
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
	local := process.New(db.RootDir())
	local.Cleanup(assets)
	kernelDir := kernel.LocalDir(db.RootDir(), assets)
	if kernelDir != assets {
		local.Cleanup(kernelDir)
	}
	if userKernels := kernel.UserDir(db.RootDir()); userKernels != "" {
		local.Cleanup(userKernels)
	}
	databases := geo.Manager{Root: db.RootDir(), Assets: assets}
	if err := kernel.Stage(assets, kernelDir); err != nil {
		cancel()
		return nil, fmt.Errorf("准备内核失败: %w", err)
	}
	if err := databases.Stage(); err != nil {
		cancel()
		return nil, err
	}
	if err := config.MigrateProfiles(db.RootDir(), ".", "imported"); err != nil {
		cancel()
		return nil, fmt.Errorf("迁移内核工作目录失败: %w", err)
	}
	coreSupervisor := service.NewSupervisor(local, serviceManager)
	compiler := config.New(db.RootDir(), kernelDir)
	compiler.OverrideAssets = assets
	core := engine.New(compiler, coreSupervisor, host, kernel.Manager{}, db.RootDir(), kernelDir)
	secretSvc := secrets.New(mygoadapter.Vault{})
	remoteSecret := cfg.ControllerSecret
	secretLoaded := ""
	if cfg.ControllerAddress != "" && (remoteSecret != "" || cfg.ControllerEnabled) {
		key := secrets.ControllerSecretKey(cfg.ControllerAddress)
		vaultCtx, vaultCancel := context.WithTimeout(context.Background(), 2*time.Second)
		if remoteSecret != "" {
			if secretSvc.Set(vaultCtx, key, remoteSecret) == nil {
				before := cfg
				cfg.ControllerSecret = ""
				_ = db.SaveSettings(before, cfg)
			}
			secretLoaded = cfg.ControllerAddress
		} else if stored, err := secretSvc.Get(vaultCtx, key); err == nil {
			remoteSecret = stored
			secretLoaded = cfg.ControllerAddress
		} else {
			secretLoaded = cfg.ControllerAddress
		}
		vaultCancel()
	}
	preferences := settings.New(db, mygoadapter.System{}, cfg)
	// Keep the saved switches for an explicit Start. Profile reloads use the
	// session mode, so a subscription update cannot reconnect a paused proxy.
	lastNetwork := cfg.Network
	if !cfg.AutoStart {
		cfg.Network = model.CoreOnly
	}
	// Keep the remote credential out of the settings passed to the local core.
	session := newSession(cfg.ControllerAddress, remoteSecret)
	cfg.ControllerSecret = ""
	a := newDashboardWorkspace(ctx, cfg, session, NewSignal("首页"), NewSignal(&traffic.Metrics{History: history}))
	a.shutdown = cancel
	a.db, a.root = db, db.RootDir()
	a.core, a.geo, a.secrets, a.settingsSvc = core, databases, secretSvc, preferences
	a.kernels = kernels.New(kernel.Manager{}, db.RootDir(), kernelDir, core, serviceManager, preferences)
	a.serviceProbing = NewSignal(false)
	a.serviceStatus = NewSignal(model.ServiceStatus{Supported: service.Supported()})
	a.connected = NewSignal("")
	a.nextCheck = make(map[string]time.Time)
	a.library = NewSignal(&library)
	a.lastNetwork = lastNetwork
	a.form = NewSignal[*draft](nil)
	a.profileDialogOpen = NewSignal(false)
	a.overrideDialogOpen = NewSignal(false)
	a.overrideDraft = NewSignal[*overrideBindingDraft](nil)
	a.overrideAssets = assets
	a.kernelList = NewSignalFunc([]model.KernelInfo(nil), slices.Equal)
	a.kernelProgress = NewSignal(kernelDownloadState{})
	a.subscriptionURL = NewSignal("")
	a.keys = make(map[string]string)
	a.secretLoaded = secretLoaded
	a.onHome.Store(true)
	serviceManager.OnProgress = func(ctx context.Context, message string) {
		a.update(func() { a.progress(ctx, message) })
	}
	if host.ProxyPending() {
		a.problem.Set("系统代理恢复失败")
	}
	return a, nil
}

// Polls continue while the main window is closed to the tray. Only the
// dispatch target crosses threads. Settings may open or close before delivery.
func (a *workspace) update(fn func()) {
	if a.background.Err() != nil {
		return
	}
	run := func() {
		if a.background.Err() != nil {
			return
		}
		fn()
		if a.setWin != nil && !a.setWin.IsDestroyed() {
			a.setWin.Update(func() {})
		}
		if a.editWin != nil && !a.editWin.IsDestroyed() {
			a.editWin.Update(func() {})
		}
		if a.overrideWindows != nil {
			for _, w := range a.overrideWindows.Peek() {
				if !w.IsDestroyed() {
					w.Update(func() {})
				}
			}
		}
		if a.settings.pacWin != nil && !a.settings.pacWin.IsDestroyed() {
			a.settings.pacWin.Update(func() {})
		}
	}
	if a.browser != nil {
		a.browser.view.Post(run)
	} else if w := a.win.Load(); w != nil && !w.IsDestroyed() {
		w.Update(run)
	} else {
		mygo.RunOnMain(run)
	}
}

func (a *workspace) invalidate() {
	a.update(func() { a.rev.Update(func(v uint64) uint64 { return v + 1 }) })
}

func (a *workspace) after(d time.Duration, fn func()) {
	if a.background.Err() != nil {
		return
	}
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		if d > 0 {
			timer := time.NewTimer(d)
			select {
			case <-a.background.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		} else if a.background.Err() != nil {
			return
		}
		a.update(fn)
	}()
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

func (a *workspace) persistControllerSecret(ctx context.Context, endpoint, secret string, edited bool) string {
	if endpoint == "" {
		return ""
	}
	key := secrets.ControllerSecretKey(endpoint)
	if secret == "" {
		if edited {
			_ = a.secrets.Delete(ctx, key)
		}
		return ""
	}
	if err := a.secrets.Set(ctx, key, secret); err == nil {
		return ""
	}
	return secret
}

func (a *workspace) preferences() model.Settings {
	cfg := a.cfg.Peek()
	cfg.ControllerEnabled = a.remote.Peek() && cfg.ControllerAddress != ""
	cfg.ControllerSecret = ""
	cfg.Order, cfg.Layout = a.order.Peek(), a.layout.Peek()
	cfg.LogLevel, cfg.EventFilter = a.logsLevel.Peek(), a.logsFilter.Peek()
	cfg.HideExit = a.hideExit.Peek()
	cfg.RuleTab, cfg.ConnectionTab, cfg.LogTab = a.ruleKind.Peek(), a.connKind.Peek(), a.logsSource.Peek()
	order := a.connOrder.Peek()
	cfg.ConnectionSort, cfg.ConnectionDesc = int(order.Column), order.Desc
	return cfg
}

func (a *workspace) close() {
	a.shutdown()
	a.workers.Wait()
	next := a.preferences()
	vaultCtx, vaultCancel := context.WithTimeout(context.Background(), 2*time.Second)
	next.ControllerSecret = a.persistControllerSecret(vaultCtx, next.ControllerAddress, a.secret.Peek(), a.secretEdited)
	vaultCancel()
	if err := a.settingsSvc.Save(context.Background(), a.settings.saveGen+1, next); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if err := a.core.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	a.db.Close()
}
