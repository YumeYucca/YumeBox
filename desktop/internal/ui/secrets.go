// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Use a separate key for each controller origin/path. Editing the address must
// not silently forward a previously retrieved credential to a different host.
func controllerKey(endpoint string) string {
	return fmt.Sprintf("controller-%x", sha256.Sum256([]byte(endpoint)))
}

func (a *workspace) keyActions(key func() string, value *ui.Signal[string]) {
	vault := mygo.Secrets.Service("com.github.yumeyucca.yumebox.desktop")
	act := func(op string) {
		id := key()
		if id == "" {
			a.problem.Set("请先填写有效的地址")
			return
		}
		data := strings.TrimSpace(value.Peek())
		a.run(op, func(ctx context.Context) (completion, error) {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			var err error
			switch op {
			case "存入系统密钥环":
				if data == "" {
					return nil, errors.New("密钥为空")
				}
				err = vault.Set(id, []byte(data))
			case "读取密钥":
				var raw []byte
				raw, err = vault.Get(id)
				data = string(raw)
				clear(raw)
			case "移除密钥":
				err = vault.Delete(id)
				data = ""
			}
			if errors.Is(err, mygo.ErrSecretNotFound) {
				return nil, errors.New("密钥环中没有此项")
			}
			if err != nil {
				return nil, errors.New("系统密钥环不可用或已取消，可手动输入供本次会话使用")
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return func() {
				if key() == id {
					value.Set(data)
					a.notice.Set(op + "成功")
				}
			}, nil
		})
	}
	for _, op := range []string{"读取密钥", "存入系统密钥环", "移除密钥"} {
		action(a.tr(op), func() { act(op) }).Disabled(a.busy)
	}
}
