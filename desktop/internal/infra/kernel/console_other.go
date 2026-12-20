//go:build !windows

// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import "os/exec"

func hideConsole(*exec.Cmd) {}
