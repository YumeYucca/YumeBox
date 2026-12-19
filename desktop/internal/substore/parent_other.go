//go:build !linux

// SPDX-License-Identifier: AGPL-3.0-only
package substore

import "os/exec"

func parentLifetime(cmd *exec.Cmd) {}
