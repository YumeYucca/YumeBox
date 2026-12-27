package profileyaml

import (
	"bytes"
	"encoding/json"

	"go.yaml.in/yaml/v3"
)

type member struct {
	name  string
	value any
}

type orderedObject []member

func (o orderedObject) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, field := range o {
		if i != 0 {
			out.WriteByte(',')
		}
		name, _ := json.Marshal(field.name)
		value, err := json.Marshal(field.value)
		if err != nil {
			return nil, err
		}
		out.Write(name)
		out.WriteByte(':')
		out.Write(value)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

func (p *projector) projectMapping(node *yaml.Node, target schema) (orderedObject, error) {
	if _, ordered := target.(orderedDictionary); ordered {
		return p.projectOrderedMap(node)
	}
	// Delegate duplicate checks and merge precedence to yaml.v3. Walk
	// the underlying nodes only to recover the order of its decoded keys.
	var fields map[string]yaml.Node
	if err := node.Decode(&fields); err != nil {
		return nil, err
	}
	object := make(orderedObject, 0, len(fields))
	var order map[*yaml.Node]bool
	err := walkMappingKeys(node, &order, func(name string) error {
		child, ok := fields[name]
		if !ok {
			return nil
		}
		delete(fields, name)
		var field schema
		if target != nil {
			field = target.child(name, p.override)
		}
		value, err := p.project(&child, field)
		if err == nil {
			object = append(object, member{name, value})
		}
		return err
	})
	return object, err
}

func walkMappingKeys(node *yaml.Node, lookedUp *map[*yaml.Node]bool, visit func(string) error) error {
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	if *lookedUp != nil {
		if (*lookedUp)[node] {
			return nil
		}
		(*lookedUp)[node] = true
	}
	var merge *yaml.Node
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i]
		if key.Kind == yaml.ScalarNode && key.Value == "<<" && key.ShortTag() == "!!merge" {
			merge = node.Content[i+1]
			continue
		}
		var name string
		if err := key.Decode(&name); err != nil {
			return err
		}
		if err := visit(name); err != nil {
			return err
		}
	}
	if merge == nil {
		return nil
	}
	if *lookedUp == nil {
		*lookedUp = map[*yaml.Node]bool{node: true}
	}
	if merge.Kind != yaml.SequenceNode {
		return walkMappingKeys(merge, lookedUp, visit)
	}
	for _, child := range merge.Content {
		if err := walkMappingKeys(child, lookedUp, visit); err != nil {
			return err
		}
	}
	return nil
}

// Mihomo's OrderedMap decodes pairs independently. A duplicate updates the
// first position, and an unquoted << is a literal key in this decoder.
func (p *projector) projectOrderedMap(node *yaml.Node) (orderedObject, error) {
	object := make(orderedObject, 0, len(node.Content)/2)
	positions := make(map[string]int, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		var name string
		if err := node.Content[i].Decode(&name); err != nil {
			return nil, err
		}
		value, err := p.project(node.Content[i+1], nil)
		if err != nil {
			return nil, err
		}
		if position, exists := positions[name]; exists {
			object[position].value = value
			continue
		}
		positions[name] = len(object)
		object = append(object, member{name, value})
	}
	return object, nil
}
