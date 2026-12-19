// SPDX-License-Identifier: AGPL-3.0-only
//go:build !linux

package kernel

import (
	"errors"
	"os"
)

func memoryConfig([]byte) (*os.File, error) {
	return nil, errors.New("当前平台暂不支持 Rust 内核")
}
