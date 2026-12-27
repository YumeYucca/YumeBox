//go:build !windows

// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package override

import "os/exec"

func hideConsole(*exec.Cmd) {}
