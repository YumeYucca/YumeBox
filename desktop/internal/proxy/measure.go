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

package proxy

import (
	"maps"
	"slices"
)

// Measurements is owned by the session. Only the probes run on worker
// goroutines. All requests share the same concurrency limit and queue.
type Measurements struct {
	waiting []Member
	active  int
	results map[Member]Measurement
}

type Measurement struct {
	Exit    string
	Delay   int
	Pending bool
}

func (m *Measurements) Enqueue(names []Member) {
	if m.results == nil {
		m.results = make(map[Member]Measurement)
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		if old, ok := m.results[name]; ok && (old.Pending || len(names) > 1) {
			continue
		}
		m.results[name] = Measurement{Pending: true}
		m.waiting = append(m.waiting, name)
	}
	// A direct click takes the next slot even if a bulk test already
	// queued this member. Leave the other members in their original order.
	if len(names) == 1 {
		if i := slices.Index(m.waiting, names[0]); i > 0 {
			copy(m.waiting[1:i+1], m.waiting[:i])
			m.waiting[0] = names[0]
		}
	}
}

func (m *Measurements) Pending(name Member) bool {
	return m.results[name].Pending
}

func (m *Measurements) Next() (Member, bool) {
	if m.active >= 6 || len(m.waiting) == 0 {
		return "", false
	}
	name := m.waiting[0]
	m.waiting = m.waiting[1:]
	m.active++
	return name, true
}

// Finish merges a completed batch into the latest snapshot so a concurrent
// selection is preserved. A group delay belongs to the route that was probed.
func (m *Measurements) Finish(name Member, result Measurement, latest *Snapshot) *Snapshot {
	if m.active > 0 {
		m.active--
	}
	if m.results != nil {
		m.results[name] = result
	}
	if m.active > 0 || len(m.waiting) > 0 {
		return nil
	}
	results := m.results
	*m = Measurements{}
	if latest == nil {
		return nil
	}
	next := *latest
	next.Proxies = maps.Clone(latest.Proxies)
	for member, value := range results {
		key := string(member)
		node, ok := latest.Proxies[key]
		if !ok || latest.ExitNode(key) != value.Exit {
			continue
		}
		node.History = []struct{ Delay int }{{value.Delay}}
		next.Proxies[key] = node
	}
	return &next
}
