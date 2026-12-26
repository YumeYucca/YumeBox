package profileyaml

import (
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

//go:generate go run ./internal/genschema ../../../kernel/sources/mihomo/config/config.go

// The generated schema describes only destinations, never values. Follow it
// after alias/merge resolution, without filling missing fields in a patch.
type schema interface {
	child(key string, override bool) schema
}

type object map[string]schema
type sequence struct{ item schema }
type dictionary struct{ value schema }
type decoder func(*yaml.Node) (any, error)

func (s object) child(key string, override bool) schema {
	if override {
		key = baseKey(key)
	}
	return s[key]
}

func (s dictionary) child(string, bool) schema { return s.value }
func (sequence) child(string, bool) schema     { return nil }
func (decoder) child(string, bool) schema      { return nil }

func scalar[T any]() decoder {
	return func(n *yaml.Node) (any, error) {
		var value T
		// Large rule lists are almost entirely strings. Avoid creating a
		// decoder for every ordinary string; explicit tags still need validation.
		if _, ok := any(value).(string); ok && n.Style&yaml.TaggedStyle == 0 {
			return n.Value, nil
		}
		err := n.Decode(&value)
		return value, err
	}
}

// Match compiler/patch/keys.rs for schema lookup only. Rust must still see
// the original key to distinguish replace, merge, force and list operations.
func baseKey(key string) string {
	if len(key) >= 2 && key[0] == '<' && key[len(key)-1] == '>' {
		return key[1 : len(key)-1]
	}
	for _, suffix := range []string{"-start", "-end", "-merge", "-force"} {
		if base, ok := strings.CutSuffix(key, suffix); ok && base != "" {
			return base
		}
	}
	if base, ok := strings.CutPrefix(key, "+"); ok {
		return base
	}
	return strings.TrimSuffix(key, "+")
}

func init() {
	// RawConfig leaves these as map[string]any. The downstream provider
	// decoder uses WeaklyTypedInput; reality short IDs are opaque hex strings.
	providers := dictionary{object{"path": decoder(providerPath)}}
	rawConfig["proxy-providers"] = providers
	rawConfig["rule-providers"] = providers
	rawConfig["proxies"] = sequence{object{"reality-opts": object{"short-id": scalar[string]()}}}
}

func providerPath(n *yaml.Node) (any, error) {
	var value any
	if err := n.Decode(&value); err != nil {
		return nil, err
	}
	switch v := value.(type) {
	case int, int64, uint64:
		return fmt.Sprint(v), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	}
	return value, nil
}
