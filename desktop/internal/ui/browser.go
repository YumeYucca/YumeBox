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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Browser owns the controller-backed part of a Desktop workspace. Its lifetime
// is one authenticated session. No local supervisor, store or tray is opened.
type Browser struct {
	a        *workspace
	selected *Signal[*panel.RuleRow]
}

type browserHost struct {
	download    func(string)
	view        *ui.Context
	stale       *Signal[string]
	hideTimeout *Signal[bool]
}

func NewBrowser(ctx context.Context, client *controller.Client, page *Signal[string], data *Signal[*proxy.Snapshot], group *Signal[string], metrics *Signal[*traffic.Metrics], stale *Signal[string]) *Browser {
	cfg := model.Defaults()
	cfg.Appearance.Language = "Zh"
	a := &workspace{
		browser:       &browserHost{view: ui.Current(), stale: stale, hideTimeout: NewSignal(false)},
		background:    ctx,
		cfg:           NewSignal(cfg),
		session:       newSession("", ""),
		monitor:       newMonitor(cfg),
		clock:         NewSignal(time.Now()),
		providersSvc:  providers.New(),
		remote:        NewSignal(true),
		local:         NewSignal(engine.State{}),
		page:          page,
		metrics:       metrics,
		rev:           NewSignal(uint64(0)),
		notice:        NewSignal(""),
		search:        NewSignal(""),
		order:         NewSignal(cfg.Order),
		layout:        NewSignal(cfg.Layout),
		resourceQuery: NewSignal(""),
		geoRev:        NewSignal(0),
		providerItems: NewSignalFunc(providerList{}, sameProviderRows),
	}
	a.client, a.data, a.group = client, data, group
	a.latencyTests = newProxyTests(ctx)
	a.latencyTests.ordered.Set(data.Peek())
	return &Browser{a, NewSignal[*panel.RuleRow](nil)}
}

func (b *Browser) SetDownload(fn func(string)) { b.a.browser.download = fn }

func (b *Browser) WatchHome(h *dashboard.Home) {
	a := b.a
	a.lastChecks, a.checkRev = h.LastChecks, h.CheckRev
	a.homeDelay, a.nodeRev = h.HomeDelay, h.NodeRev
	ui.Watch(a.page.Get, func(page, _ string) { a.onHome.Store(page == "首页") })
	a.watchServiceChecks(a.lookupExit)
}

func (b *Browser) Busy() bool { return b.a.running(controllerTasks) }

func (b *Browser) Publish(next *proxy.Snapshot) {
	if b.a.data.Peek() == nil {
		b.a.recordEvent("内核", "已连接 Mihomo")
	}
	b.a.publish(next)
}

func (a *workspace) recordEvent(kind, message string) {
	a.events.Update(func(previous []model.Event) []model.Event {
		return append([]model.Event{{Kind: kind, Message: message, Time: time.Now()}}, previous[:min(len(previous), 199)]...)
	})
}

// Header and body share the same filters, tabs, selections and scroll state.
func (b *Browser) Toolbar(page string, width func() float32) {
	b.a.monitorToolbar(paletteFor(), page, ui.NewMemo(func() dashboardLayout { return dashboardLayout{tools: width()} }))
}

func (b *Browser) Body(fallback func(string)) {
	a, pal := b.a, paletteFor()
	ui.Watch(a.page.Get, func(page, _ string) {
		a.emptyAnims = nil
		if page == "资源" && a.activeJob(providerTask) == nil {
			a.refreshProviders(nil)
			if j := a.activeJob(providerTask); j != nil && j.scope == providerTask {
				ui.OnCleanup(func() {
					if j.ctx.Err() == nil {
						a.cancelJob(j)
						a.removeJob(j)
					}
				})
			}
		}
		if page == "代理" {
			ctx, cancel := context.WithCancel(a.background)
			a.latencyTests.ctx = ctx
			ui.OnCleanup(func() {
				cancel()
				a.latencyTests = newProxyTests(a.background)
				a.latencyTests.ordered.Set(a.data.Peek())
			})
		}
		if page == "日志" {
			ctx, cancel := context.WithCancel(a.background)
			a.startLogs(ctx, a.client)
			ui.OnCleanup(func() { cancel(); a.drainLogs(); a.pendingLogs = nil })
		}
	})
	ui.Watch(a.notice.Get, func(text, _ string) {
		if text != "" {
			ui.OnCleanup(ui.Current().After(4*time.Second, func() { a.notice.Set("") }))
		}
	})
	pageBody(pageMaxWidth, a.dashboardLocation, dashboardBackward, func(loc dashboardLocation) {
		if !a.monitorPage(pal, loc, b.selected) {
			fallback(loc.page)
		}
	})
	ui.Dynamic(func() {
		msg, danger, label, dismiss := a.feedbackMessage(^taskScope(0))
		if msg != "" {
			ui.Row().Style(s.Position(s.Absolute), s.Bottom(18), s.Left(18), s.Right(18), s.Justify(s.Center), s.ZIndex(2)).Children(func() { a.feedback(pal, msg, danger, label, dismiss) })
		}
	})
}

func (b *Browser) Inspectors() {
	a, pal := b.a, paletteFor()
	a.rulePanel(pal, b.selected)
	a.connectionPanel(pal)
	ui.Dynamic(func() { _ = a.rev.Get(); a.confirmDialog(pal, &a.confirm) })
}

func (a *workspace) drainLogs() {
	if a.pendingLogs != nil {
		a.coreLogs.Set(a.pendingLogs.Drain(a.coreLogs.Peek()))
	}
}

func (b *Browser) Tick(now time.Time) {
	b.a.clock.Set(now)
	b.a.drainLogs()
}
