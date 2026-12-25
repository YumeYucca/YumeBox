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

package locale

import "testing"

func TestParseLocaleTag(t *testing.T) {
	cases := []struct {
		raw  string
		want string
		ok   bool
	}{
		{"zh_CN.UTF-8", "Zh", true},
		{"zh-Hans-CN", "Zh", true},
		{"zh-TW", "ZhHant", true},
		{"zh_HK.UTF-8", "ZhHant", true},
		{"zh-MO", "ZhHant", true},
		{"zh-Hant-TW", "ZhHant", true},
		{"ja-JP", "Ja", true},
		{"ru_RU.UTF-8", "Ru", true},
		{"en-US", "En", true},
		{"fr_FR.UTF-8", "En", true},
		{"C", "", false},
		{"POSIX", "", false},
		{"C.UTF-8", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		got, ok := parseLocaleTag(tc.raw)
		if got != tc.want || ok != tc.ok {
			t.Errorf("parseLocaleTag(%q) = (%q, %v), want (%q, %v)", tc.raw, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseAppleLanguages(t *testing.T) {
	sample := "(\n    \"zh-Hant-TW\",\n    \"en-US\"\n)\n"
	if got := parseAppleLanguages(sample); got != "zh-Hant-TW" {
		t.Fatalf("parseAppleLanguages() = %q, want %q", got, "zh-Hant-TW")
	}
	if got := parseAppleLanguages("(\n    en\n)\n"); got != "en" {
		t.Fatalf("parseAppleLanguages(unquoted) = %q, want %q", got, "en")
	}
	if got := parseAppleLanguages("(\n)\n"); got != "" {
		t.Fatalf("parseAppleLanguages(empty) = %q, want empty", got)
	}
}

func TestCatalogsLoaded(t *testing.T) {
	for code := range languageDirs {
		if len(catalogs[code]) == 0 {
			t.Fatalf("catalog %s is empty", code)
		}
	}
}
