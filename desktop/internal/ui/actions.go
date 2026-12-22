// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
)

const switchModeTask = "切换模式"

func (a *workspace) operation(label string, fn func(context.Context, *controller.Client) error) {
	c := a.client
	if c == nil {
		return
	}
	a.run(label, func(ctx context.Context) (completion, error) {
		if fn != nil {
			if err := fn(ctx, c); err != nil {
				return nil, err
			}
		}
		next, err := c.Read(ctx)
		if err != nil {
			return nil, err
		}
		return func() {
			if c == a.client {
				a.publish(next)
			}
		}, nil
	})
}

func (a *workspace) mode(mode string) {
	a.operation(switchModeTask, func(ctx context.Context, c *controller.Client) error {
		return c.SetMode(ctx, mode)
	})
}

func (a *workspace) navigate(page string) {
	if page == "设置" {
		a.after(0, func() { a.openSettings("") })
		return
	}
	switch page {
	case "首页", "代理", "配置", "外部资源", "规则", "连接", "运行日志":
	default:
		page = "首页"
	}
	a.page.Set(page)
	a.emptyAnims = nil
	a.problem.Set("")
	a.notice.Set("")
	if page == "外部资源" {
		a.after(0, func() {
			if a.page.Peek() == "外部资源" && a.client != nil && !a.busy.Peek() {
				a.refreshProviders(nil)
			}
		})
	}
}
