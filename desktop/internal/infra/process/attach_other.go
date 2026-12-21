//go:build !linux && !windows

// SPDX-License-Identifier: AGPL-3.0-only
package process

import "os/exec"

func attach(cmd *exec.Cmd) {}

func attachAfterStart(cmd *exec.Cmd) func() { return func() {} }
