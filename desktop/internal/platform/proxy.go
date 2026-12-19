// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const System = "系统代理"
const CoreOnly = "仅运行内核"

type Setting struct{ Group, Key, Old, Applied string }
type Lease struct {
	Backend string
	Changes []Setting
}
type Proxy struct{ Root string }

func (p Proxy) path() string  { return filepath.Join(p.Root, "proxy-lease.json") }
func (p Proxy) Pending() bool { _, err := os.Stat(p.path()); return err == nil }
func command(ctx context.Context, program string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, program, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s 执行失败 · %w", program, err)
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}

const missing = "__YUMEBOX_ABSENT__"

func (p Proxy) Apply(ctx context.Context, port int) error {
	if port < 1 || port > 65535 {
		return errors.New("无效的混合端口")
	}
	l, err := systemLease(ctx, port)
	if err != nil {
		return err
	}
	for i, c := range l.Changes {
		l.Changes[i].Old, err = l.read(ctx, c)
		if err != nil {
			return err
		}
	}
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(p.path(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errors.New("请先恢复上次的系统代理设置")
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(p.path())
		return err
	}
	for _, c := range l.Changes {
		if ctx.Err() != nil {
			err = ctx.Err()
			break
		}
		if c.Applied == c.Old {
			continue
		}
		if err = l.write(ctx, c, c.Applied); err != nil {
			break
		}
		var actual string
		actual, err = l.read(ctx, c)
		if err != nil {
			break
		}
		if actual != c.Applied {
			err = errors.New("系统代理写入校验失败")
			break
		}
	}
	if err == nil {
		err = l.notify(ctx)
	}
	if err != nil {
		return errors.Join(err, p.Restore(context.Background()))
	}
	return nil
}
func (p Proxy) Restore(ctx context.Context) error {
	data, err := os.ReadFile(p.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var l Lease
	if err = json.Unmarshal(data, &l); err != nil {
		return err
	}
	var failure error
	for i := len(l.Changes) - 1; i >= 0; i-- {
		c := l.Changes[i]
		actual, e := l.read(ctx, c)
		if e == nil && actual == c.Applied && actual != c.Old {
			e = l.write(ctx, c, c.Old)
			if e == nil {
				actual, e = l.read(ctx, c)
				if e == nil && actual != c.Old {
					e = errors.New("系统代理恢复校验失败")
				}
			}
		}
		failure = errors.Join(failure, e)
	}
	failure = errors.Join(failure, l.notify(ctx))
	if failure != nil {
		return failure
	}
	return os.Remove(p.path())
}
