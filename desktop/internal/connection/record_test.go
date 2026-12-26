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

package connection

import (
	"bytes"
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
)

func TestViewSearch(t *testing.T) {
	v6 := Record{ID: "v6", Chains: []string{"SELECT", "東京", "ÄBC"}, Rule: "DOMAIN", RulePayload: "example.cn"}
	m := &v6.Metadata
	m.Host, m.Process, m.ProcessPath, m.Network = "cdn.example.cn", "YUME.EXE", `C:\Clients\YUME.EXE`, "TCP"
	m.DestinationIP, m.DestinationPort, m.SourceIP, m.SourcePort = "2001:db8::42", "443", "10.0.0.2", "53100"
	m.SniffHost, m.InboundName, m.Type, m.RemoteDestination = "sniff.example.cn", "tun-in", "TUNNEL", "203.0.113.1"
	legacy := Record{ID: "legacy"}
	legacy.Metadata.DstIP, legacy.Metadata.DstPort, legacy.Metadata.SourceIP, legacy.Metadata.SourcePort = "198.51.100.3", "8443", "10.0.0.7", "62000"
	records := []Record{v6, legacy}

	for _, tc := range []struct {
		query string
		want  []string
	}{
		{" \t ", []string{"legacy", "v6"}},
		{" CDN.EXAMPLE.CN yume.exe ", []string{"v6"}},
		{`c:\clients\yume.exe TCP 443`, []string{"v6"}},
		{"10.0.0.2 53100 select 東京 äbc [2001:DB8::42]:443", []string{"v6"}},
		{"443 sniff.example.cn tun-in tunnel 203.0.113.1 domain example.cn", []string{"v6"}},
		{"10.0.0.7 62000  198.51.100.3:8443", []string{"legacy"}},
		{"198.51.100.3     10.0.0.7", []string{"legacy"}},
		{"62000 198.51.100.3:8443", nil},
		{"cdn.example.cn  yume.exe", nil},
		{"not-found", nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			assertViewIDs(t, View(records, tc.query, Order{Column: Host}), tc.want)
		})
	}
}

func TestViewSearchFormatting(t *testing.T) {
	for _, host := range []string{"", "A.EXAMPLE", "2001:db8::1", "fe80::a%wlan0", strings.Repeat("a", 100)} {
		for _, port := range []string{"", "443"} {
			var r Record
			r.Metadata.DstIP, r.Metadata.DstPort = host, port
			want := host
			if host != "" && port != "" {
				want = net.JoinHostPort(host, port)
			}
			if r.Destination() != want || !bytes.Contains(r.appendSearchText(nil), []byte(" "+want+" ")) {
				t.Fatalf("destination %q, want %q", r.Destination(), want)
			}
		}
	}
	for _, input := range []string{"plain.host", "Proxy 東京 ÄBC", "XKELVIN", "Àİ字", "a\xffB"} {
		want := bytes.ToLower([]byte(input))
		if !containsTerm([]byte(input), want) {
			t.Fatalf("case folding changed for %q", input)
		}
	}
}

func TestViewOrderPreservesSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column Column
		larger func(*Record)
	}{
		{"host", Host, func(r *Record) { r.Metadata.Host = "z" }},
		{"process", Process, func(r *Record) { r.Metadata.Process = "z" }},
		{"network", Network, func(r *Record) { r.Metadata.Network = "z" }},
		{"chain", Chain, func(r *Record) { r.Chains = []string{"shared", "z"} }},
		{"upload", Upload, func(r *Record) { r.Upload = 100 }},
		{"download", Download, func(r *Record) { r.Download = 100 }},
		{"rule", Rule, func(r *Record) { r.Rule = "z" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records := []Record{{ID: "z", Chains: []string{"shared"}}, {ID: "a", Chains: []string{"shared"}}, {ID: "b", Chains: []string{"shared"}}}
			tc.larger(&records[1])
			frozen := View(records, "", Order{Column: tc.column})
			assertViewIDs(t, frozen, []string{"b", "z", "a"})
			assertViewIDs(t, View(records, "", Order{Column: tc.column, Desc: true}), []string{"a", "b", "z"})
			assertViewIDs(t, frozen, []string{"b", "z", "a"})
			if got := []string{records[0].ID, records[1].ID, records[2].ID}; !slices.Equal(got, []string{"z", "a", "b"}) {
				t.Fatalf("snapshot order changed: %v", got)
			}
		})
	}
}

func assertViewIDs(t *testing.T, rows []*Record, want []string) {
	t.Helper()
	got := make([]string, len(rows))
	for i, row := range rows {
		got[i] = row.ID
	}
	if !slices.Equal(got, want) {
		t.Fatalf("IDs = %v, want %v", got, want)
	}
}

func BenchmarkView(b *testing.B) {
	for _, n := range []int{100, 1000} {
		for _, tc := range []struct {
			name, query string
			mixed       bool
		}{
			{name: "empty"},
			{name: "lower-ascii", query: "proxy tcp"},
			{name: "mixed-case", query: "PROXY TCP", mixed: true},
			{name: "unicode", query: "香港 äbc", mixed: true},
			{name: "ipv6", query: "[2001:DB8::42]:443", mixed: true},
			{name: "miss", query: "not-present", mixed: true},
		} {
			b.Run(fmt.Sprintf("%d/%s", n, tc.name), func(b *testing.B) {
				records := viewBenchmarkRecords(n, tc.mixed)
				order := Order{Column: Host}
				b.ReportAllocs()
				for b.Loop() {
					View(records, tc.query, order)
				}
			})
		}
	}
}

func viewBenchmarkRecords(n int, mixed bool) []Record {
	records := make([]Record, n)
	for i := range records {
		r := &records[i]
		r.ID, r.Rule, r.RulePayload = fmt.Sprintf("%04d", i), "domain-suffix", "example.net"
		r.Chains = []string{"select", "regional", "direct"}
		m := &r.Metadata
		m.Host = fmt.Sprintf("node-%04d.example.net", (i*7919)%n)
		m.Network, m.Process, m.ProcessPath = "tcp", "proxy", "/usr/bin/proxy"
		m.SourceIP, m.SourcePort, m.DestinationIP, m.DestinationPort = "10.0.0.2", "53100", "203.0.113.45", "443"
		m.SniffHost, m.InboundName, m.Type, m.RemoteDestination = m.Host, "tun-in", "tun", "203.0.113.45"
		if i%4 == 0 {
			m.ProcessPath = "/usr/bin/browser"
		}
		if mixed {
			r.Rule, m.Network, m.Type = "DOMAIN-SUFFIX", "TCP", "Tun"
			if i%5 == 0 {
				r.Chains = []string{"Select", "香港", "ÄBC"}
				m.DestinationIP = "2001:db8::42"
			}
		}
	}
	return records
}
