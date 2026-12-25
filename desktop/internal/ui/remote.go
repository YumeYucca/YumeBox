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
	"errors"
	"time"

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
)

// Preserve the actual network switches, not a stale copy of the form.
type pausedLocal struct {
	profileID string
	network   string
}

func (a *workspace) controllerAddressChanged() {
	cfg := a.cfg.Peek()
	endpoint := ""
	if c, err := controller.New(a.address.Peek(), ""); err == nil {
		endpoint = c.Endpoint()
	}
	switched := cfg.ControllerAddress != endpoint
	if switched {
		// Never send the previous controller's key to a new endpoint.
		a.secretEdited = false
		a.secret.Set("")
		cfg.ControllerAddress = endpoint
		a.cfg.Set(cfg)
	}
	a.controllerChanged()
	if switched && endpoint != "" {
		gen := a.controllerGen
		a.workers.Go(func() {
			ctx, cancel := context.WithTimeout(a.background, 2*time.Second)
			defer cancel()
			stored, err := a.secrets.Get(ctx, secretsvc.ControllerSecretKey(endpoint))
			if err != nil || stored == "" || a.background.Err() != nil {
				return
			}
			a.update(func() {
				if a.background.Err() != nil || gen != a.controllerGen || a.secretEdited || a.secret.Peek() != "" {
					return
				}
				a.secret.Set(stored)
				if a.remote.Peek() {
					a.controllerChanged()
				}
			})
		})
	}
}

func (a *workspace) controllerSecretChanged() {
	a.secretEdited = true
	a.secretLoaded = a.cfg.Peek().ControllerAddress
	a.controllerChanged()
}

func (a *workspace) loadControllerSecret() {
	endpoint := a.cfg.Peek().ControllerAddress
	if endpoint == "" || a.secretEdited || a.secret.Peek() != "" || a.secretLoaded == endpoint {
		return
	}
	a.secretLoaded = endpoint
	gen := a.controllerGen
	a.workers.Go(func() {
		ctx, cancel := context.WithTimeout(a.background, 2*time.Second)
		defer cancel()
		stored, err := a.secrets.Get(ctx, secretsvc.ControllerSecretKey(endpoint))
		if err != nil || stored == "" || a.background.Err() != nil {
			return
		}
		a.update(func() {
			if a.background.Err() != nil || gen != a.controllerGen || a.secretEdited || a.secret.Peek() != "" || a.cfg.Peek().ControllerAddress != endpoint {
				return
			}
			a.secret.Set(stored)
		})
	})
}

func (a *workspace) controllerChanged() {
	a.controllerGen++
	gen := a.controllerGen
	a.scheduleSettingsSave()
	// Stop reads and writes to the old target immediately, even while the
	// replacement address is incomplete or its secret is still being typed.
	if a.remote.Peek() && (a.client != nil || a.activeJob(remoteTask) != nil) {
		a.bind(nil, nil, a.local.Peek(), true)
	}
	if a.cfg.Peek().ControllerAddress == "" {
		a.controllerError.Set("请输入完整的 HTTP 或 HTTPS 控制器地址，地址中请勿包含密钥")
		return
	}
	a.controllerError.Set("")
	if a.remote.Peek() {
		a.after(400*time.Millisecond, func() {
			if gen == a.controllerGen && a.remote.Peek() && a.background.Err() == nil {
				a.attachRemote()
			}
		})
	}
}

func (a *workspace) attachRemote() {
	a.controllerGen++
	a.controllerError.Set("")
	client, err := controller.New(a.address.Peek(), a.secret.Peek())
	if err != nil {
		a.controllerError.Set(err.Error())
		return
	}
	local := a.local.Peek()
	initial := !a.remote.Peek()
	scope := remoteTask
	if initial {
		scope |= runtimeChange
	}
	a.run(scope, "正在连接外部控制器", func(ctx context.Context) (completion, error) {
		next, err := client.Read(ctx)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			return func() { a.controllerError.Set(err.Error()) }, nil
		}
		state := local
		if initial && local.Phase == engine.Running {
			err = a.core.Stop()
			state = a.core.Snapshot()
			if err != nil {
				return func() { a.bind(nil, nil, state, false) }, err
			}
		}
		return func() {
			if a.stopPending {
				a.bind(nil, nil, state, false)
				return
			}
			if initial && local.Phase == engine.Running {
				a.resume = &pausedLocal{profileID: local.ProfileID, network: local.Mode}
			}
			a.restartAt = time.Time{}
			a.bind(client, next, state, true)
			if initial {
				a.scheduleSettingsSave()
			}
		}, nil
	})
}

func (a *workspace) detach() {
	if !a.remote.Peek() || a.activeJob(runtimeChange) != nil {
		return
	}
	a.controllerGen++
	a.controllerError.Set("")
	a.bind(nil, nil, a.local.Peek(), false)
	a.scheduleSettingsSave()
	paused := a.resume
	a.resume = nil
	if paused == nil {
		// A session opened in controller mode has no paused local instance.
		a.launchCurrent()
		return
	}
	previous := a.library.Peek()
	lib := *previous
	cfg := a.cfg.Peek()
	p, ok := lib.Find(paused.profileID)
	if paused.profileID == "" {
		p, ok = lib.Current()
	} else if !ok {
		a.problem.Set("原本机配置已删除，请选择配置后启动")
		return
	} else {
		cfg.Network = paused.network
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
		publish, err := a.launch(ctx, p, key, cfg)
		if err != nil {
			return publish, err
		}
		if ok && lib.Active != p.ID {
			lib.Active = p.ID
			if err = a.db.SaveProfiles(*previous, lib); err != nil {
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
