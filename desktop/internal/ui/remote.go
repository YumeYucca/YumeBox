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
)

// The active profile and port belong to the live process, not the next launch defaults.
type pausedLocal struct {
	profileID string
	settings  model.Settings
}

func (a *workspace) attachRemote() {
	a.restartAt = time.Time{}
	address := a.address.Peek()
	provided := a.secret.Peek()
	c, err := controller.New(address, provided)
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	local := a.local.Peek()
	resume := a.resume
	if local.Phase == engine.Running {
		cfg := a.cfg.Peek()
		cfg.Network, cfg.Port = local.Mode, local.Port
		resume = &pausedLocal{profileID: local.ProfileID, settings: cfg}
	}
	a.run(runtimeChange, "正在验证后端", func(ctx context.Context) (completion, error) {
		secret := provided
		if secret == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.ControllerKey(c.Endpoint())); e == nil {
				secret = stored
			}
		}
		client := c
		if secret != provided {
			var newErr error
			client, newErr = controller.New(address, secret)
			if newErr != nil {
				return nil, newErr
			}
		}
		next, err := client.Read(ctx)
		if err != nil {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err = a.core.Stop(); err != nil {
			st := a.core.Snapshot()
			return func() { a.bind(nil, nil, st, false) }, err
		}
		state := a.core.Snapshot()
		return func() {
			if a.stopPending {
				a.bind(nil, nil, state, false)
				return
			}
			if a.address.Peek() == address && a.secret.Peek() == provided {
				a.secret.Set("")
			}
			a.bind(client, next, state, true)
			a.resume = resume
			a.page.Set("代理")
		}, nil
	})
}

func (a *workspace) detach() {
	if !a.remote.Peek() || a.activeJob(runtimeChange) != nil {
		return
	}
	a.bind(nil, nil, a.local.Peek(), false)
	paused := a.resume
	a.resume = nil
	if paused == nil {
		return
	}
	lib := *a.library.Peek()
	p, ok := lib.Find(paused.profileID)
	if paused.profileID == "" {
		p, ok = lib.Current()
		if ok {
			paused.settings = a.cfg.Peek()
		}
	} else if !ok {
		a.problem.Set("原本机配置已删除，请选择配置后启动")
		return
	}
	key := a.keys[p.ID]
	a.run(runtimeChange, "恢复暂停的本机配置", func(ctx context.Context) (completion, error) {
		if p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		if p.Encrypted() && key == "" {
			return nil, errors.New("恢复原本机配置需要 AGE 密钥")
		}
		publish, err := a.launch(ctx, p, key, paused.settings)
		if err != nil {
			return publish, err
		}
		if ok && lib.Active != p.ID {
			lib.Active = p.ID
			if err = lib.Validate(); err == nil {
				err = a.db.SaveProfiles(lib)
			}
			if err != nil {
				stopErr := a.core.Stop()
				state := a.core.Snapshot()
				return func() { a.bind(nil, nil, state, false) }, errors.Join(err, stopErr)
			}
		}
		return func() {
			if p.Encrypted() && key != "" {
				a.keys[p.ID] = key
			}
			publish()
			a.library.Set(&lib)
		}, nil
	})
}
