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
	"github.com/YumeYucca/YumeBox/desktop/internal/features/connectivity"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/webstate"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/egoist/mygo/ui"
)

type serviceHistory = dashboard.History
type serviceRevisions = dashboard.Revisions
type serviceRoute struct {
	dashboard.Route
	session uint64
	port    int
	network string
	remote  bool
}

func (a *workspace) currentRoute() dashboard.Route {
	return dashboard.CurrentRoute(a.data.Get(), a.group.Get())
}

func (a *workspace) serviceRoute() serviceRoute {
	if a.remote.Get() {
		// Always check the exit on this device when controlling another instance.
		return serviceRoute{Route: a.currentRoute(), session: a.changed, remote: true}
	}
	st := a.local.Get()
	if st.Phase != engine.Running {
		return serviceRoute{}
	}
	return serviceRoute{Route: a.currentRoute(), session: a.changed, port: st.LocalProxyPort(), network: st.Mode}
}

func (r serviceRoute) controllerOnly() bool {
	return !r.remote && r.network != "" && r.port == 0
}

type exitLookup func(context.Context, int) (address, operator string)

func (a *workspace) lookupExit(ctx context.Context, port int) (string, string) {
	ip := connectivity.ExitAddress(ctx, port)
	if a.browser != nil {
		return ip, ""
	}
	return ip, a.geo.ExitOperator(ip)
}

// Watch route changes outside the rebuildable dashboard. Navigating away from
// Home must neither wipe finished results nor trigger duplicate checks on return.
func (a *workspace) watchServiceChecks(lookup exitLookup) {
	ui.Watch(a.serviceRoute, func(route, _ serviceRoute) {
		online := route.port > 0 || route.Node != ""
		if !online {
			a.lastChecks.Set(serviceHistory{})
			a.homeDelay.Set(nil)
			return
		}
		// A profile can expose only IPC. Never substitute a direct request
		// for its proxy exit, but keep controller delay probes available.
		a.lastChecks.Set(serviceHistory{Remote: route.remote, ExitPending: !route.controllerOnly()})
		if !route.controllerOnly() {
			a.checkExitAddress(route, lookup)
		}
		canProbe := dashboard.CanProbeNode(route.Node)
		if !canProbe {
			a.homeDelay.Set(nil)
			// Browser service probes also need a usable controller node.
			if a.browser != nil || route.controllerOnly() {
				return
			}
		}
		for i := range connectivity.Services {
			ui.Watch(func() int { return a.checkRev.Get()[i] }, func(_, _ int) {
				a.checkService(route, i)
			})
		}
		if canProbe {
			ui.Watch(a.nodeRev.Get, func(_, _ int) { a.checkHomeNode(route) })
		}
	})
}

func (a *workspace) checkExitAddress(route serviceRoute, lookup exitLookup) {
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	a.workers.Go(func() {
		ip, operator := lookup(ctx, route.port)
		pending := a.browser != nil && ip != "" && operator == ""
		a.update(func() {
			if ctx.Err() != nil || route != a.serviceRoute() {
				return
			}
			h := a.lastChecks.Peek()
			h.Exit, h.Operator, h.ExitPending = ip, operator, false
			h.OperatorPending = pending
			a.lastChecks.Set(h)
		})
		if pending && ctx.Err() == nil {
			name := a.geo.ExitOperator(ip)
			a.update(func() {
				if ctx.Err() != nil || route != a.serviceRoute() {
					return
				}
				h := a.lastChecks.Peek()
				h.Operator, h.OperatorPending = name, false
				a.lastChecks.Set(h)
			})
		}
	})
}

func (a *workspace) checkService(route serviceRoute, i int) {
	client := a.client
	probe := a.browser != nil || route.controllerOnly()
	if probe && client == nil {
		return
	}
	h := a.lastChecks.Peek()
	h.Delays[i] = dashboard.Delays{}
	a.lastChecks.Set(h)
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	a.workers.Go(func() {
		report := func(ms int) {
			a.update(func() {
				if ctx.Err() != nil || route != a.serviceRoute() {
					return
				}
				next := a.lastChecks.Peek()
				next.Delays[i].Add(ms)
				a.lastChecks.Set(next)
			})
		}
		if !probe {
			connectivity.CheckService(ctx, route.port, connectivity.Services[i].URL, report)
			return
		}
		// Browsers cannot make arbitrary cross-origin HEAD requests, and
		// IPC-only profiles have no local HTTP proxy for these checks.
		var delay time.Duration
		for range connectivity.SampleCount {
			if _, ok := webstate.Page.Wait(ctx, delay); !ok {
				return
			}
			report(client.ProbeService(ctx, proxy.Member(route.Node), i))
			delay = 750 * time.Millisecond
		}
	})
}

func (a *workspace) checkHomeNode(route serviceRoute) {
	client := a.client
	if client == nil {
		return
	}
	a.homeDelay.Set(nil)
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	a.workers.Go(func() {
		first := true
		for ctx.Err() == nil {
			if a.browser != nil {
				if _, ok := webstate.Page.Wait(ctx, 0); !ok {
					return
				}
			}
			if first || a.onHome.Load() {
				first = false
				probe, stop := context.WithTimeout(ctx, connectivity.CheckTimeout)
				ms := client.Probe(probe, proxy.Member(route.Node))
				stop()
				a.update(func() {
					if ctx.Err() == nil && route == a.serviceRoute() {
						a.homeDelay.Set(&ms)
					}
				})
			}
			timer := time.NewTimer(15 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	})
}
