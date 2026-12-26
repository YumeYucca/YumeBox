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
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Record struct {
	ID, Rule, RulePayload, Start string
	Chains                       []string
	Upload, Download             int64
	UploadRate, DownloadRate     int64 `json:"-"`
	Metadata                     struct {
		Host, DstIP, DstPort, DestinationIP, DestinationPort, Network, Process, ProcessPath, SourceIP, SourcePort, Type string
		SniffHost, DNSMode, InboundName, InboundIP, InboundPort, RemoteDestination, DestinationIPASN                    string
		DestinationGeoIP                                                                                                []string
	}
}

func (c *Record) Destination() string {
	var buf [64]byte
	return string(c.appendDestination(buf[:0]))
}

// Append in net.JoinHostPort form so searches can reuse one buffer for all rows.
func (c *Record) appendDestination(dst []byte) []byte {
	host, port := c.Metadata.DestinationIP, c.Metadata.DestinationPort
	if host == "" {
		host = c.Metadata.DstIP
	}
	if port == "" {
		port = c.Metadata.DstPort
	}
	if host == "" {
		host = c.Metadata.Host
	}
	if host == "" || port == "" {
		return append(dst, host...)
	}
	if strings.Contains(host, ":") {
		dst = append(dst, '[')
		dst = append(dst, host...)
		dst = append(dst, ']')
	} else {
		dst = append(dst, host...)
	}
	dst = append(dst, ':')
	return append(dst, port...)
}

func (c *Record) Host() string {
	if c.Metadata.Host != "" {
		return c.Metadata.Host
	}
	if c.Metadata.DestinationIP != "" {
		return c.Metadata.DestinationIP
	}
	if c.Metadata.DstIP != "" {
		return c.Metadata.DstIP
	}
	return c.Metadata.SourceIP
}

type Column int

const (
	Host Column = iota
	Process
	Network
	Chain
	Upload
	Download
	Rule
)

type Order struct {
	Column Column
	Desc   bool
}

// Keep a separator even for empty fields: a query may span field or chain boundaries.
func (c *Record) appendSearchText(dst []byte) []byte {
	m := &c.Metadata
	for _, field := range [...]string{c.Host(), m.Process, m.ProcessPath, m.Network, m.DestinationPort, m.SourceIP, m.SourcePort} {
		dst = append(dst, field...)
		dst = append(dst, ' ')
	}
	for i, name := range c.Chains {
		if i != 0 {
			dst = append(dst, ' ')
		}
		dst = append(dst, name...)
	}
	dst = c.appendDestination(append(dst, ' '))
	for _, field := range [...]string{m.SniffHost, m.InboundName, m.Type, m.RemoteDestination, c.Rule, c.RulePayload} {
		dst = append(dst, ' ')
		dst = append(dst, field...)
	}
	return dst
}

func containsTerm(text, term []byte) bool {
	for i, b := range text {
		if b >= utf8.RuneSelf || ('A' <= b && b <= 'Z') {
			text = lowerSearchText(text, i)
			break
		}
	}
	return bytes.Contains(text, term)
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

// View sorts a separate index so searches and column clicks never mutate a
// controller snapshot, including a paused view of that snapshot.
func View(records []Record, query string, order Order) []*Record {
	term := []byte(strings.ToLower(strings.TrimSpace(query)))
	var text []byte
	rows := make([]*Record, 0, len(records))
	for i := range records {
		c := &records[i]
		if len(term) != 0 {
			text = c.appendSearchText(text[:0])
			if !containsTerm(text, term) {
				continue
			}
		}
		rows = append(rows, c)
	}
	slices.SortFunc(rows, func(a, b *Record) int {
		var n int
		switch order.Column {
		case Host:
			n = strings.Compare(a.Host(), b.Host())
		case Process:
			n = strings.Compare(a.Metadata.Process, b.Metadata.Process)
		case Network:
			n = strings.Compare(a.Metadata.Network, b.Metadata.Network)
		case Chain:
			n = slices.Compare(a.Chains, b.Chains)
		case Rule:
			n = strings.Compare(a.Rule, b.Rule)
		case Upload:
			n = cmp.Compare(a.Upload, b.Upload)
		case Download:
			n = cmp.Compare(a.Download, b.Download)
		}
		if order.Desc {
			n = -n
		}
		if n == 0 {
			return strings.Compare(a.ID, b.ID)
		}
		return n
	})
	return rows
}
