//go:build !linux

// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import "os/exec"

func attach(cmd *exec.Cmd) {}
