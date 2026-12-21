// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
)

func (a *workspace) launch(ctx context.Context, p profile.Profile, key string, cfg model.Settings) (completion, error) {
	state, err := a.core.Start(ctx, p, key, cfg)
	if state.Phase != engine.Running {
		return func() { a.bind(nil, nil, state, false) }, err
	}
	c, e := controller.Open(state.Endpoint, state.Secret)
	if e != nil {
		return nil, e
	}
	snap, e := c.Read(ctx)
	if ctx.Err() != nil && err == nil {
		stopErr := a.core.Stop()
		state = a.core.Snapshot()
		return func() { a.bind(nil, nil, state, false) }, errors.Join(ctx.Err(), stopErr)
	}
	return func() {
		a.bind(c, snap, state, false)
		if e != nil {
			a.problem.Set("节点刷新失败，请重试")
		}
	}, err
}

func (a *workspace) start() {
	a.restartAttempts = 0
	a.launchCurrent()
}

func (a *workspace) launchCurrent() {
	a.launchNetwork(a.cfg.Peek().Network)
}

func (a *workspace) launchNetwork(mode string) {
	a.restartAt = time.Time{}
	if a.busy.Peek() || a.remote.Peek() {
		return
	}
	p, ok := a.library.Peek().Current()
	if !ok {
		a.edit(profile.New(""))
		return
	}
	key := a.keys[p.ID]
	cfg := a.cfg.Peek()
	previousMode := cfg.Network
	cfg.Network = mode
	title := "启动内核"
	if a.local.Peek().Phase == engine.Running {
		title = "重新加载配置"
	}
	retry := a.restartAttempts > 0
	a.run(title, func(ctx context.Context) (completion, error) {
		if p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		if p.Encrypted() && key == "" {
			return func() {
				a.edit(p)
				a.problem.Set("请输入 AGE 密钥并保存后启动")
			}, nil
		}
		if mode == model.Tun {
			if err := a.ensureServiceForTun(ctx); err != nil {
				return nil, err
			}
		}
		apply, err := a.launch(ctx, p, key, cfg)
		if retry && err != nil && ctx.Err() == nil {
			return func() {
				if p.Encrypted() {
					a.keys[p.ID] = key
				}
				if apply != nil {
					apply()
				}
				a.scheduleRestart()
			}, err
		}
		return func() {
			if p.Encrypted() {
				a.keys[p.ID] = key
			}
			if apply != nil {
				apply()
			}
			// Keep the last working preference if launch failed or rolled back.
			if err == nil && mode != previousMode && a.activeNetwork() == mode {
				next := a.cfg.Peek()
				next.Network = mode
				a.cfg.Set(next)
				a.scheduleSettingsSave()
			}
		}, err
	})
}

func (a *workspace) stop() {
	a.restartAt = time.Time{}
	a.restartAttempts = 0
	if a.busy.Peek() {
		if a.cancel != nil {
			a.cancel()
		}
		return
	}
	if a.remote.Peek() {
		a.detach()
		return
	}
	a.run("正在停止", func(ctx context.Context) (completion, error) {
		err := a.core.Stop()
		state := a.core.Snapshot()
		return func() { a.bind(nil, nil, state, false) }, err
	})
}
