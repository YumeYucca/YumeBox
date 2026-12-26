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

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
)

const offlineAfterMisses = 4

func (a *workspace) tick(now time.Time) {
	if a.background.Err() == nil {
		a.clock.Set(now.Truncate(time.Second))
		if a.pendingLogs != nil {
			a.coreLogs.Set(a.pendingLogs.Drain(a.coreLogs.Peek()))
		}
		a.refreshTray()
		a.refreshServiceIfStale()
		a.applyPendingNetwork()
	}
	if a.background.Err() != nil || a.activeJob(runtimeTask) != nil || a.polling {
		return
	}
	if !a.restartAt.IsZero() {
		if !a.cfg.Peek().Restart || a.remote.Peek() {
			a.restartAt = time.Time{}
		} else if now.After(a.restartAt) && a.activeJob(libraryTask) == nil {
			a.launchCurrent()
			return
		}
	}
	if a.activeJob(libraryTask) == nil && a.form.Peek() == nil && !a.profileDialogOpen.Peek() && !a.remote.Peek() {
		for _, p := range a.library.Peek().Profiles {
			if !p.Due(now) || !now.After(a.nextCheck[p.ID]) {
				continue
			}
			if !p.Encrypted() || a.keys[p.ID] != "" {
				a.nextCheck[p.ID] = now.Add(5 * time.Minute)
				a.updateProfile(p)
				return
			}
			if a.missingKey == nil || !a.missingKey[p.ID] {
				a.nextCheck[p.ID] = now.Add(5 * time.Minute)
				a.tryAutoUpdateEncrypted(p)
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
			next.Compare(previous, time.Now())
			if !previous.Sampled.IsZero() {
				_ = a.db.RecordTraffic(source, max(0, next.UploadTotal-previous.UploadTotal), max(0, next.DownloadTotal-previous.DownloadTotal))
			}
			if history, hErr := a.db.History(source, 1); hErr == nil {
				next.History = history
			} else {
				next.History = previous.History
			}
		}
		if a.background.Err() != nil {
			return
		}
		a.update(func() {
			a.polling = false
			if gen != a.changed || a.activeJob(runtimeTask) != nil {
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
					a.tray.SetToolTip("YumeBox · ↑ " + traffic.FormatBytes(next.Up) + "/s   ↓ " + traffic.FormatBytes(next.Down) + "/s")
				}
				return
			}
			if reachable {
				a.failures = 0
				return
			}
			a.failures++
			if remote && a.failures >= offlineAfterMisses {
				a.bind(nil, nil, state, true)
				a.controllerError.Set("无法连接，请确认控制器已启动并检查地址")
			}
		})
	}()
}

func (a *workspace) tryAutoUpdateEncrypted(p profile.Profile) {
	a.workers.Go(func() {
		ctx, cancel := context.WithTimeout(a.background, 4*time.Second)
		defer cancel()
		stored, err := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID))
		if a.background.Err() != nil {
			return
		}
		a.update(func() {
			if a.background.Err() != nil {
				return
			}
			if err != nil || stored == "" {
				if a.missingKey == nil {
					a.missingKey = map[string]bool{}
				}
				a.missingKey[p.ID] = true
				return
			}
			a.keys[p.ID] = stored
			delete(a.missingKey, p.ID)
			if a.activeJob(libraryTask) == nil && a.form.Peek() == nil && !a.profileDialogOpen.Peek() && !a.remote.Peek() {
				if current, ok := a.library.Peek().Find(p.ID); ok && current.Due(time.Now()) {
					a.updateProfile(current)
				}
			}
		})
	})
}

func (a *workspace) closeConnection(id string) {
	c := a.client
	if c == nil || a.connFrozen.Peek() != nil || a.connKind.Peek() != 0 {
		return
	}
	a.run(connectionTask, "关闭连接", func(ctx context.Context) (completion, error) {
		return nil, c.CloseConnection(ctx, id)
	})
}
