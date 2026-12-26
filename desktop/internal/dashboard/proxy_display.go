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
	"regexp"
	"sort"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
)

// This file ports YumeBox's node presentation helpers: flag/region
// extraction from node names (ProxyNameFormat / ProxyDisplayPresentation),
// protocol labels and the latency buckets used by NodeCard.

var countryNameToCode = func() map[string]string {
	out := make(map[string]string, 256)
	for _, c := range countryAliases {
		for _, name := range c.names {
			out[strings.ToLower(name)] = c.code
		}
	}
	return out
}()

var countryCodes = func() map[string]bool {
	out := make(map[string]bool, len(countryAliases))
	for _, c := range countryAliases {
		out[c.code] = true
	}
	return out
}()

var countryNameRegex = func() *regexp.Regexp {
	names := make([]string, 0, len(countryNameToCode))
	for name := range countryNameToCode {
		names = append(names, name)
	}
	sort.SliceStable(names, func(i, j int) bool {
		return len([]rune(names[i])) > len([]rune(names[j]))
	})
	for i, name := range names {
		names[i] = regexp.QuoteMeta(name)
	}
	return regexp.MustCompile("(?i)" + strings.Join(names, "|"))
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
	runes := []rune(name)
	for i := 0; i+1 < len(runes); i++ {
		if !isRegionalIndicator(runes[i]) || !isRegionalIndicator(runes[i+1]) {
			continue
		}
		code := string(rune('A'+runes[i]-0x1F1E6)) + string(rune('A'+runes[i+1]-0x1F1E6))
		before := strings.TrimRightFunc(string(runes[:i]), isNameSeparator)
		after := strings.TrimLeftFunc(string(runes[i+2:]), isNameSeparator)
		parts := make([]string, 0, 2)
		if before != "" {
			parts = append(parts, before)
		}
		if after != "" {
			parts = append(parts, after)
		}
		display := strings.Join(parts, " ")
		if display == "" {
			display = name
		}
		return FlaggedName{code, display}
	}
	code := countryCodeFromName(name)
	if code == "" {
		code = countryCodeAbbreviation(name)
	}
	return FlaggedName{code, name}
}

func countryCodeFromName(name string) string {
	match := countryNameRegex.FindString(name)
	if match == "" {
		return ""
	}
	return countryNameToCode[strings.ToLower(match)]
}

// Node numbers may follow the code directly ("HK01", "US-02"), but
// letters inside a word such as "russia" must not match "US".
func countryCodeAbbreviation(name string) string {
	runes := []rune(name)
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
		code := strings.ToUpper(string(runes[i : i+2]))
		if countryCodes[code] {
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
