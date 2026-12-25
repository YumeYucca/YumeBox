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
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Jobs receive captured values. Only the returned closure can publish to the UI.
type completion func()

// Only jobs that write the same resource need to exclude one another.
type taskScope uint32

const (
	runtimeTask taskScope = 1 << iota
	libraryTask
	switchTask
	stopTask
	draftTask
	dialogTask
	remoteTask
	snapshotTask
	providerTask
	ruleTask
	connectionTask
	serviceTask
	kernelTask
	geoTask // One bit per entry in geo.Names, starting here.
)

const (
	runtimeChange   = runtimeTask | libraryTask
	controllerTasks = snapshotTask | providerTask | ruleTask | connectionTask | remoteTask
)

type job struct {
	scope                  taskScope
	ctx                    context.Context
	cancel                 context.CancelFunc
	title                  string
	progress               *Signal[string]
	profileID, nextProfile string
	failure                string
}

func findJob(jobs []*job, scope taskScope) *job {
	for _, j := range jobs {
		if j.scope&scope != 0 && j.failure == "" {
			return j
		}
	}
	return nil
}

func (a *workspace) activeJob(scope taskScope) *job {
	return findJob(a.jobs.Peek(), scope)
}

func (a *workspace) running(scope taskScope) bool {
	return findJob(a.jobs.Get(), scope) != nil
}

func (a *workspace) blocked(scope taskScope) func() bool {
	return func() bool { return a.running(scope) }
}

func (a *workspace) conflict(scope taskScope) bool {
	j := a.activeJob(scope)
	if j == nil {
		return false
	}
	a.problem.Set(a.tr("操作进行中") + " · " + a.tr(j.title))
	return true
}

func (a *workspace) cancelJob(j *job) {
	if !slices.Contains(a.jobs.Peek(), j) || j.failure != "" {
		return
	}
	j.nextProfile = ""
	j.cancel()
}

func (a *workspace) progress(ctx context.Context, message string) {
	for _, j := range a.jobs.Peek() {
		if j.ctx == ctx && ctx.Err() == nil {
			j.progress.Set(message)
			return
		}
	}
}

func (a *workspace) removeJob(j *job) {
	a.jobs.Set(slices.DeleteFunc(slices.Clone(a.jobs.Peek()), func(other *job) bool { return other == j }))
}

func (a *workspace) run(scope taskScope, title string, work func(context.Context) (completion, error)) {
	a.runJob(&job{scope: scope, title: title}, work)
}

func (a *workspace) runJob(j *job, work func(context.Context) (completion, error)) {
	scope, title := j.scope, j.title
	if a.background.Err() != nil {
		return
	}
	if a.conflict(scope) {
		return
	}
	ctx, cancel := context.WithCancel(a.background)
	j.ctx, j.cancel, j.progress = ctx, cancel, NewSignal("")
	a.jobs.Set(append(slices.Clone(a.jobs.Peek()), j))
	// Short controller round trips should not flash a progress message.
	a.after(180*time.Millisecond, func() {
		if ctx.Err() == nil && j.progress.Peek() == "" {
			j.progress.Set(title)
		}
	})
	tracked := scope&dialogTask == 0
	if tracked {
		a.workers.Add(1)
	}
	go func() {
		if tracked {
			defer a.workers.Done()
		}
		apply, err := work(ctx)
		if a.background.Err() != nil {
			cancel()
			return
		}
		a.update(func() {
			defer cancel()
			if a.background.Err() != nil {
				return
			}
			if scope&controllerTasks != 0 && !slices.Contains(a.jobs.Peek(), j) {
				return // The client owning these results has been replaced.
			}
			a.removeJob(j)
			// Publish committed writes and recovery even when cancellation raced completion.
			if apply != nil {
				apply()
			}
			if err != nil && (ctx.Err() == nil || !errors.Is(err, context.Canceled)) {
				failed := &job{scope: scope, title: title, failure: err.Error()}
				jobs := slices.DeleteFunc(slices.Clone(a.jobs.Peek()), func(old *job) bool {
					return old.failure != "" && old.scope == scope && old.title == title
				})
				a.jobs.Set(append(jobs, failed))
				if a.setWin != nil {
					a.settings.toast.Set(err.Error())
				}
			}
			if scope&runtimeTask != 0 && a.stopPending {
				a.stopPending = false
				a.stop()
			}
		})
	}()
}

func (a *workspace) bind(c *controller.Client, next *proxy.Snapshot, local engine.State, remote bool) {
	a.changed++
	for _, j := range a.jobs.Peek() {
		if j.scope&controllerTasks != 0 && j.failure == "" {
			a.cancelJob(j)
			a.removeJob(j)
		}
	}
	a.failures = 0
	if a.streamCancel != nil {
		a.streamCancel()
		a.streamCancel = nil
	}
	a.connFrozen.Set(nil)
	a.connFocus.Set("")
	if a.pendingLogs != nil {
		a.coreLogs.Set(a.pendingLogs.drain(a.coreLogs.Peek()))
	}
	a.pendingLogs = nil
	if c != nil || remote || a.remote.Peek() {
		a.logsFrozen.Set(nil)
		a.coreLogs.Set(nil)
	}
	previousClient := a.client
	a.client = c
	a.latencyTests = nil
	a.refreshInspection()
	if previousClient != c {
		a.providerItems.Set(providerList{})
		// Switching TUN replaces the controller, but keeps the same local groups.
		if remote || a.remote.Peek() || local.ProfileID == "" || local.ProfileID != a.local.Peek().ProfileID {
			a.expandedGroups.Set(map[string]bool{})
			a.expandedResults.Set(map[string]bool{})
		}
	}
	if c != nil {
		ctx, cancel := context.WithCancel(a.background)
		a.streamCancel = cancel
		a.latencyTests = &proxyTests{
			ctx: ctx, running: ui.NewSet[proxy.Member](),
			sources: ui.NewSet[probeSource](), pending: make(map[probeSource]map[proxy.Member]bool),
			ordered: NewSignal[*proxy.Snapshot](nil), readings: make(map[proxy.Member]*Signal[*proxy.Measurement]),
		}
		a.startLogs(ctx, c)
	}
	if remote && c != nil {
		a.connected.Set(c.Endpoint())
	} else {
		a.connected.Set("")
	}
	if a.tray != nil {
		a.tray.SetToolTip("YumeBox")
	}
	if a.cfg.Peek().Notify && local.Phase != a.local.Peek().Phase {
		_ = mygo.NewNotification(mygo.NotificationOptions{Title: "YumeBox", Body: a.tr("本机内核") + " · " + a.tr(string(local.Phase))}).Show()
	}
	a.local.Set(local)
	m := &traffic.Metrics{}
	if !remote && !a.remote.Peek() {
		m.History = a.metrics.Peek().History
	}
	a.remote.Set(remote)
	a.metrics.Set(m)
	a.publish(next)
	if previousClient != c && c != nil && a.page.Peek() == "资源" {
		a.after(0, func() {
			if a.client == c && a.page.Peek() == "资源" && a.activeJob(providerTask) == nil {
				a.refreshProviders(nil)
			}
		})
	}
}

func (a *workspace) publish(next *proxy.Snapshot) {
	keepGroup := next != nil && slices.Contains(next.Groups, a.group.Peek())
	if next == nil {
		a.group.Set("")
	} else if !keepGroup {
		chosen := ""
		if len(next.Groups) > 0 {
			chosen = next.Groups[0]
		}
		for _, name := range next.Groups {
			if strings.EqualFold(next.Proxies[name].Type, "Selector") && name != "GLOBAL" {
				chosen = name
				break
			}
		}
		a.group.Set(chosen)
	}
	if t := a.latencyTests; t != nil {
		ordered := next
		if t.running.PeekLen() == 0 {
			var overrides map[string]int
			for member, reading := range t.readings {
				if next == nil {
					reading.Set(nil)
					continue
				}
				cur := reading.Peek()
				if cur == nil {
					continue
				}
				key := string(member)
				if cur.Exit != next.ExitNode(key) {
					reading.Set(nil)
					continue
				}
				// Mihomo omits timed-out probes from History, so preserve explicit
				// timeout readings across snapshots and keep delay-sorted order aligned.
				if cur.Delay == 0 {
					if overrides == nil {
						overrides = make(map[string]int)
					}
					overrides[key] = 0
				}
			}
			if len(overrides) > 0 && next != nil {
				merged := *next
				merged.Proxies = maps.Clone(next.Proxies)
				for key, delay := range overrides {
					if node, ok := merged.Proxies[key]; ok {
						node.History = []struct{ Delay int }{{delay}}
						merged.Proxies[key] = node
					}
				}
				ordered = &merged
			}
		}
		t.ordered.Set(ordered)
	}
	a.data.Set(next)
}
