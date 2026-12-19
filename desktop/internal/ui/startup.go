// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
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
				a.window.Post(func() { a.tick(now) })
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
	if !ok || a.core.Proxy.Pending() {
		return
	}
	if !cfg.UpdateOnStart || !p.Remote() || p.Encrypted() {
		if cfg.AutoStart {
			a.launchCurrent(false)
		}
		return
	}
	lib := a.library.Peek()
	a.run("更新当前订阅", func(ctx context.Context) (completion, error) {
		fresh, err := profile.Fetch(ctx, p)
		if err == nil {
			_, err = a.prefetch(ctx, fresh, cfg)
		}
		if err == nil {
			_, err = a.core.Verify(ctx, fresh, "", cfg)
		}
		var updated profile.Library
		if err == nil {
			updated = lib.With(fresh)
			err = updated.Save(a.db)
		}
		if ctx.Err() != nil && err != nil {
			return nil, ctx.Err()
		}
		return func() {
			if err == nil {
				a.library.Set(&updated)
			}
			if cfg.AutoStart {
				a.launchCurrent(false)
			}
		}, err
	})
}
