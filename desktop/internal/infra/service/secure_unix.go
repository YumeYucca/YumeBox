//go:build !windows

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"os"
	"syscall"
)

func secureServiceRoot(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != 0 || info.Mode().Perm()&0o022 != 0 {
		return os.ErrPermission
	}
	return os.Chmod(path, 0o700)
}

func secureSystemFile(path string) error { return os.Chmod(path, 0o600) }
