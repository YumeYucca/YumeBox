// SPDX-License-Identifier: AGPL-3.0-only
//go:build !linux && !windows && !darwin

package platform

import (
	"context"
	"errors"

	"github.com/YumeYucca/YumeBox/internal/model"
)

var errProxyUnavailable = errors.New("当前构建缺少系统代理接口，请选择仅运行内核")

func systemLease(context.Context, int, model.SystemProxySettings, string) (Lease, error) {
	return Lease{}, errProxyUnavailable
}
func (Lease) read(context.Context, Setting) (string, error) { return "", errProxyUnavailable }
func (Lease) write(context.Context, Setting, string) error  { return errProxyUnavailable }
func (Lease) notify(context.Context) error                  { return errProxyUnavailable }
