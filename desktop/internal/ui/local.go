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
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/service"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
)

func (a *workspace) launch(ctx context.Context, p profile.Profile, key string, cfg model.Settings) (completion, error) {
	if p.ID == "" {
		// Standby needs only the private IPC controller.
		cfg.Network = model.CoreOnly
	}
	state, err := a.core.Start(ctx, p, key, cfg)
	if model.UsesTun(state.Mode) || model.UsesTun(cfg.Network) {
		a.update(func() {
			a.serviceChecked = time.Time{}
			a.probeService()
		})
	}
	if state.Phase != engine.Running {
		return func() { a.bind(nil, nil, state, false) }, err
	}
	c, e := controller.NewIPC(state.Endpoint)
	if e != nil {
		var stopErr error
		if err == nil {
			stopErr = a.core.Stop()
			state = a.core.Snapshot()
		}
		return func() { a.bind(nil, nil, state, false) }, errors.Join(err, e, stopErr)
	}
	snap, e := c.Read(ctx)
	if e == nil && state.ProfileID != "" && !state.SkipSelectionRestore {
		e = a.restoreSelections(ctx, c, state.ProfileID, snap)
	}
	if ctx.Err() != nil && err == nil {
		stopErr := a.core.Stop()
		state = a.core.Snapshot()
		return func() { a.bind(nil, nil, state, false) }, errors.Join(ctx.Err(), stopErr)
	}
	return func() {
		a.bind(c, snap, state, false)
		if e != nil {
			a.problem.Set(a.tr("节点刷新失败，请重试") + " · " + e.Error())
		}
	}, err
}

// Keep names from encrypted subscriptions out of the plaintext preferences database.
func selectionKey(profileID, name string) [32]byte {
	return sha256.Sum256([]byte(profileID + "\x00" + name))
}

func (a *workspace) restoreSelections(ctx context.Context, c *controller.Client, profileID string, snap *proxy.Snapshot) error {
	choices, err := a.db.LoadSelections(profileID)
	if err != nil || len(choices) == 0 {
		return err
	}
	for _, name := range snap.Groups {
		group := snap.Proxies[name]
		if !strings.EqualFold(group.Type, "Selector") {
			continue
		}
		target, ok := choices[selectionKey(profileID, name)]
		if !ok || selectionKey(profileID, group.Now) == target {
			continue
		}
		// Subscriptions may have removed a member or converted this group to an automatic one.
		for _, member := range group.All {
			if selectionKey(profileID, string(member)) != target {
				continue
			}
			if err := c.SelectProxy(ctx, name, string(member)); err != nil {
				return err
			}
			group.Now = string(member)
			snap.Proxies[name] = group
			break
		}
	}
	return nil
}

func (a *workspace) start() {
	a.restartAttempts = 0
	a.launchCurrent()
}

func (a *workspace) launchCurrent() {
	a.launchNetwork(a.cfg.Peek().Network, false)
}

func (a *workspace) launchNetwork(mode string, chooseTun bool) {
	a.restartAt = time.Time{}
	if a.activeJob(runtimeChange) != nil || a.remote.Peek() {
		return
	}
	p, _ := a.library.Peek().Current()
	key := a.keys[p.ID]
	cfg := a.cfg.Peek()
	previousMode := cfg.Network
	cfg.Network = mode
	if chooseTun {
		cfg.Overrides.Tun = true
	}
	title := "启动内核"
	scope := runtimeChange
	if a.local.Peek().Phase == engine.Running {
		title = "重新加载配置"
		if mode == model.CoreOnly && model.UsesTun(a.local.Peek().Mode) {
			scope |= stopTask
			title = "正在停止"
		}
	}
	retry := a.restartAttempts > 0
	a.run(scope, title, func(ctx context.Context) (completion, error) {
		if p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		if p.Encrypted() && key == "" {
			return func() {
				if a.showWindow != nil {
					a.showWindow()
				}
				a.edit(p)
				a.problem.Set("请输入 AGE 密钥并保存后启动")
			}, nil
		}
		apply, err := a.launch(ctx, p, key, cfg)
		if retry && err != nil && ctx.Err() == nil && !errors.Is(err, service.ErrElevationCanceled) && !errors.Is(err, service.ErrElevationDenied) {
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
		// Only persist a confirmed transition, never a failed launch or rollback.
		actualMode := mode
		if err == nil {
			if snap := a.core.Snapshot(); snap.Phase == engine.Running && snap.Mode != "" {
				actualMode = snap.Mode
			}
		}
		changed := err == nil && p.ID != "" && (chooseTun || actualMode != previousMode)
		if changed {
			err = a.settingsSvc.SaveNetwork(actualMode)
		}
		return func() {
			if p.Encrypted() {
				a.keys[p.ID] = key
			}
			if apply != nil {
				apply()
			}
			if changed && err == nil {
				a.setNetworkMode(actualMode)
				if chooseTun {
					next := a.cfg.Peek()
					next.Overrides.Tun = true
					a.cfg.Set(next)
					a.scheduleSettingsSave()
				}
			}
		}, err
	})
}

func (a *workspace) setNetworkMode(mode string) {
	if mode != model.CoreOnly {
		a.lastNetwork = mode
	}
	next := a.cfg.Peek()
	next.Network = mode
	a.cfg.Set(next)
}

func (a *workspace) connectMode() string {
	if a.lastNetwork == model.CoreOnly {
		return model.System
	}
	return a.lastNetwork
}

func (a *workspace) stop() {
	a.restartAt = time.Time{}
	a.restartAttempts = 0
	if j := a.activeJob(runtimeTask); j != nil {
		if j.scope&stopTask == 0 {
			a.stopPending = true
			a.cancelJob(j)
		}
		return
	}
	if a.remote.Peek() {
		a.detach()
		return
	}
	a.changeNetwork(model.CoreOnly)
}
