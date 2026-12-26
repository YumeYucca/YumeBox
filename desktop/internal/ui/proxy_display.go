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
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
)

func proxyGroupLabel(name string) string { return dashboard.GroupLabel(name) }

// displayPresentation is the node name shown on a card plus its country.
type displayPresentation struct {
	countryCode string
	displayName string
}

func proxyDisplayPresentation(name string) displayPresentation {
	normalized := strings.TrimSpace(name)
	flagged := dashboard.ExtractName(normalized)
	display := flagged.Name
	if strings.TrimSpace(display) == "" {
		display = normalized
	}
	return displayPresentation{flagged.Code, display}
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

type latencyTone = dashboard.LatencyTone

const latencyPing = dashboard.LatencyPing

func nodeLatencyLabel(p proxy.Node) (string, latencyTone) {
	if len(p.History) == 0 {
		return "Ping", latencyPing
	}
	return measuredLatencyLabel(p.Delay())
}

func measuredLatencyLabel(ms int) (string, latencyTone) { return dashboard.MeasuredLatencyLabel(ms) }
