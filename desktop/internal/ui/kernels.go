// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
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

func (a *workspace) kernelPage(c *ui.Context, pal *palette) {
	current := a.cfg.Get().Kernel
	settingsGroup(c, pal, a.tr("内核管理"), a.kernelLabel(), func() {
		for _, branch := range model.KernelBranches() {
			branch := branch
			desc := a.tr("系统代理") + "  ·  " + a.tr("仅运行内核") + "  ·  " + a.tr("热重载")
			if a.tunAvailable(branch) {
				desc += "  ·  TUN"
			}
			settingRow(c, pal, a.kernels.Label(branch), desc, func() {
				if branch == current {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, checkIcon).Size(15, 15).TextColor(pal.accent)
						ui.Text(c, a.tr("当前内核")).FontSize(12.5).TextColor(pal.textMuted)
					})
					return
				}
				b := primaryBtn(c, "kernel-"+branch, a.tr("启用"), pal).Disabled(a.busy.Get() || a.remote.Get())
				if b.Clicked() {
					a.switchKernel(branch)
				}
			})
		}
	})
}

func (a *workspace) switchKernel(id string) {
	if a.busy.Peek() || a.remote.Peek() {
		return
	}
	old := a.preferences()
	if old.Network == model.Tun && !a.tunAvailable(id) {
		a.problem.Set(a.tr("请先切换到系统代理或仅运行内核"))
		return
	}
	state := a.local.Peek()
	p, ok := a.library.Peek().Current()
	key := a.keys[p.ID]
	a.run("切换内核", func(ctx context.Context) (completion, error) {
		if ok && p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		apply, next, err := a.kernels.Switch(ctx, a.background, a.root, a.db, a.core, func(ctx context.Context, p model.Profile, key string, settings model.Settings, preview bool) (func(), error) {
			return a.launch(ctx, p, key, settings, preview)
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
			a.cfg.Set(next)
			a.settings.toast = a.kernels.Label(id)
			a.invalidate()
		}, nil
	})
}
