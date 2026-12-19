// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strconv"

	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
)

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

func endpointLabel(st engine.State) string { return "127.0.0.1:" + strconv.Itoa(st.Port) }
