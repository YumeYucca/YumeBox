// SPDX-License-Identifier: AGPL-3.0-only

package connection

import "strings"

type Record struct {
	ID, Rule, RulePayload, Start string
	Chains                       []string
	Upload, Download             int64
	Metadata                     struct{ Host, DstIP, DstPort, DestinationIP, DestinationPort, Network, Process, ProcessPath, SourceIP, SourcePort, Type string }
}

func (c Record) Host() string {
	if c.Metadata.Host != "" {
		return c.Metadata.Host
	}
	return c.Metadata.DestinationIP
}

// Filter keeps the original controller ordering for both active and closed records.
func Filter(records []Record, query string) []Record {
	if query == "" {
		return records
	}
	term := strings.ToLower(query)
	var matches []Record
	for _, c := range records {
		m := c.Metadata
		fields := []string{
			c.Host(), m.Process, m.ProcessPath, m.Network, m.DestinationPort,
			m.SourceIP, m.SourcePort, strings.Join(c.Chains, " "), m.DestinationIP,
			c.Rule, c.RulePayload,
		}
		if strings.Contains(strings.ToLower(strings.Join(fields, " ")), term) {
			matches = append(matches, c)
		}
	}
	return matches
}
