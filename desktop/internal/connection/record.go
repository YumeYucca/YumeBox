// SPDX-License-Identifier: AGPL-3.0-only

package connection

import (
	"cmp"
	"net"
	"slices"
	"strings"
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
	if host != "" && port != "" {
		return net.JoinHostPort(host, port)
	}
	return host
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

// View sorts a separate index so searches and column clicks never mutate a
// controller snapshot, including a paused view of that snapshot.
func View(records []Record, query string, order Order) []*Record {
	term := strings.ToLower(strings.TrimSpace(query))
	rows := make([]*Record, 0, len(records))
	for i := range records {
		c := &records[i]
		if term != "" {
			m := c.Metadata
			fields := []string{c.Host(), m.Process, m.ProcessPath, m.Network, m.DestinationPort, m.SourceIP, m.SourcePort, strings.Join(c.Chains, " "), c.Destination(), m.SniffHost, m.InboundName, m.Type, m.RemoteDestination, c.Rule, c.RulePayload}
			if !strings.Contains(strings.ToLower(strings.Join(fields, " ")), term) {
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
