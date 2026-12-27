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

package panel

import (
	"slices"
	"strings"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
)

func TestConnectionFieldsAndDetailsPreserveEndpointFallbacks(t *testing.T) {
	c := &connection.Record{Chains: []string{"外层", "出口"}, Rule: "IP-CIDR", RulePayload: "2001:db8::/32"}
	c.Metadata.Process = "browser.EXE"
	c.Metadata.DstIP, c.Metadata.DstPort = "2001:db8::2", "443"
	c.Metadata.SourceIP, c.Metadata.SourcePort = "2001:db8::1", "1234"
	c.Metadata.Network, c.Metadata.Type = "tcp", "HTTPS"
	for _, f := range ConnectionFields {
		switch f.ID {
		case connection.Host:
			if got := f.Value(c); got != "2001:db8::2" {
				t.Errorf("host = %q, want the legacy destination IP", got)
			}
		case connection.Process:
			if got := f.Value(c); got != "browser" {
				t.Errorf("process = %q, want browser", got)
			}
		case connection.Chain:
			if got := f.Value(c); got != "外层 → 出口" {
				t.Errorf("chain cell = %q", got)
			}
		}
	}
	left, right := ConnectionDetails(c, func(names []string) string { return strings.Join(names, " / ") })
	for _, want := range []Field{{"协议", "TCP  HTTPS"}, {"来源", "[2001:db8::1]:1234"}, {"代理链路", "外层 / 出口"}, {"规则", "IP-CIDR  2001:db8::/32"}} {
		if !slices.Contains(left[:], want) {
			t.Errorf("missing detail %+v in %+v", want, left)
		}
	}
	if want := (Field{"目的地", "[2001:db8::2]:443"}); !slices.Contains(right[:], want) {
		t.Errorf("missing detail %+v in %+v", want, right)
	}
}
