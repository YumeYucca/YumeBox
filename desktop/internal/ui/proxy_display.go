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

package ui

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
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

type flaggedName struct {
	code string
	name string
}

func isNameSeparator(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune("-|·•—:", r)
}

func isRegionalIndicator(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

// Subscriptions often prefix a group name with a flag or emoji. Keep the
// original identifier for selection, and for names made entirely of symbols.
func proxyGroupLabel(name string) string {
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
func extractFlaggedName(raw string) flaggedName {
	name := strings.TrimSpace(raw)
	if name == "" {
		return flaggedName{"", raw}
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
		return flaggedName{code, display}
	}
	code := countryCodeFromName(name)
	if code == "" {
		code = countryCodeAbbreviation(name)
	}
	return flaggedName{code, name}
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

// displayPresentation is the node name shown on a card plus its country.
type displayPresentation struct {
	countryCode string
	displayName string
}

func proxyDisplayPresentation(name string) displayPresentation {
	normalized := strings.TrimSpace(name)
	flagged := extractFlaggedName(normalized)
	display := flagged.name
	if strings.TrimSpace(display) == "" {
		display = normalized
	}
	return displayPresentation{flagged.code, display}
}

// nodeTypeLabels maps Mihomo proxy types to YumeBox's two-letter badges and
// friendly protocol names.
var nodeTypeLabels = map[string]struct{ badge, name string }{
	"Direct":       {"DI", ""},
	"Reject":       {"RJ", ""},
	"RejectDrop":   {"RD", ""},
	"Compatible":   {"CP", ""},
	"Pass":         {"PS", ""},
	"PassRule":     {"PR", ""},
	"Relay":        {"RL", ""},
	"Selector":     {"SE", ""},
	"Fallback":     {"FB", ""},
	"URLTest":      {"UT", ""},
	"LoadBalance":  {"LB", ""},
	"Smart":        {"SM", ""},
	"Unknown":      {"UN", ""},
	"Shadowsocks":  {"SS", "SS"},
	"ShadowsocksR": {"SR", "SSR"},
	"Snell":        {"SN", ""},
	"Socks5":       {"S5", "SOCKS5"},
	"Http":         {"HT", "HTTP"},
	"Vmess":        {"VM", "VMess"},
	"Vless":        {"VL", "VLESS"},
	"Trojan":       {"TR", ""},
	"Hysteria":     {"HY", ""},
	"Hysteria2":    {"H2", ""},
	"Tuic":         {"TU", "TUIC"},
	"WireGuard":    {"WG", ""},
	"Dns":          {"DN", "DNS"},
	"Ssh":          {"SH", "SSH"},
	"Mieru":        {"MI", ""},
	"AnyTLS":       {"AT", ""},
	"Sudoku":       {"SU", ""},
	"Masque":       {"MQ", ""},
	"TrustTunnel":  {"TT", ""},
	"OpenVPN":      {"OP", ""},
	"Tailscale":    {"Tl", ""},
	"GostRelay":    {"GR", ""},
}

func nodeTypeDisplayName(typ string) string {
	if entry, ok := nodeTypeLabels[typ]; ok && entry.name != "" {
		return entry.name
	}
	return typ
}

func nodeTypeBadge(typ string) string {
	if entry, ok := nodeTypeLabels[typ]; ok {
		return entry.badge
	}
	runes := []rune(typ)
	if len(runes) > 2 {
		runes = runes[:2]
	}
	return strings.ToUpper(string(runes))
}

type latencyTone int

const (
	latencyPing latencyTone = iota
	latencyFast
	latencyModerate
	latencySlow
	latencyTimeout
)

func nodeLatencyLabel(p proxy.Node) (string, latencyTone) {
	if len(p.History) == 0 {
		return "Ping", latencyPing
	}
	return measuredLatencyLabel(p.Delay())
}

func measuredLatencyLabel(d int) (string, latencyTone) {
	tone := measuredLatencyTone(d)
	if tone == latencyTimeout {
		return "超时", tone
	}
	return fmt.Sprintf("%d ms", d), tone
}

func (pal *palette) latencyColor(tone latencyTone) s.Color {
	switch tone {
	case latencyPing:
		return pal.nodePingText
	case latencyFast:
		return pal.success
	case latencyModerate:
		return pal.attention
	default:
		return pal.danger
	}
}

func measuredLatencyTone(d int) latencyTone {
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
