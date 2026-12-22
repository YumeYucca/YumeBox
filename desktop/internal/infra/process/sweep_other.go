// SPDX-License-Identifier: AGPL-3.0-only
//go:build !windows && !linux

package process

func processStart(int) int64             { return 0 }
func terminateStale(string, childRecord) {}
