// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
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

func (a *workspace) kernelPage(pal *palette) {
	current := a.cfg.Get().Kernel
	settingsGroup(pal, "", a.kernelLabel(), func() {
		for _, branch := range model.KernelBranches() {
			branch := branch
			settingRow(pal, a.kernels.Label(branch), "", func() {
				if branch == current {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Icon(checkIcon).Style(s.Width(15), s.Height(15), s.TextColor(pal.accent))
						ui.Text(a.tr("当前")).Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
					})
					return
				}
				b := primaryBtn("kernel-"+branch, a.tr("启用"), pal).Disabled(func() bool { return a.busy.Get() || a.remote.Get() })
				b.OnClick(func() {
					a.switchKernel(branch)
				})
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
