//go:build linux

// SPDX-License-Identifier: AGPL-3.0-only
package process

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func terminateStale(executable string, keep map[uint32]bool) {
	dir := filepath.Clean(filepath.Dir(executable))
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return
	}
	self := os.Getpid()
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 || pid == self || keep[uint32(pid)] {
			continue
		}
		link, err := os.Readlink(filepath.Join("/proc", entry.Name(), "exe"))
		if err != nil {
			continue
		}
		path := filepath.Clean(strings.TrimSuffix(link, " (deleted)"))
		if !strings.HasPrefix(strings.ToLower(filepath.Base(path)), "mihomo-") {
			continue
		}
		if filepath.Clean(filepath.Dir(path)) == dir {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	}
}
