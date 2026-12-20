// SPDX-License-Identifier: AGPL-3.0-only

package model

import (
	"strings"
	"time"
)

// A sample has one authoritative total and two independent breakdowns. Never
// sum the breakdowns into the total: the same byte belongs to both dimensions.
type Attribution struct {
	Process string
	Node    string
	Up      int64
	Down    int64
}
type Breakdown struct {
	Kind string
	Name string
	Up   int64
	Down int64
}
type Usage struct {
	Day      string
	Up, Down int64
}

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

const SampleCount = 45

type Rate struct{ Up, Down int64 }

type Metrics struct {
	Rates                      [SampleCount]Rate
	UploadTotal, DownloadTotal int64
	Connections                []Record
	Closed                     []Record
	Up, Down                   int64
	Sampled                    time.Time
	History                    []Usage
}

func (m *Metrics) Compare(old *Metrics) {
	m.Sampled = time.Now()
	if old.Sampled.IsZero() {
		return
	}
	elapsed := m.Sampled.Sub(old.Sampled).Seconds()
	if elapsed <= 0 {
		return
	}
	m.Up = int64(float64(max(0, m.UploadTotal-old.UploadTotal)) / elapsed)
	m.Down = int64(float64(max(0, m.DownloadTotal-old.DownloadTotal)) / elapsed)
	// A long gap (for instance, suspend) starts a fresh chart.
	if elapsed <= 5 {
		copy(m.Rates[:], old.Rates[1:])
		m.Rates[SampleCount-1] = Rate{m.Up, m.Down}
	}
	open := make(map[string]bool, len(m.Connections))
	for _, line := range m.Connections {
		open[line.ID] = true
	}
	for _, line := range old.Connections {
		if !open[line.ID] {
			m.Closed = append(m.Closed, line)
		}
	}
	m.Closed = append(m.Closed, old.Closed...)
	if len(m.Closed) > 500 {
		m.Closed = m.Closed[:500]
	}
}

func (m *Metrics) Attribution(old *Metrics) []Attribution {
	previous := make(map[string]Record, len(old.Connections))
	for _, c := range old.Connections {
		previous[c.ID] = c
	}
	list := make([]Attribution, 0, len(m.Connections))
	for _, c := range m.Connections {
		before := previous[c.ID]
		process := c.Metadata.Process
		if process == "" {
			process = c.Metadata.ProcessPath
		}
		node := ""
		if len(c.Chains) > 0 {
			node = c.Chains[0]
		}
		list = append(list, Attribution{Process: process, Node: node, Up: c.Upload - before.Upload, Down: c.Download - before.Download})
	}
	return list
}
