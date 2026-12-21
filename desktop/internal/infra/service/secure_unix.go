//go:build !windows

// SPDX-License-Identifier: AGPL-3.0-only

package service

import "os"

func secureSystemFile(path string) error { return os.Chmod(path, 0o600) }
