// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"fmt"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
)

func (a *workspace) prefetch(ctx context.Context, p profile.Profile, cfg storage.Settings) (engine.ProviderReport, error) {
	return a.core.Prefetch(ctx, p, cfg.DisableOverrides, func(current, total int) {
		a.window.Post(func() {
			if ctx.Err() == nil {
				a.task.Set(fmt.Sprintf("预取 Provider · %d / %d", current, total))
			}
		})
	})
}

func (a *workspace) changeLibrary(l profile.Library, updated *profile.Profile, key string) {
	current := a.local.Peek()
	cfg := a.cfg.Peek()
	previous := a.library.Peek()
	active, _ := l.Current()
	old, _ := previous.Current()
	oldKey := a.keys[old.ID]
	activeKey := a.keys[active.ID]
	if updated != nil && updated.ID == active.ID {
		activeKey = key
	}
	if previous.Active != l.Active {
		a.watch.monitor.Manual()
	}
	reload := current.Phase == engine.Running && (l.Active != previous.Active || updated != nil && updated.ID == active.ID)
	a.run("校验并保存配置", func(ctx context.Context) (completion, error) {
		var publish completion
		var err error
		var report engine.ProviderReport
		if updated != nil {
			report, err = a.prefetch(ctx, *updated, cfg)
			if err != nil {
				return nil, err
			}
		}
		if updated != nil && (!reload || updated.ID != l.Active) {
			if _, err = a.core.Verify(ctx, *updated, key, cfg); err != nil {
				return nil, err
			}
		}
		if reload {
			if l.Active == "" {
				err = a.core.Stop()
				state := a.core.Snapshot()
				publish = func() { a.bind(nil, nil, state, false) }
			} else {
				publish, err = a.launch(ctx, active, activeKey, cfg, current.Preview)
			}
			if err != nil {
				return publish, err
			}
		}
		if ctx.Err() != nil && !reload {
			return nil, ctx.Err()
		}
		if err = l.Save(a.db); err != nil {
			if reload {
				undo, e := a.launch(a.background, old, oldKey, cfg, current.Preview)
				return undo, errors.Join(err, e)
			}
			return nil, err
		}
		return func() {
			if publish != nil {
				publish()
			}
			a.library.Set(&l)
			if updated != nil {
				if updated.Encrypted() && key != "" {
					a.keys[updated.ID] = key
				} else {
					delete(a.keys, updated.ID)
				}
			}
			for id := range a.keys {
				if _, exists := l.Find(id); !exists {
					delete(a.keys, id)
				}
			}
			a.form.Set(nil)
			if report.Failed > 0 {
				a.notice.Set(fmt.Sprintf("配置已保存 · %d 个 Provider 预取失败，可在扩展资源中重试", report.Failed))
			} else {
				a.notice.Set("配置已保存")
			}
		}, nil
	})
}

func (a *workspace) update(p profile.Profile) {
	key := a.keys[p.ID]
	lib := a.library.Peek()
	a.run("更新订阅", func(ctx context.Context) (completion, error) {
		fresh, err := profile.Fetch(ctx, p)
		if err != nil {
			return nil, err
		}
		return func() { a.changeLibrary(lib.With(fresh), &fresh, key) }, nil
	})
}
