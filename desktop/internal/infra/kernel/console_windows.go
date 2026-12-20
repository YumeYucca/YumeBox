//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// hideConsole keeps the kernel and its test/version probes from allocating a
// console window when launched by the GUI process.
func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}
