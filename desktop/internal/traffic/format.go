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

package traffic

import "fmt"

func FormatBytes(n int64) string {
	scale, unit := ByteScale(n)
	return fmt.Sprintf("%.1f %s", float64(n)/scale, unit)
}

func ByteScale(n int64) (float64, string) {
	units := [...]string{"B", "KiB", "MiB", "GiB", "TiB"}
	i, scale := 0, 1.0
	for i < len(units)-1 && float64(n) >= 1024*scale {
		i++
		scale *= 1024
	}
	return scale, units[i]
}
