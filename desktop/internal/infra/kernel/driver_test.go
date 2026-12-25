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

package kernel

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTrimTailRunesPreservesValidUTF8(t *testing.T) {
	text := strings.Repeat("代理配置校验失败", 50)
	trimmed := trimTailRunes(text, 240)
	if !utf8.ValidString(trimmed) {
		t.Fatalf("trimTailRunes produced invalid UTF-8: %q", trimmed)
	}
	if len([]rune(trimmed)) != 240 {
		t.Fatalf("rune count = %d, want 240", len([]rune(trimmed)))
	}
}
