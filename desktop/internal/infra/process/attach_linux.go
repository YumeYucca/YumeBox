// SPDX-License-Identifier: AGPL-3.0-only
package process

import (
	"os/exec"
	"syscall"
)

func attach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM} }

func attachAfterStart(cmd *exec.Cmd) func() { return func() {} }
