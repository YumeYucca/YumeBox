// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
)

// The active profile and port belong to the live process, not the next launch defaults.
type pausedLocal struct {
	profileID string
	settings  storage.Settings
}

func (a *workspace) attachRemote() {
	a.restartAt = time.Time{}
	c, err := controller.New(a.address.Peek(), a.secret.Peek())
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	local := a.local.Peek()
	resume := a.resume
	if local.Phase == engine.Running && !local.Preview {
		cfg := a.cfg.Peek()
		cfg.Network, cfg.Port = local.Mode, local.Port
		resume = &pausedLocal{profileID: local.ProfileID, settings: cfg}
	}
	a.run("正在验证后端", func(ctx context.Context) (completion, error) {
		next, err := c.Read(ctx)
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
		return func() { a.bind(c, next, state, true); a.resume = resume; a.page.Set("代理") }, nil
	})
}

func (a *workspace) detach() {
	if a.cancel != nil {
		a.cancel()
	}
	a.bind(nil, nil, a.local.Peek(), false)
	paused := a.resume
	a.resume = nil
	if paused == nil {
		return
	}
	lib := *a.library.Peek()
	p, ok := lib.Find(paused.profileID)
	if !ok {
		a.problem.Set("原本机配置已删除，请选择配置后启动")
		return
	}
	key := a.keys[p.ID]
	if p.Encrypted() && key == "" {
		a.problem.Set("恢复原本机配置需要 AGE 密钥")
		return
	}
	restore := func() {
		a.run("恢复暂停的本机配置", func(ctx context.Context) (completion, error) {
			publish, err := a.launch(ctx, p, key, paused.settings, false)
			if err != nil {
				return publish, err
			}
			if lib.Active != p.ID {
				lib.Active = p.ID
				if err = lib.Save(a.db); err != nil {
					stopErr := a.core.Stop()
					state := a.core.Snapshot()
					return func() { a.bind(nil, nil, state, false) }, errors.Join(err, stopErr)
				}
			}
			return func() { publish(); a.library.Set(&lib) }, nil
		})
	}
	if a.busy.Peek() {
		a.afterCancel = restore
		return
	}
	restore()
}
