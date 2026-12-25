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

package profile

import "testing"

func TestDecodeSubscriptionTitle(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Home", "Home"},
		{"Test", "Test"},
		{"Work", "Work"},
		{"Yume", "Yume"},
		{"sub-list", "sub-list"},
		{"Clash+Pro", "Clash+Pro"},
		{"base64:SG9tZQ==", "Home"},
		{"base64:SG9tZQ", "Home"},
		{"base64:5rWL6K-V", "测试"},
		{"5rWL6K+V", "测试"},
		{"UTF-8''%E6%B5%8B%E8%AF%95%E8%AE%A2%E9%98%85", "测试订阅"},
		{"My%20Profile", "My Profile"},
	}
	for _, tc := range cases {
		if got := DecodeSubscriptionTitle(tc.in); got != tc.want {
			t.Errorf("DecodeSubscriptionTitle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := SourceBaseName("https://example.com/Clash+Meta.yaml"); got != "Clash+Meta" {
		t.Errorf("SourceBaseName preserved '+' failed: got %q", got)
	}
	if got := ParseContentDispositionFilename("attachment; filename*=UTF-8''Clash+Meta%201.yaml"); got != "Clash+Meta 1.yaml" {
		t.Errorf("ParseContentDispositionFilename failed: got %q", got)
	}
}

func TestProfileCloneDeepCopiesContentAndFiles(t *testing.T) {
	orig := New("Origin")
	orig.Content = []byte("mode: rule\n")
	orig.Files = map[string][]byte{"rules/a.yaml": []byte("payload: []\n")}

	cloned := orig.Clone()
	cloned.Content[0] = 'X'
	cloned.Files["rules/a.yaml"][0] = 'Y'
	cloned.Files["rules/b.yaml"] = []byte("extra")

	if string(orig.Content) != "mode: rule\n" {
		t.Fatalf("original Content mutated: %q", string(orig.Content))
	}
	if string(orig.Files["rules/a.yaml"]) != "payload: []\n" {
		t.Fatalf("original Files entry mutated: %q", string(orig.Files["rules/a.yaml"]))
	}
	if _, exists := orig.Files["rules/b.yaml"]; exists {
		t.Fatal("original Files map mutated")
	}
}
