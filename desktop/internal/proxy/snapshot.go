// SPDX-License-Identifier: AGPL-3.0-only

package proxy

import (
	"encoding/json"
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
		state.Groups = append(state.Groups, name)
	}
	sort.Strings(state.Groups)
	return state
}

func (p Node) Delay() int {
	if len(p.History) == 0 {
		return 0
	}
	return p.History[len(p.History)-1].Delay
}

// Members returns a filtered copy so sorting never changes the controller order.
func (s *Snapshot) Members(group, query, order string) []Member {
	term := strings.ToLower(strings.TrimSpace(query))
	nodes := s.Proxies[group].All
	items := make([]Member, 0, len(nodes))
	for _, n := range nodes {
		if strings.Contains(strings.ToLower(string(n)), term) {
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
