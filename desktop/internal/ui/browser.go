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
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"github.com/egoist/mygo/ui"
)

// Browser owns the controller-backed part of a Desktop workspace. Its lifetime
// is one authenticated session. No local supervisor, store or tray is opened.
type Browser struct {
	a *workspace
}

type browserHost struct {
	download    func(string)
	view        *ui.Context
	stale       *Signal[string]
	hideTimeout *Signal[bool]
}

func NewBrowser(ctx context.Context, language string, client *controller.Client, page *Signal[string], data *Signal[*proxy.Snapshot], group *Signal[string], metrics *Signal[*traffic.Metrics], stale *Signal[string]) *Browser {
	cfg := model.Defaults()
	cfg.Appearance.Language = language
	cfg.ControllerEnabled = true
	a := newDashboardWorkspace(ctx, cfg, newSession("", ""), page, metrics)
	a.browser = &browserHost{view: ui.Current(), stale: stale, hideTimeout: NewSignal(false)}
	a.client, a.data, a.group = client, data, group
	a.latencyTests = newProxyTests(ctx)
	a.latencyTests.ordered.Set(data.Peek())
	return &Browser{a: a}
}

func (b *Browser) SetLanguage(code string) {
	cfg := b.a.cfg.Peek()
	cfg.Language = code
	b.a.cfg.Set(cfg)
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
		b.a.recordEvent("内核", b.a.tr("已连接 Mihomo"))
	}
	b.a.publish(next)
}

func (a *workspace) recordEvent(kind, message string) {
	a.events.Update(func(previous []model.Event) []model.Event {
		return append([]model.Event{{Kind: kind, Message: message, Time: time.Now()}}, previous[:min(len(previous), 199)]...)
	})
}

// Only the browser needs to bind its streams to page visibility.
// Native polling and log collection belong to the supervisor.
func (a *workspace) watchBrowser() {
	a.watchNotices()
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
