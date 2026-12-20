// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
)

func (a *workspace) prefetch(ctx context.Context, p profile.Profile, cfg model.Settings) (engine.ProviderReport, error) {
	if strings.TrimSpace(p.UserAgent) == "" {
		p.UserAgent = profile.ResolveUserAgent(cfg.UserAgent)
	}
	return a.core.Prefetch(ctx, p, cfg.DisableOverrides, func(current, total int) {
		a.update(func() {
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
		if err = l.Validate(); err == nil {
			err = a.db.SaveProfiles(l)
		}
		if err != nil {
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

func (a *workspace) updateProfile(p profile.Profile) {
	key := a.keys[p.ID]
	lib := a.library.Peek()
	userAgent := a.cfg.Peek().UserAgent
	a.run("更新订阅", func(ctx context.Context) (completion, error) {
		if p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		fresh, err := profile.Fetch(ctx, p, userAgent)
		if err != nil {
			return nil, err
		}
		return func() {
			if p.Encrypted() && key != "" {
				a.keys[p.ID] = key
			}
			a.changeLibrary(lib.With(fresh), &fresh, key)
		}, nil
	})
}
