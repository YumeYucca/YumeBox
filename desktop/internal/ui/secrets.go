// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"strings"
)

func (a *workspace) keyActions(pal *palette, key func() string, value *Signal[string]) {
	scope := controllerKeyTask
	if value != a.secret {
		scope = draftTask
	}
	act := func(op string) {
		id := key()
		if id == "" {
			a.problem.Set("请先填写有效的地址")
			return
		}
		original := value.Peek()
		data := strings.TrimSpace(original)
		a.run(scope, op, func(ctx context.Context) (completion, error) {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			switch op {
			case "存入系统密钥环":
				if err := a.secrets.Set(ctx, id, data); err != nil {
					return nil, err
				}
			case "读取密钥":
				raw, err := a.secrets.Get(ctx, id)
				if err != nil {
					return nil, err
				}
				data = raw
			case "移除密钥":
				if err := a.secrets.Delete(ctx, id); err != nil {
					return nil, err
				}
				data = ""
			}
			return func() {
				if key() == id && value.Peek() == original {
					value.Set(data)
					a.notice.Set(op + "成功")
				}
			}, nil
		})
	}
	for _, op := range []string{"读取密钥", "存入系统密钥环", "移除密钥"} {
		b := actionBtn("key-"+op, a.tr(op), pal).Disabled(a.blocked(scope))
		b.OnClick(func() {
			act(op)
		})
	}
}
