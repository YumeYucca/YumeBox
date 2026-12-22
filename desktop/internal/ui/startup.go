// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	secretsvc "github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/profile"
)

func assetsDir() string {
	path, _ := os.Executable()
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" {
		return filepath.Join(filepath.Dir(dir), "Resources")
	}
	return dir
}

func (a *workspace) ticks() {
	a.workers.Add(1)
	ticker := time.NewTicker(time.Second)
	go func() {
		defer ticker.Stop()
		defer a.workers.Done()
		for {
			select {
			case <-a.background.Done():
				return
			case now := <-ticker.C:
				events := a.core.Events()
				a.update(func() {
					a.events.Set(events)
					a.tick(now)
				})
			}
		}
	}()
}

func (a *workspace) scheduleRestart() {
	if a.cfg.Peek().Restart && a.restartAttempts < 3 && !a.remote.Peek() {
		a.restartAttempts++
		a.restartAt = time.Now().Add(time.Second * time.Duration(1<<a.restartAttempts))
		a.notice.Set(fmt.Sprintf("内核意外退出，即将重试 %d/3", a.restartAttempts))
	}
}

func (a *workspace) startup() {
	cfg := a.cfg.Peek()
	p, ok := a.library.Peek().Current()
	if !ok || a.host.ProxyPending() {
		return
	}
	if !cfg.UpdateOnStart || !p.Remote() {
		if cfg.AutoStart {
			a.launchCurrent()
		}
		return
	}
	lib := a.library.Peek()
	key := a.keys[p.ID]
	a.run("更新当前订阅", func(ctx context.Context) (completion, error) {
		if p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		if p.Encrypted() && key == "" {
			return func() {
				if cfg.AutoStart {
					a.launchCurrent()
				}
			}, nil
		}
		fresh, err := profile.Fetch(ctx, p, cfg.UserAgent)
		if err == nil {
			_, err = a.prefetch(ctx, fresh, cfg)
		}
		if err == nil {
			_, err = a.core.Verify(ctx, fresh, key, cfg)
		}
		var updated profile.Library
		if err == nil {
			updated = lib.With(fresh)
			if err = updated.Validate(); err == nil {
				err = a.db.SaveProfiles(updated)
			}
		}
		if ctx.Err() != nil && err != nil {
			return nil, ctx.Err()
		}
		return func() {
			if p.Encrypted() && key != "" {
				a.keys[p.ID] = key
			}
			if err == nil {
				a.library.Set(&updated)
			}
			if cfg.AutoStart {
				a.launchCurrent()
			}
		}, err
	})
}
