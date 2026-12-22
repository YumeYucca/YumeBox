// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"slices"
	"strings"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/proxy"
	"github.com/YumeYucca/YumeBox/internal/traffic"

	"github.com/egoist/mygo"
)

// Jobs receive captured values. Only the returned closure can publish to the UI.
type completion func()

func (a *workspace) run(title string, work func(context.Context) (completion, error)) {
	if a.busy.Peek() || a.background.Err() != nil {
		return
	}
	ctx, cancel := context.WithCancel(a.background)
	a.cancel = cancel
	a.busy.Set(true)
	a.task.Set(title)
	a.problem.Set("")
	a.notice.Set("")
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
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
			a.cancel = nil
			a.busy.Set(false)
			a.task.Set("")
			if resume := a.afterCancel; resume != nil {
				a.afterCancel = nil
				resume()
				return
			}
			if apply != nil {
				apply()
			}
			if err != nil && !errors.Is(err, context.Canceled) {
				a.problem.Set(err.Error())
				if a.setWin != nil {
					a.settings.toast = err.Error()
				}
			}
		})
	}()
}

func (a *workspace) bind(c *controller.Client, next *proxy.Snapshot, local engine.State, remote bool) {
	a.changed++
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
	if c != nil {
		a.logsFrozen.Set(nil)
		a.coreLogs.Set(nil)
	}
	previousClient := a.client
	a.client = c
	a.refreshInspection()
	if previousClient != c {
		a.providerItems = nil
	}
	if c != nil {
		ctx, cancel := context.WithCancel(a.background)
		a.streamCancel = cancel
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
		_ = mygo.NewNotification(mygo.NotificationOptions{Title: "YumeBox", Body: "本机内核 · " + string(local.Phase)}).Show()
	}
	a.local.Set(local)
	m := &traffic.Metrics{}
	if !remote && !a.remote.Peek() {
		m.History = a.metrics.Peek().History
	}
	a.remote.Set(remote)
	a.metrics.Set(m)
	a.secret.Set("")
	a.publish(next)
	if previousClient != c && c != nil && a.page.Peek() == "外部资源" {
		a.after(0, func() {
			if a.client == c && a.page.Peek() == "外部资源" && !a.busy.Peek() {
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
	a.data.Set(next)
}
