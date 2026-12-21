// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/traffic"
)

// RuntimeRemoteSwitch.kt detaches after four consecutive misses.
const detachAfterMisses = 4

func (a *workspace) startMemory(ctx context.Context, c *controller.Client) {
	publish := func(bytes int64) {
		a.update(func() {
			if ctx.Err() == nil {
				a.coreMemory.Set(bytes)
			}
		})
	}
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		for ctx.Err() == nil {
			received := false
			_ = c.StreamMemory(ctx, func(bytes int64) {
				received = true
				publish(bytes)
			})
			// An optional endpoint may be absent on remote controllers.
			if ctx.Err() != nil || !received {
				return
			}
			publish(0)
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
}

func (a *workspace) tick(now time.Time) {
	if a.background.Err() == nil {
		a.clock.Set(now.Truncate(time.Second))
		a.refreshTray()
		a.refreshServiceIfStale()
	}
	if a.background.Err() != nil || a.busy.Peek() || a.polling {
		return
	}
	if !a.restartAt.IsZero() {
		if !a.cfg.Peek().Restart || a.remote.Peek() {
			a.restartAt = time.Time{}
		} else if now.After(a.restartAt) {
			a.launchCurrent()
			return
		}
	}
	if a.form.Peek() == nil && !a.remote.Peek() {
		for _, p := range a.library.Peek().Profiles {
			if p.Due(now) && now.After(a.nextCheck[p.ID]) && (!p.Encrypted() || a.keys[p.ID] != "") {
				a.nextCheck[p.ID] = now.Add(5 * time.Minute)
				a.updateProfile(p)
				return
			}
		}
	}
	c := a.client
	if c == nil {
		return
	}
	gen := a.changed
	previous := a.metrics.Peek()
	remote := a.remote.Peek()
	source := "local"
	if remote {
		source = c.Endpoint()
	}
	a.polling = true
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		ctx, cancel := context.WithTimeout(a.background, 4*time.Second)
		defer cancel()
		state := a.core.Snapshot()
		next := &traffic.Metrics{}
		err := c.Connections(ctx, next)
		reachable := err == nil
		if remote && !reachable && ctx.Err() == nil {
			reachable = c.Reachable(ctx)
		}
		if err == nil {
			next.Compare(previous)
			if !previous.Sampled.IsZero() {
				_ = a.db.RecordTraffic(source, max(0, next.UploadTotal-previous.UploadTotal), max(0, next.DownloadTotal-previous.DownloadTotal))
			}
			next.History, _ = a.db.History(source, 365)
		}
		if a.background.Err() != nil {
			return
		}
		a.update(func() {
			a.polling = false
			if gen != a.changed {
				return
			}
			if !remote && state.Phase == engine.Failed {
				a.bind(nil, nil, state, false)
				a.scheduleRestart()
				if a.restartAt.IsZero() {
					a.problem.Set("内核已退出，请检查配置并重新启动")
				}
				return
			}
			if err == nil {
				a.failures = 0
				a.metrics.Set(next)
				if a.tray != nil {
					a.tray.SetToolTip("YumeBox · ↑ " + formatBytes(next.Up) + "/s   ↓ " + formatBytes(next.Down) + "/s")
				}
				return
			}
			if reachable {
				a.failures = 0
				return
			}
			a.failures++
			if remote && !a.busy.Peek() && a.failures >= detachAfterMisses {
				a.detach()
				a.problem.Set("远端连续失联，已退出远程控制")
			}
		})
	}()
}

func (a *workspace) closeConnection(id string) {
	c := a.client
	if c == nil {
		return
	}
	a.run("关闭连接", func(ctx context.Context) (completion, error) {
		return nil, c.CloseConnection(ctx, id)
	})
}
