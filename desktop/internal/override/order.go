// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package override

import (
	"bytes"
	"encoding/json"
	"slices"

	"go.yaml.in/yaml/v3"
)

// Preserve the order of source fields and patch operations. Mihomo uses the
// order in maps such as dns.nameserver-policy, and two aliases of the same
// modifier (for example rules-start and +rules) run in document order.
type orderedMap struct {
	keys   []string
	values map[string]any
}

// ProfileJSON preserves DNS policy order when passing a YAML document to JS.
func ProfileJSON(raw []byte) ([]byte, error) {
	root, err := mapping(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return json.Marshal(root)
}

func (m *orderedMap) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, key := range m.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		name, _ := json.Marshal(key)
		value, err := json.Marshal(m.values[key])
		if err != nil {
			return nil, err
		}
		b.Write(name)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func (m *orderedMap) set(key string, value any) {
	if _, exists := m.values[key]; !exists {
		m.keys = append(m.keys, key)
	}
	m.values[key] = value
}

func (m *orderedMap) MarshalYAML() (any, error) {
	return valueNode(m)
}

func valueNode(value any) (*yaml.Node, error) {
	switch v := value.(type) {
	case *orderedMap:
		return mappingNode(v)
	case string:
		// Rule and provider lists contain many strings. Encode them as scalar
		// nodes directly instead of serializing and parsing each one.
		var node yaml.Node
		node.SetString(v)
		return &node, nil
	case []any:
		node := yaml.Node{Kind: yaml.SequenceNode, Content: make([]*yaml.Node, 0, len(v))}
		for _, item := range v {
			child, err := valueNode(item)
			if err != nil {
				return nil, err
			}
			node.Content = append(node.Content, child)
		}
		return &node, nil
	default:
		var node yaml.Node
		err := node.Encode(value)
		return &node, err
	}
}

func mappingNode(m *orderedMap) (*yaml.Node, error) {
	node := yaml.Node{Kind: yaml.MappingNode, Content: make([]*yaml.Node, 0, 2*len(m.keys))}
	for _, key := range m.keys {
		value, err := valueNode(m.values[key])
		if err != nil {
			return nil, err
		}
		name := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
		node.Content = append(node.Content, name, value)
	}
	return &node, nil
}

// Use the decoder's values (including merge precedence and alias limits).
// Walk the parsed nodes only to recover the order and child positions.
func withOrder(value any, node *yaml.Node) any {
	if node != nil && node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	switch v := value.(type) {
	case map[string]any:
		m := asMap(nil)
		visitFields(node, make(map[*yaml.Node]bool), func(key string, child *yaml.Node) {
			if entry, exists := v[key]; exists {
				if _, seen := m.values[key]; !seen {
					m.set(key, withOrder(entry, child))
				}
			}
		})
		if len(m.keys) < len(v) {
			var remaining []string
			for key := range v {
				if _, seen := m.values[key]; !seen {
					remaining = append(remaining, key)
				}
			}
			slices.Sort(remaining)
			for _, key := range remaining {
				m.set(key, withOrder(v[key], nil))
			}
		}
		return m
	case []any:
		for i, item := range v {
			var child *yaml.Node
			if node != nil && node.Kind == yaml.SequenceNode && i < len(node.Content) {
				child = node.Content[i]
			}
			v[i] = withOrder(item, child)
		}
	}
	return value
}

func visitFields(node *yaml.Node, visited map[*yaml.Node]bool, visit func(string, *yaml.Node)) {
	if node == nil {
		return
	}
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	if node == nil || node.Kind != yaml.MappingNode || visited[node] {
		return
	}
	visited[node] = true
	var merged *yaml.Node
	for i := 0; i < len(node.Content); i += 2 {
		key, child := node.Content[i], node.Content[i+1]
		if key.ShortTag() == "!!merge" {
			merged = child
			continue
		}
		var name string
		if key.Decode(&name) == nil {
			visit(name, child)
		}
	}
	if merged != nil && merged.Kind == yaml.SequenceNode {
		for _, child := range merged.Content {
			visitFields(child, visited, visit)
		}
	} else {
		visitFields(merged, visited, visit)
	}
}
