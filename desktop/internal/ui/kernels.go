// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/model"
)

func (a *workspace) tunAvailable(id string) bool {
	return a.kernels.TunAvailable(id)
}

func (a *workspace) kernelLabel() string {
	if state := a.local.Get(); state.Phase == engine.Running {
		return a.kernels.Label(state.Kernel)
	}
	return a.kernels.Label(a.cfg.Get().Kernel)
}

func (a *workspace) confirmSwitchKernel(id string) {
	if a.conflict(runtimeChange) || a.remote.Peek() {
		return
	}
	old := a.preferences()
	if model.UsesTun(old.Network) && !a.tunAvailable(id) {
		a.settings.toast.Set(a.tr("请先切换到系统代理或仅运行内核"))
		return
	}
	detail := a.kernelLabel() + " → " + a.kernels.Label(id)
	if a.local.Peek().Phase == engine.Running {
		detail += "\n" + a.tr("切换内核会重启当前运行中的内核。")
	}
	a.settings.confirm = &confirmation{
		open:   true,
		title:  a.tr("切换内核"),
		detail: detail,
		action: a.tr("切换"),
		run:    func() { a.switchKernel(id) },
	}
	a.invalidate()
}

func (a *workspace) switchKernel(id string) {
	if a.conflict(runtimeChange) || a.remote.Peek() {
		return
	}
	old := a.preferences()
	if model.UsesTun(old.Network) && !a.tunAvailable(id) {
		a.problem.Set(a.tr("请先切换到系统代理或仅运行内核"))
		return
	}
	state := a.local.Peek()
	p, ok := a.library.Peek().Current()
	key := a.keys[p.ID]
	a.run(runtimeChange, "切换内核", func(ctx context.Context) (completion, error) {
		if ok && p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		apply, next, err := a.kernels.Switch(ctx, a.background, a.root, a.db, a.core, func(ctx context.Context, p model.Profile, key string, settings model.Settings) (func(), error) {
			return a.launch(ctx, p, key, settings)
		}, old, id, p, ok, key, state, state.Phase == engine.Running)
		if err != nil {
			return apply, err
		}
		return func() {
			if ok && p.Encrypted() && key != "" {
				a.keys[p.ID] = key
			}
			if apply != nil {
				apply()
			}
			current := a.preferences()
			current.Kernel = next.Kernel
			a.cfg.Set(current)
			if current != next {
				a.scheduleSettingsSave()
			}
			a.notice.Set(a.kernels.Label(id))
		}, nil
	})
}
