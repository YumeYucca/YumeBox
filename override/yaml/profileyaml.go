// Package profileyaml converts Mihomo profiles and YAML fragments to and from JSON.
package profileyaml

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Convert is shared by the Android C ABI and host CLI. Generic YAML has no
// profile schema; only an override may interpret key modifiers.
func Convert(input []byte, mode string) ([]byte, error) {
	var target schema
	switch mode {
	case "marshal":
		return Marshal(input)
	case "profile", "override":
		target = rawConfig
	case "host":
		target = hostConfig
	case "parse":
	default:
		return nil, fmt.Errorf("unknown YAML operation %q", mode)
	}
	var document yaml.Node
	if err := yaml.Unmarshal(input, &document); err != nil {
		return nil, err
	}
	projection := projector{override: mode == "override"}
	nodes, err := prepare(&document)
	if err != nil {
		return nil, err
	}
	// Decode of a map[string]yaml.Node leaves its values unexpanded. Bound
	// recursive projection across the whole document, including OrderedMaps.
	projection.remaining = max(100_000, nodes*4)
	value, err := projection.project(&document, target)
	if err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

func prepare(node *yaml.Node) (int, error) {
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!timestamp" {
		if node.Style&yaml.TaggedStyle != 0 {
			var validated string
			if err := node.Decode(&validated); err != nil {
				return 0, err
			}
		}
		// JSON has no timestamp type. Keep the YAML spelling for scripts.
		node.Tag = "!!str"
	}
	nodes := 1
	for _, child := range node.Content {
		count, err := prepare(child)
		if err != nil {
			return 0, err
		}
		nodes += count
	}
	return nodes, nil
}

type projector struct {
	override  bool
	remaining int
	aliases   map[*yaml.Node]bool
}

func (p *projector) project(node *yaml.Node, target schema) (any, error) {
	p.remaining--
	if p.remaining < 0 {
		return nil, errors.New("YAML contains excessive alias expansion")
	}
	if node.Kind == yaml.AliasNode {
		if p.aliases[node.Alias] {
			return nil, fmt.Errorf("line %d: anchor %q contains itself", node.Line, node.Value)
		}
		if p.aliases == nil {
			p.aliases = make(map[*yaml.Node]bool)
		}
		p.aliases[node.Alias] = true
		defer delete(p.aliases, node.Alias)
		return p.project(node.Alias, target)
	}
	switch node.Kind {
	case 0:
		return nil, nil // An empty YAML stream.
	case yaml.DocumentNode:
		return p.project(node.Content[0], target)
	case yaml.MappingNode:
		return p.projectMapping(node, target)
	case yaml.SequenceNode:
		listType, _ := target.(sequence)
		list := make([]any, len(node.Content))
		for i, child := range node.Content {
			value, err := p.project(child, listType.item)
			if err != nil {
				return nil, err
			}
			list[i] = value
		}
		return list, nil
	case yaml.ScalarNode:
		return projectScalar(node, target)
	default:
		return nil, fmt.Errorf("line %d: unsupported YAML node kind %d", node.Line, node.Kind)
	}
}

func projectScalar(node *yaml.Node, target schema) (any, error) {
	tag := node.ShortTag()
	if decode, ok := target.(decoder); ok && tag != "!!null" {
		if value, err := decode(node); err == nil {
			return value, nil
		}
		// A sparse patch may still replace this value. Leave validation to
		// the kernel rather than dropping it or inventing a default.
	}
	if tag == "!!str" {
		return node.Value, nil
	}
	var value any
	if err := node.Decode(&value); err != nil {
		return nil, err
	}
	if _, isFloat := value.(float64); isFloat {
		// If YAML resolved a decimal as a float, keep the decimal spelling
		// rather than rounding it to float64 (including integers beyond uint64).
		decimal := strings.TrimPrefix(strings.ReplaceAll(node.Value, "_", ""), "+")
		if decimal != "" && (decimal[0] == '-' || decimal[0] >= '0' && decimal[0] <= '9') && json.Valid([]byte(decimal)) {
			return json.Number(decimal), nil
		}
	}
	return value, nil
}

// Marshal preserves the caller's schema order and exact JSON numbers. Decoding
// into map[string]any would lose that order before yaml.v3 sees the keys.
func Marshal(input []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.UseNumber()
	root, err := readNode(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			err = errors.New("expected a single JSON document")
		}
		return nil, err
	}
	return yaml.Marshal(root)
}

func readNode(decoder *json.Decoder) (*yaml.Node, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	node := &yaml.Node{Kind: yaml.ScalarNode}
	switch value := token.(type) {
	case json.Delim:
		node.Kind = yaml.MappingNode
		if value == '[' {
			node.Kind = yaml.SequenceNode
		}
		for decoder.More() {
			child, err := readNode(decoder)
			if err != nil {
				return nil, err
			}
			node.Content = append(node.Content, child)
		}
		_, err = decoder.Token() // matching closing delimiter
	case string:
		node.SetString(value)
	case json.Number:
		node.Value = value.String()
		if tag := node.ShortTag(); tag != "!!int" && tag != "!!float" {
			return nil, fmt.Errorf("JSON number %q cannot be represented as a yaml.v3 number", value)
		}
	case bool:
		node.Value = fmt.Sprint(value)
	case nil:
		node.Value = "null"
	}
	return node, err
}
