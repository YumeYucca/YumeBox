// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

//go:build darwin

package process

import "golang.org/x/sys/unix"

func processStart(pid int) int64 {
	if pid <= 0 {
		return 0
	}
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || kp == nil {
		return 0
	}
	return kp.Proc.P_starttime.Nano()
}

func terminateStale(executable string, child childRecord) {
	if child.PID <= 0 || child.Started <= 0 {
		return
	}
	if processStart(child.PID) != child.Started {
		return
	}
	raw, err := unix.SysctlRaw("kern.procargs2", child.PID)
	if err != nil {
		return
	}
	if !sameExecutablePath(parseProcArgs2ExecPath(raw), executable) {
		return
	}
	if processStart(child.PID) == child.Started {
		_ = unix.Kill(child.PID, unix.SIGKILL)
	}
}
