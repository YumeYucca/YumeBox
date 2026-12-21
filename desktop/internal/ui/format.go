// SPDX-License-Identifier: AGPL-3.0-only

package ui

import "fmt"

func transferTotals(up, down int64) string {
	return "↑ " + formatBytes(up) + "    ↓ " + formatBytes(down)
}

func formatBytes(n int64) string {
	value := float64(n)
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB"} {
		if value < 1024 || unit == "TiB" {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
		value /= 1024
	}
	return "—"
}
