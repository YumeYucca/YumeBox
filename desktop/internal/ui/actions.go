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
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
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
	if page == "设置" || page == "关于" {
		target := ""
		if page == "关于" {
			target = "about"
		}
		a.after(0, func() { a.openSettings(target) })
		return
	}
	page = mainPages[mainPageIndex(page)]
	a.onHome.Store(page == "首页")
	a.page.Set(page)
	a.emptyAnims = nil
	a.problem.Set("")
	a.notice.Set("")
	if page == "资源" {
		a.after(0, func() {
			if a.page.Peek() == "资源" && a.client != nil && a.activeJob(providerTask) == nil {
				a.refreshProviders(nil)
			}
		})
	}
}
