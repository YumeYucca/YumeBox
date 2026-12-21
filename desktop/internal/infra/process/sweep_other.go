//go:build !windows && !linux

// SPDX-License-Identifier: AGPL-3.0-only
package process

func terminateStale(string, map[uint32]bool) {}
