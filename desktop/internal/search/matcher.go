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

// Package search provides case-insensitive substring matching for dashboard lists.
package search

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Matcher reuses a scratch buffer during one filter pass, never across
// goroutines or snapshots.
type Matcher struct {
	term, scratch []byte
}

func New(query string) Matcher {
	return Matcher{term: []byte(strings.ToLower(strings.TrimSpace(query)))}
}

func (m *Matcher) Empty() bool { return len(m.term) == 0 }

// Fields matches the same space-separated text as strings.Join, including
// empty fields. A query may span any two neighboring columns.
func (m *Matcher) Fields(fields ...string) bool {
	if m.Empty() {
		return true
	}
	text := m.scratch[:0]
	for i, value := range fields {
		if i != 0 {
			text = append(text, ' ')
		}
		text = append(text, value...)
	}
	m.scratch = text
	return m.Match(text)
}

// Match lowercases a caller-owned scratch buffer in place.
func (m *Matcher) Match(text []byte) bool {
	for i, b := range text {
		if b >= utf8.RuneSelf || ('A' <= b && b <= 'Z') {
			text = lowerSearchText(text, i)
			break
		}
	}
	return bytes.Contains(text, m.term)
}

func lowerSearchText(text []byte, i int) []byte {
	// Only the scratch buffer is mutable. Fall back for width-changing
	// mappings (e.g. Kelvin sign to k) and invalid UTF-8.
	for i < len(text) {
		if b := text[i]; b < utf8.RuneSelf {
			if 'A' <= b && b <= 'Z' {
				text[i] += 'a' - 'A'
			}
			i++
			continue
		}
		r, size := utf8.DecodeRune(text[i:])
		lower := unicode.ToLower(r)
		if utf8.RuneLen(lower) != size {
			return bytes.ToLower(text)
		}
		if lower != r {
			utf8.EncodeRune(text[i:], lower)
		}
		i += size
	}
	return text
}
