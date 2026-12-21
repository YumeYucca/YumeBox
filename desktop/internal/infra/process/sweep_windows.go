//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only
package process

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// terminateStale terminates other processes started from the same directory
// as executable and with a bundled Mihomo binary name. Orphan kernels left by
// a crashed or force-closed YumeBox would otherwise keep holding the listener
// port and make the next launch fail.
func terminateStale(executable string, keep map[uint32]bool) {
	dir := filepath.Clean(filepath.Dir(executable))
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	self := uint32(os.Getpid())
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		pid := entry.ProcessID
		if pid == 0 || pid == self || keep[pid] {
			continue
		}
		name := strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))
		if !strings.HasPrefix(name, "mihomo-") {
			continue
		}
		handle, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE, false, pid)
		if e != nil {
			continue
		}
		buffer := make([]uint16, windows.MAX_PATH)
		size := uint32(len(buffer))
		if windows.QueryFullProcessImageName(handle, 0, &buffer[0], &size) == nil {
			path := filepath.Clean(windows.UTF16ToString(buffer[:size]))
			if strings.EqualFold(filepath.Dir(path), dir) {
				_ = windows.TerminateProcess(handle, 1)
			}
		}
		windows.CloseHandle(handle)
	}
}
