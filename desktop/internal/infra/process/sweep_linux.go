// SPDX-License-Identifier: AGPL-3.0-only
//go:build linux

package process

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func processStart(pid int) int64 {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0
	}
	// Field 2 (comm) can contain spaces and parentheses. Field 22 is starttime.
	stat := string(data)
	end := strings.LastIndexByte(stat, ')')
	if end < 0 {
		return 0
	}
	fields := strings.Fields(stat[end+1:])
	if len(fields) < 20 {
		return 0
	}
	start, _ := strconv.ParseInt(fields[19], 10, 64)
	return start
}

func terminateStale(executable string, child childRecord) {
	// Pin the process before checking it, including during PID reuse.
	fd, err := unix.PidfdOpen(child.PID, 0)
	if err != nil {
		return
	}
	defer unix.Close(fd)
	link, err := os.Readlink("/proc/" + strconv.Itoa(child.PID) + "/exe")
	if err != nil || strings.TrimSuffix(link, " (deleted)") != filepath.Clean(executable) {
		return
	}
	if processStart(child.PID) == child.Started {
		_ = unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
	}
}
