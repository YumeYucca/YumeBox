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

// Package panel contains controller views shared by native and browser hosts.
package panel

import (
	"time"

	s "github.com/egoist/mygo/style"
)

type Style struct {
	Text, Muted, Accent, Info, Success, Warning, Danger s.Color
	Px                                                  func(float32) float32
	Tr                                                  func(string) string
}

func DisplayTime(raw string) string {
	if raw == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return raw
	}
	if t.IsZero() {
		return ""
	}
	return t.Local().Format(time.DateTime)
}
