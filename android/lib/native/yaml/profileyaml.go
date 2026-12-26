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
	case "parse":
	default:
		return nil, fmt.Errorf("unknown YAML operation %q", mode)
	}
	var document yaml.Node
	if err := yaml.Unmarshal(input, &document); err != nil {
		return nil, err
	}
	var aliases bool
	if err := prepare(&document, &aliases); err != nil {
		return nil, err
	}
	if aliases {
		// The decoder's alias budget and cycle detection are document-wide.
		// Validate before projecting individual maps into JSON.
		var validated any
		if err := document.Decode(&validated); err != nil {
			return nil, err
		}
	}
	value, err := project(&document, target, mode == "override")
	if err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

func prepare(node *yaml.Node, aliases *bool) error {
	switch node.Kind {
	case yaml.AliasNode:
		*aliases = true
	case yaml.ScalarNode:
		if node.ShortTag() == "!!timestamp" {
			if node.Style&yaml.TaggedStyle != 0 {
				var validated string
				if err := node.Decode(&validated); err != nil {
					return err
				}
			}
			// JSON has no timestamp type. Keep the YAML spelling, including
			// in mapping keys and aliases, instead of formatting a time.Time.
			node.Tag = "!!str"
		}
	default:
		for _, child := range node.Content {
			if err := prepare(child, aliases); err != nil {
				return err
			}
		}
	}
	return nil
}

func project(node *yaml.Node, target schema, override bool) (any, error) {
	for node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	switch node.Kind {
	case 0:
		return nil, nil // An empty YAML stream.
	case yaml.DocumentNode:
		return project(node.Content[0], target, override)
	case yaml.MappingNode:
		// Let yaml.v3 handle duplicate checking and merge precedence while
		// retaining scalar nodes for path-specific conversions after a merge.
		// Mihomo decodes provider and other config maps with string keys.
		// Resolving keys as any would turn a provider named 00123 into 83.
		var fields map[string]yaml.Node
		if err := node.Decode(&fields); err != nil {
			return nil, err
		}
		object := make(map[string]any, len(fields))
		for name, child := range fields {
			var field schema
			if target != nil {
				field = target.child(name, override)
			}
			value, err := project(&child, field, override)
			if err != nil {
				return nil, err
			}
			object[name] = value
		}
		return object, nil
	case yaml.SequenceNode:
		listType, _ := target.(sequence)
		list := make([]any, len(node.Content))
		for i, child := range node.Content {
			value, err := project(child, listType.item, override)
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
