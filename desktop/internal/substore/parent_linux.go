// SPDX-License-Identifier: AGPL-3.0-only
package substore

import (
	"os/exec"
	"syscall"
)

func parentLifetime(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
}
