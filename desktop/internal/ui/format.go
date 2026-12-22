// SPDX-License-Identifier: AGPL-3.0-only

package ui

import "fmt"

func formatBytes(n int64) string {
	scale, unit := byteScale(n)
	return fmt.Sprintf("%.1f %s", float64(n)/scale, unit)
}

func byteScale(n int64) (float64, string) {
	units := [...]string{"B", "KiB", "MiB", "GiB", "TiB"}
	i, scale := 0, 1.0
	for i < len(units)-1 && float64(n) >= 1024*scale {
		i++
		scale *= 1024
	}
	return scale, units[i]
}
