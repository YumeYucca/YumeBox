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

package dashboard

import (
	"strconv"
	"strings"
	"testing"
)

func TestProxyCountryAliases(t *testing.T) {
	for _, alias := range countryAliases {
		for _, name := range alias.names {
			if got := ExtractName("[2x] " + strings.ToUpper(name) + " 01").Code; got != alias.code {
				t.Fatalf("alias %q = %q, want %q", name, got, alias.code)
			}
		}
	}
	for name, want := range map[string]FlaggedName{
		"中国香港 Tokyo":                     {"HK", "中国香港 Tokyo"},
		"New York London":                {"US", "New York London"},
		"🇨🇦 - Tokyo":                     {"CA", "Tokyo"},
		"東京 · \U0001F1EF\U0001F1F5 — 01": {"JP", "東京 01"},
		"JP01 \U0001F1EF":                {"JP", "JP01 \U0001F1EF"},
		"JP01":                           {"JP", "JP01"},
		"custom":                         {"", "custom"},
	} {
		if got := ExtractName(name); got != want {
			t.Fatalf("ExtractName(%q) = %+v, want %+v", name, got, want)
		}
	}
}

func BenchmarkProxyNames(b *testing.B) {
	names := [...]string{"JP ", "会员 Pro - 中国香港 ", "[A] Tokyo ", "🇮🇳 India ", "US-BGP-", "Premium - London "}
	nodes := make([]string, 600)
	for i := range nodes {
		nodes[i] = names[i%len(names)] + strconv.Itoa(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, n := range nodes {
			ExtractName(n)
		}
	}
}
