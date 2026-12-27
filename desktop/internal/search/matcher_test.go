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

package search

import (
	"strings"
	"testing"
)

func TestMatcherReusesColumnsWithoutChangingCaseFolding(t *testing.T) {
	for _, text := range []string{"plain.host", "Proxy 東京 ÄBC", "XKELVIN", "Àİ字", "a\xffB"} {
		term := strings.ToLower(text)
		matcher := New(term)
		if !matcher.Match([]byte(text)) || !matcher.Fields(text) || matcher.Fields("unrelated") {
			t.Fatalf("case folding changed for %q", text)
		}
	}
	matcher := New("  source  udp  ")
	if !matcher.Fields("Source", "", "UDP") || matcher.Fields("Source", "UDP") {
		t.Fatal("field separators changed")
	}
}
