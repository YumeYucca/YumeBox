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

// Parse decodes a YAML document as JSON, using Mihomo's scalar types for the
// profile fields interpreted by the caller.
func Parse(input []byte) ([]byte, error) {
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
	value, err := project(&document, profile)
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

type valueContext uint8

const (
	generic valueContext = iota
	profile
	enableSection
	typedString
	typedBool
)

func (context valueContext) field(key string) valueContext {
	switch context {
	case profile:
		switch key {
		case "tun", "dns":
			return enableSection
		case "secret", "external-controller", "external-controller-tls", "external-controller-pipe",
			"external-controller-unix", "external-doh-server", "external-ui", "external-ui-url", "external-ui-name",
			"ss-config", "vmess-config", "bind-address", "interface-name", "geodata-loader", "geosite-matcher",
			"global-client-fingerprint", "global-ua":
			return typedString
		}
	case enableSection:
		if key == "enable" {
			return typedBool
		}
	}
	return generic
}

func project(node *yaml.Node, context valueContext) (any, error) {
	for node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	switch node.Kind {
	case 0:
		return nil, nil // An empty YAML stream.
	case yaml.DocumentNode:
		return project(node.Content[0], context)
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
			value, err := project(&child, context.field(name))
			if err != nil {
				return nil, err
			}
			object[name] = value
		}
		return object, nil
	case yaml.SequenceNode:
		list := make([]any, len(node.Content))
		for i, child := range node.Content {
			value, err := project(child, generic)
			if err != nil {
				return nil, err
			}
			list[i] = value
		}
		return list, nil
	case yaml.ScalarNode:
		return projectScalar(node, context)
	default:
		return nil, fmt.Errorf("line %d: unsupported YAML node kind %d", node.Line, node.Kind)
	}
}

func projectScalar(node *yaml.Node, context valueContext) (any, error) {
	tag := node.ShortTag()
	if context == typedString && tag != "!!null" {
		var value string
		err := node.Decode(&value)
		return value, err
	}
	if context == typedBool && tag == "!!str" {
		var value bool
		if err := node.Decode(&value); err == nil {
			return value, nil
		}
		// Non-boolean strings can still be values in an override fragment.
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
