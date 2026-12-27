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
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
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

var nodeTypeLabels = map[string]string{
	"Shadowsocks": "SS", "ShadowsocksR": "SSR", "Socks5": "SOCKS5",
	"Http": "HTTP", "Vmess": "VMess", "Vless": "VLESS",
	"Tuic": "TUIC", "Dns": "DNS", "Ssh": "SSH",
}

func nodeTypeDisplayName(typ string) string {
	if label := nodeTypeLabels[typ]; label != "" {
		return label
	}
	return typ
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
