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

package config

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"go.yaml.in/yaml/v3"
)

// Only decode fields used for lifecycle decisions, safe file access and
// provider staging. Rules, proxy groups and other kernel data stay opaque.
type runtimeFields struct {
	Launch         model.LaunchSettings `yaml:",inline"`
	Port           int                  `yaml:"mixed-port"`
	HTTPPort       int                  `yaml:"port"`
	SOCKSPort      int                  `yaml:"socks-port"`
	Unix           string               `yaml:"external-controller-unix"`
	Pipe           string               `yaml:"external-controller-pipe"`
	Proxies        []any                `yaml:"proxies"`
	ProxyProviders map[string]any       `yaml:"proxy-providers"`
	RuleProviders  map[string]any       `yaml:"rule-providers"`
	Profile        struct {
		StoreSelected *bool `yaml:"store-selected"`
	} `yaml:"profile"`
}

func (f *runtimeFields) values() map[string]any {
	return map[string]any{
		"mixed-port": f.Port, "tun": f.Launch.Tun,
		"port": f.HTTPPort, "socks-port": f.SOCKSPort,
		"allow-lan": f.Launch.AllowLAN, "bind-address": f.Launch.Bind,
		"external-controller-unix": f.Unix, "external-controller-pipe": f.Pipe,
		"proxies": f.Proxies, "proxy-providers": f.ProxyProviders, "rule-providers": f.RuleProviders,
	}
}

// ParseRuntime is also used by the privileged service. It must validate
// the actual bytes that will reach the kernel, not trust metadata from IPC.
func ParseRuntime(raw []byte) (map[string]any, error) {
	f, err := readFields(raw, true)
	if err != nil {
		return nil, errors.New("内核配置无效")
	}
	return f.values(), nil
}

func readFields(raw []byte, encrypted bool) (runtimeFields, error) {
	var f *runtimeFields
	if err := yaml.Unmarshal(raw, &f); err != nil || f == nil {
		return runtimeFields{}, yamlError(err, encrypted)
	}
	return *f, nil
}

// The source is the launch payload. Only effective overrides require a
// new document. Keep the rollback snapshot independent of the editor.
func compileDocument(source []byte, settings model.Settings, encrypted bool) ([]byte, runtimeFields, error) {
	if settings.Overrides == (model.Overrides{}) {
		f, err := readFields(source, encrypted)
		if err != nil {
			return nil, f, err
		}
		return bytes.Clone(source), f, nil
	}

	var f runtimeFields
	var doc yaml.Node
	if err := yaml.Unmarshal(source, &doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, f, yamlError(err, encrypted)
	}
	if err := doc.Decode(&f); err != nil {
		return nil, f, yamlError(err, encrypted)
	}
	patch, err := overrideFields(settings, nativeEnabled(f.Launch.Tun["enable"]))
	if err != nil {
		return nil, f, err
	}
	if len(patch) == 0 {
		return bytes.Clone(source), f, nil
	}
	root := doc.Content[0]
	if err := applyFields(root, root, patch, f.Launch.Tun); err != nil {
		return nil, f, yamlError(err, encrypted)
	}
	raw, err := yaml.Marshal(&doc)
	if err != nil {
		return nil, f, yamlError(err, encrypted)
	}
	effective, err := readFields(raw, encrypted)
	return raw, effective, err
}

func yamlError(err error, encrypted bool) error {
	if encrypted || err == nil {
		return errors.New("无法解析配置 YAML")
	}
	return fmt.Errorf("无法解析配置 YAML · %w", err)
}

func nativeEnabled(value any) bool {
	if enabled, ok := value.(bool); ok {
		return enabled
	}
	if value, ok := value.(string); ok {
		node := yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
		var enabled bool
		return node.Decode(&enabled) == nil && enabled
	}
	return false
}

// Edit nodes instead of decoding every scalar into Go values. In particular
// a numeric-looking secret, custom tags and quoted strings retain their type.
func applyFields(doc, root *yaml.Node, patch, inheritedTun map[string]any) error {
	for _, key := range slices.Sorted(maps.Keys(patch)) {
		var old *yaml.Node
		for i := 0; i < len(root.Content); i += 2 {
			if root.Content[i].Value == key {
				old = root.Content[i+1]
				break
			}
		}
		v := patch[key]
		if options, ok := v.(map[string]any); ok && key == "tun" {
			if old != nil && (old.Kind == yaml.MappingNode || old.Kind == yaml.AliasNode) {
				if old.Anchor != "" || old.Kind == yaml.AliasNode {
					// Preserve the original anchor for other consumers. Add
					// only our own TUN overrides next to the merge key.
					base := *old
					*old = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{
						{Kind: yaml.ScalarNode, Tag: "!!merge", Value: "<<"}, &base,
					}}
				}
				if err := applyFields(doc, old, options, nil); err != nil {
					return err
				}
				continue
			}
			// Root-level merges can supply tun without a direct tun key.
			merged := make(map[string]any)
			maps.Copy(merged, inheritedTun)
			maps.Copy(merged, options)
			v = merged
		}
		var value yaml.Node
		if err := value.Encode(v); err != nil {
			return err
		}
		if old == nil {
			root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, &value)
			continue
		}
		if old.Anchor != "" {
			moveScalarAnchor(doc, old)
		}
		value.HeadComment, value.LineComment, value.FootComment = old.HeadComment, old.LineComment, old.FootComment
		*old = value
	}
	return nil
}

// Replacing an anchored scalar must not also change unrelated aliases.
// Put its original definition at the first reference, leaving later aliases
// intact. Traverse content only; following alias links would revisit nodes.
func moveScalarAnchor(n, old *yaml.Node) bool {
	if n.Kind == yaml.AliasNode && n.Alias == old {
		copy := *old
		copy.HeadComment, copy.LineComment, copy.FootComment = n.HeadComment, n.LineComment, n.FootComment
		*n = copy
		return true
	}
	for _, child := range n.Content {
		if moveScalarAnchor(child, old) {
			return true
		}
	}
	return false
}
