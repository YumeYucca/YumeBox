//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only
package process

import (
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

func attach(cmd *exec.Cmd) {}

// attachAfterStart puts the kernel in a job object that kills it when the
// app's handle closes. Even if YumeBox is killed or exits without running
// its quit path, Windows terminates Mihomo with it, so the next dev build
// can replace build/mihomo-*.exe.
func attachAfterStart(cmd *exec.Cmd) func() {
	if cmd.Process == nil {
		return func() {}
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return func() {}
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(
		job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)),
	); err != nil {
		windows.CloseHandle(job)
		return func() {}
	}
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err != nil {
		windows.CloseHandle(job)
		return func() {}
	}
	err = windows.AssignProcessToJobObject(job, proc)
	windows.CloseHandle(proc)
	if err != nil {
		windows.CloseHandle(job)
		return func() {}
	}
	return func() { windows.CloseHandle(job) }
}
