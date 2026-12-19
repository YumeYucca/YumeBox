// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"

	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"
)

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
	if a.local.Peek().AccessMode != "" && mode != "rule" {
		a.problem.Set("TUN 应用分流需要规则模式，请先在网络设置中关闭名单并重载")
		return
	}
	if a.local.Peek().Preview {
		return
	}
	a.operation("切换模式", func(ctx context.Context, c *controller.Client) error {
		return c.SetMode(ctx, mode)
	})
}

func (a *workspace) navigate(page string) {
	a.page.Set(page)
	a.problem.Set("")
	a.notice.Set("")
	if page == "代理" && a.client == nil && a.library.Peek().Active != "" {
		a.start(true)
	}
}
