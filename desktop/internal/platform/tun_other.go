//go:build !linux

// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"context"
	"errors"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
)

func TunAvailable(string) bool { return false }
func OpenTun(context.Context, string, storage.TunnelSettings) (Tunnel, error) {
	return nil, errors.New("当前系统缺少 TUN 服务")
}
