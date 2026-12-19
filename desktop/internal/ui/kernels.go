// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"

	"github.com/YumeYucca/YumeBox-Desktop/internal/kernel"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) tunAvailable(id string) bool {
	return kernel.DriverFor(id) == kernel.Mihomo && platform.TunAvailable(a.core.Assets)
}

func (a *workspace) kernelLabel() string {
	if state := a.local.Get(); state.Phase == engine.Running {
		return kernel.Label(state.Kernel)
	}
	return kernel.Label(a.cfg.Get().Kernel)
}

func (a *workspace) kernelCard() {
	builds, err := kernel.Catalog()
	revision := ui.NewSignal(0)
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			symbol("atom", 22)
			ui.Text(a.tr("内核管理")).Style(sectionTitle, stretch)
			ui.Text(a.kernelLabel).Style(muted)
			if kernel.FeedEnabled() {
				action(a.tr("刷新"), func() {
					a.run("内核管理", func(ctx context.Context) (completion, error) {
						if err := kernel.RefreshFeed(ctx, a.db.Root); err != nil {
							return nil, err
						}
						return func() { builds, err = kernel.Catalog(); revision.Set(revision.Peek() + 1) }, nil
					})
				}).Disabled(a.busy)
			}
		})
		ui.DynamicOn(revision.Get, func(v int) {
			for _, build := range append([]kernel.Build{{Name: kernel.Bundled, Runtime: kernel.Mihomo}}, builds...) {
				ui.Row().Style(row, s.Height(54)).Children(func() {
					driver := build.Runtime

					color, icon := ocean, "atom"
					if driver == kernel.ClashRS {
						color, icon = violet, "rocket"
					}
					if driver == kernel.MeowRS {
						color, icon = mint, "plane-takeoff"
					}
					ui.Box().Style(s.Height(40), s.Width(40), s.Radius(14), s.Background(color.Alpha(.12)), s.TextColor(color), s.Align(s.Center), s.Justify(s.Center)).Children(func() { symbol(icon, 20) })
					ui.Column().Style(stretch, s.Gap(4)).Children(func() {
						ui.Text(build.Name).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
						desc := a.tr("系统代理") + "  ·  " + a.tr("仅运行内核")
						if driver == kernel.Mihomo {
							desc += "  ·  " + a.tr("热重载")
							if a.tunAvailable(build.ID) {
								desc += "  ·  TUN"
							}
						} else {
							desc += "  ·  " + a.tr("重载时重启内核")
						}
						ui.Text(desc).Style(muted, s.SingleLine(true)).Tooltip(desc)
					})
					if build.ID != "" && !build.Installed(a.db.Root) {
						action(a.tr("下载安装"), func() {
							a.run("下载并校验 "+build.Name, func(ctx context.Context) (completion, error) {
								if err := build.Download(ctx, a.db.Root); err != nil {
									return nil, err
								}
								return func() { revision.Set(v + 1) }, nil
							})
						}).Disabled(a.busy)
						return
					}
					ui.DynamicOn(func() string { return a.cfg.Get().Kernel }, func(selected string) {
						if build.ID == selected {
							ui.Icon(symbols["circle-check-big"]).Style(s.TextColor(accent), s.Width(20), s.Height(20))
							return
						}
						if build.ID != "" {
							action(a.tr("删除"), func() {
								if err := build.Remove(a.db.Root); err != nil {
									a.problem.Set(err.Error())
									return
								}
								revision.Set(v + 1)
							}).Disabled(func() bool { return a.busy.Get() || a.remote.Get() || a.local.Get().Kernel == build.ID })
						}
						label := "启用"
						if build.ID == "" {
							label = "回退至内置"
						}
						primary(a.tr(label), func() { a.switchKernel(build.ID) }).Disabled(func() bool { return a.busy.Get() || a.remote.Get() })
					})
				})
			}
		})
		if err != nil {
			ui.Text(err.Error()).Style(muted)
		}
	})
}

func (a *workspace) switchKernel(id string) {
	if a.busy.Peek() || a.remote.Peek() {
		return
	}
	old := a.preferences()
	if old.Network == platform.Tun && !a.tunAvailable(id) {
		a.problem.Set(a.tr("请先切换到系统代理或仅运行内核"))
		return
	}
	next := old
	next.Kernel = id
	state := a.local.Peek()
	p, ok := a.library.Peek().Current()
	key := a.keys[p.ID]
	a.run("切换内核", func(ctx context.Context) (completion, error) {
		var apply completion
		var err error
		if state.Phase == engine.Running {
			if !ok || p.ID != state.ProfileID {
				return nil, errors.New("请先停止当前内核")
			}
			apply, err = a.launch(ctx, p, key, next, state.Preview)
		} else if ok && (key != "" || !p.Encrypted()) {
			_, err = a.core.Verify(ctx, p, key, next)
		} else {
			_, err = kernel.Resolve(a.db.Root, a.core.Assets, id)
		}
		if err != nil {
			return apply, err
		}
		if err = a.db.Save("settings", next); err != nil {
			if state.Phase == engine.Running {
				undo, recoverErr := a.launch(a.background, p, key, old, state.Preview)
				return undo, errors.Join(err, recoverErr)
			}
			return nil, err
		}
		return func() {
			if apply != nil {
				apply()
			}
			a.cfg.Set(next)
			a.notice.Set(kernel.Label(id))
		}, nil
	})
}
