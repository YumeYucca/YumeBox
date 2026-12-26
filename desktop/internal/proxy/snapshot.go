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
	"encoding/json"
	"maps"
	"slices"
	"sort"
	"strings"
)

// Controllers may return proxy names or objects with a name in a group's all array.
type Member string

func (m *Member) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '{' {
		var p struct{ Name string }
		if err := json.Unmarshal(raw, &p); err != nil {
			return err
		}
		*m = Member(p.Name)
		return nil
	}
	return json.Unmarshal(raw, (*string)(m))
}

type Node struct {
	Type    string
	Icon    string
	Now     string
	All     []Member
	History []struct{ Delay int }
}

type Snapshot struct {
	Mode    string
	Proxies map[string]Node
	Groups  []string
}

func NewSnapshot(mode string, nodes map[string]Node) *Snapshot {
	state := &Snapshot{Mode: mode, Proxies: nodes}
	remaining := make(map[string]bool)
	for name, p := range state.Proxies {
		if p.All == nil || name == "" {
			continue
		}
		seen := make(map[Member]bool, len(p.All))
		unique := p.All[:0]
		for _, n := range p.All {
			if n != "" && !seen[n] {
				unique = append(unique, n)
				seen[n] = true
			}
		}
		p.All = unique
		state.Proxies[name] = p
		remaining[name] = true
	}

	// YumeBox follows GLOBAL.all, which can also contain individual proxies.
	for _, member := range nodes["GLOBAL"].All {
		name := string(member)
		if remaining[name] {
			state.Groups = append(state.Groups, name)
			delete(remaining, name)
		}
	}
	state.Groups = append(state.Groups, slices.Sorted(maps.Keys(remaining))...)
	return state
}

func (p Node) Delay() int {
	if len(p.History) == 0 {
		return 0
	}
	return p.History[len(p.History)-1].Delay
}

// ExitNode follows nested selections. A controller may report a cycle.
func (s *Snapshot) ExitNode(group string) string {
	node := s.Proxies[group].Now
	for range len(s.Groups) {
		next := s.Proxies[node].Now
		if next == "" || next == node {
			break
		}
		node = next
	}
	return node
}

// Members returns a filtered copy so sorting never changes the controller order.
func (s *Snapshot) Members(group, query, order string) []Member {
	term := strings.ToLower(strings.TrimSpace(query))
	nodes := s.Proxies[group].All
	items := make([]Member, 0, len(nodes))
	for _, n := range nodes {
		if term == "" || strings.Contains(strings.ToLower(string(n)), term) {
			items = append(items, n)
		}
	}
	switch order {
	case "按名称":
		slices.Sort(items)
	case "按延迟":
		sort.SliceStable(items, func(i, j int) bool {
			left := s.Proxies[string(items[i])].Delay()
			right := s.Proxies[string(items[j])].Delay()
			return left > 0 && (right <= 0 || left < right)
		})
	}
	return items
}

// PreferredGroup keeps the last selection while it is still present.
func (s *Snapshot) PreferredGroup(previous string) string {
	if s == nil || len(s.Groups) == 0 {
		return ""
	}
	if slices.Contains(s.Groups, previous) {
		return previous
	}
	for _, name := range s.Groups {
		if strings.EqualFold(s.Proxies[name].Type, "Selector") && name != "GLOBAL" {
			return name
		}
	}
	return s.Groups[0]
}
