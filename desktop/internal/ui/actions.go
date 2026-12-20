// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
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
	if a.local.Peek().Preview {
		return
	}
	a.operation("切换模式", func(ctx context.Context, c *controller.Client) error {
		return c.SetMode(ctx, mode)
	})
}

func (a *workspace) navigate(page string) {
	if page == "设置" {
		a.openSettings("")
		return
	}
	a.page.Set(page)
	a.problem.Set("")
	a.notice.Set("")
	if page == "代理" && a.client == nil && a.library.Peek().Active != "" {
		a.start(true)
	}
}
