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

//go:build !linux && !windows && !darwin

package platform

import (
	"context"
	"errors"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

var errProxyUnavailable = errors.New("当前构建缺少系统代理接口，请选择仅运行内核")

func systemLease(context.Context, model.ProxyPorts, model.SystemProxySettings, string) (Lease, error) {
	return Lease{}, errProxyUnavailable
}
func (Lease) read(context.Context, Setting) (string, error) { return "", errProxyUnavailable }
func (Lease) write(context.Context, Setting, string) error  { return errProxyUnavailable }
func (Lease) notify(context.Context) error                  { return errProxyUnavailable }
