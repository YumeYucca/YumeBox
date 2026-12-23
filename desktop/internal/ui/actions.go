// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/proxy"
)

const switchModeTask = "切换模式"

func (a *workspace) operation(label string, change func(context.Context, *controller.Client) error, confirm func(*proxy.Snapshot) (completion, error)) {
	c := a.client
	if c == nil {
		return
	}
	a.run(snapshotTask, label, func(ctx context.Context) (completion, error) {
		if change != nil {
			if err := change(ctx, c); err != nil {
				return nil, err
			}
		}
		next, err := c.Read(ctx)
		if err != nil {
			return nil, err
		}
		var apply completion
		if confirm != nil {
			apply, err = confirm(next)
		}
		return func() {
			if c == a.client {
				if apply != nil {
					apply()
				}
				a.publish(next)
			}
		}, err
	})
}

func (a *workspace) mode(mode string) {
	local := !a.remote.Peek()
	a.operation(switchModeTask, func(ctx context.Context, c *controller.Client) error {
		return c.SetMode(ctx, mode)
	}, func(next *proxy.Snapshot) (completion, error) {
		if !local || !strings.EqualFold(next.Mode, mode) {
			return nil, nil
		}
		if err := a.settingsSvc.SaveRoutingMode(mode); err != nil {
			return nil, err
		}
		return func() {
			cfg := a.cfg.Peek()
			cfg.RoutingMode = mode
			a.cfg.Set(cfg)
		}, nil
	})
}

func (a *workspace) navigate(page string) {
	if page == "设置" {
		a.after(0, func() { a.openSettings("") })
		return
	}
	page = mainPages[mainPageIndex(page)].title
	a.page.Set(page)
	a.emptyAnims = nil
	a.problem.Set("")
	a.notice.Set("")
	if page == "外部资源" {
		a.after(0, func() {
			if a.page.Peek() == "外部资源" && a.client != nil && a.activeJob(providerTask) == nil {
				a.refreshProviders(nil)
			}
		})
	}
}
