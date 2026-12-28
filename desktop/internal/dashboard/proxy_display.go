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
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
)

// This file ports YumeBox's node presentation helpers: flag/region
// extraction from node names (ProxyNameFormat / ProxyDisplayPresentation),
// protocol labels and the latency buckets used by NodeCard.

// Match at the first position with an alias, preferring the longest name
// there ("中国香港" before "中国"). Only aliases with the same initial need
// to be considered when mounting a virtualized node card.
type countryAlias struct {
	name []rune
	code string
}

var countriesByInitial = func() map[rune][]countryAlias {
	out := make(map[rune][]countryAlias)
	for _, c := range countryAliases {
		for _, alias := range c.names {
			name := []rune(strings.ToLower(alias))
			out[name[0]] = append(out[name[0]], countryAlias{name, c.code})
		}
	}
	for _, names := range out {
		slices.SortFunc(names, func(a, b countryAlias) int { return len(b.name) - len(a.name) })
	}
	return out
}()

var countryCodes = func() map[[2]rune]string {
	out := make(map[[2]rune]string, len(countryAliases))
	for _, c := range countryAliases {
		out[[2]rune{rune(c.code[0]), rune(c.code[1])}] = c.code
	}
	return out
}()

type FlaggedName struct {
	Code string
	Name string
}

func isNameSeparator(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune("-|·•—:", r)
}

func isRegionalIndicator(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

// Subscriptions often prefix a group name with a flag or emoji. Keep the
// original identifier for selection, and for names made entirely of symbols.
func GroupLabel(name string) string {
	label := strings.TrimLeftFunc(strings.TrimSpace(name), func(r rune) bool {
		return unicode.Is(unicode.So, r) || r == '\ufe0f' || r == '\u200d' || unicode.IsSpace(r)
	})
	if label == "" {
		return name
	}
	return label
}

// extractFlaggedName pulls a flag emoji or a country name/code out of a
// node name, returning the ISO code and the remaining display name.
func ExtractName(raw string) FlaggedName {
	name := strings.TrimSpace(raw)
	if name == "" {
		return FlaggedName{"", raw}
	}
	// Both regional indicators are four-byte UTF-8 runes. Slice the label
	// at their byte offsets instead of rebuilding both sides from runes.
	for i, first := range name {
		if !isRegionalIndicator(first) {
			continue
		}
		second, size := utf8.DecodeRuneInString(name[i+4:])
		if !isRegionalIndicator(second) {
			continue
		}
		code := string([]byte{byte('A' + first - 0x1F1E6), byte('A' + second - 0x1F1E6)})
		before := strings.TrimRightFunc(name[:i], isNameSeparator)
		after := strings.TrimLeftFunc(name[i+4+size:], isNameSeparator)
		display := before
		if before == "" {
			display = after
		} else if after != "" {
			display = before + " " + after
		}
		if display == "" {
			display = name
		}
		return FlaggedName{code, display}
	}
	// Case mappings can change UTF-8 width; compare the folded runes.
	runes := []rune(name)
	for i, r := range runes {
		runes[i] = unicode.ToLower(r)
	}
	code := countryCodeFromName(runes)
	if code == "" {
		code = countryCodeAbbreviation(runes)
	}
	return FlaggedName{code, name}
}

func countryCodeFromName(name []rune) string {
	for i, r := range name {
		for _, alias := range countriesByInitial[r] {
			if len(name)-i >= len(alias.name) && slices.Equal(name[i:i+len(alias.name)], alias.name) {
				return alias.code
			}
		}
	}
	return ""
}

// Node numbers may follow the code directly ("HK01", "US-02"), but
// letters inside a word such as "russia" must not match "US".
func countryCodeAbbreviation(runes []rune) string {
	isAlnum := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i := 0; i+1 < len(runes); i++ {
		if !unicode.IsLetter(runes[i]) || !unicode.IsLetter(runes[i+1]) {
			continue
		}
		if i > 0 && isAlnum(runes[i-1]) {
			continue
		}
		if i+2 < len(runes) && unicode.IsLetter(runes[i+2]) {
			continue
		}
		pair := [2]rune{unicode.ToUpper(runes[i]), unicode.ToUpper(runes[i+1])}
		if code, ok := countryCodes[pair]; ok {
			return code
		}
	}
	return ""
}

type LatencyTone int

const (
	LatencyPing LatencyTone = iota
	latencyFast
	latencyModerate
	latencySlow
	latencyTimeout
)

func MeasuredLatencyLabel(d int) (string, LatencyTone) {
	tone := measuredLatencyTone(d)
	if tone == latencyTimeout {
		return "超时", tone
	}
	return fmt.Sprintf("%d ms", d), tone
}

func (pal *Palette) LatencyColor(tone LatencyTone) s.Color {
	switch tone {
	case LatencyPing:
		return pal.NodePingText
	case latencyFast:
		return pal.Success
	case latencyModerate:
		return pal.Attention
	default:
		return pal.Danger
	}
}

func measuredLatencyTone(d int) LatencyTone {
	switch {
	case d <= 0:
		return latencyTimeout
	case d <= 300:
		return latencyFast
	case d <= 1000:
		return latencyModerate
	default:
		return latencySlow
	}
}
