// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package override applies the YAML patch operations used by Android.
package override

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const MaxSize = 256 << 10

var ErrInvalid = errors.New("覆写必须是单个 YAML 映射，且不超过 256 KiB。")

func mapping(raw io.Reader) (*orderedMap, error) {
	decoder := yaml.NewDecoder(raw)
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil || len(doc.Content) != 1 {
		return nil, ErrInvalid
	}
	var values map[string]any
	if err := doc.Decode(&values); err != nil || values == nil {
		return nil, ErrInvalid
	}
	var extra yaml.Node
	if decoder.Decode(&extra) != io.EOF {
		return nil, ErrInvalid
	}
	return withOrder(values, doc.Content[0]).(*orderedMap), nil
}

// Validate accepts an empty patch as a request to clear the saved override.
func Validate(patch string) error {
	_, err := parsePatch(patch)
	return err
}

func parsePatch(patch string) (*orderedMap, error) {
	if len(patch) > MaxSize {
		return nil, ErrInvalid
	}
	if strings.TrimSpace(patch) == "" {
		return nil, nil
	}
	return mapping(strings.NewReader(patch))
}

func Apply(source []byte, patch string) ([]byte, error) {
	values, err := parsePatch(patch)
	if err != nil {
		return nil, err
	}
	if values == nil || len(values.keys) == 0 {
		return source, nil
	}
	root, err := mapping(bytes.NewReader(source))
	if err != nil {
		return nil, errors.New("原始配置必须是单个 YAML 映射。")
	}
	apply(root, values, "")
	return yaml.Marshal(root)
}

type fieldKind int

const (
	generic fieldKind = iota
	scalar
	object
	mappingField
	list
	namedList
	rules
)

// Keep these field categories aligned with Android's compiler/schema/behavior.rs.
var schema = map[string]map[string]fieldKind{
	"": fields(
		"port socks-port mixed-port redir-port allow-lan bind-address mode log-level ipv6 external-controller external-controller-tls external-doh-server secret unified-delay geodata-mode tcp-concurrent find-process-mode keep-alive-interval keep-alive-idle interface-name routing-mark geosite-matcher global-client-fingerprint geo-auto-update geo-update-interval",
		"dns external-controller-cors profile tun sniffer geox-url clash-for-android",
		"hosts rule-providers proxy-providers sub-rules", "authentication skip-auth-prefixes lan-allowed-ips lan-disallowed-ips", "proxies proxy-groups", "rules"),
	"dns": fields("enable cache-algorithm prefer-h3 listen ipv6 use-hosts use-system-hosts respect-rules enhanced-mode fake-ip-range fake-ip-range6 fake-ip-filter-mode fake-ip-ttl ipv6-timeout cache-max-size direct-nameserver-follow-policy",
		"fallback-filter", "nameserver-policy proxy-server-nameserver-policy", "nameserver fallback default-nameserver proxy-server-nameserver direct-nameserver fake-ip-filter"),
	"fallback-filter": fields("geoip geoip-code", "", "", "domain ipcidr geosite"),
	"sniffer":         fields("enable force-dns-mapping parse-pure-ip override-destination", "sniff", "", "force-domain skip-domain skip-src-address skip-dst-address"),
	"sniff":           fields("", "HTTP TLS QUIC"),
	"HTTP":            fields("override-destination", "", "", "ports"),
	"TLS":             fields("override-destination", "", "", "ports"),
	"QUIC":            fields("override-destination", "", "", "ports"),
	"tun": fields("enable stack auto-route auto-detect-interface auto-redirect mtu gso gso-max-size strict-route disable-icmp-forwarding endpoint-independent-nat",
		"", "", "dns-hijack route-address route-exclude-address include-package exclude-package"),
	"external-controller-cors": fields("allow-private-network", "", "", "allow-origins"),
	"profile":                  fields("store-selected store-fake-ip"),
	"geox-url":                 fields("geoip mmdb geosite"),
	"clash-for-android":        fields("append-system-dns"),
}

func fields(groups ...string) map[string]fieldKind {
	result := make(map[string]fieldKind)
	for i, group := range groups {
		for _, key := range strings.Fields(group) {
			result[key] = fieldKind(i + 1)
		}
	}
	return result
}

func literal(key string) string {
	if len(key) >= 2 && key[0] == '<' && key[len(key)-1] == '>' {
		return key[1 : len(key)-1]
	}
	return key
}

func splitKey(key string) (string, string) {
	if unescaped := literal(key); unescaped != key {
		return unescaped, ""
	}
	for _, suffix := range []string{"-start", "-end", "-merge", "-force"} {
		if base, ok := strings.CutSuffix(key, suffix); ok && base != "" {
			return base, suffix
		}
	}
	if base, ok := strings.CutPrefix(key, "+"); ok && base != "" {
		return base, "-start"
	}
	if base, ok := strings.CutSuffix(key, "+"); ok && base != "" {
		return base, "-end"
	}
	return key, ""
}

func apply(target, patch *orderedMap, scope string) {
	groups := make(map[string]map[string][]any)
	order := make([]string, 0, len(patch.keys))
	for _, key := range patch.keys {
		base, operation := splitKey(key)
		if groups[base] == nil {
			groups[base] = make(map[string][]any)
			order = append(order, base)
		}
		groups[base][operation] = append(groups[base][operation], patch.values[key])
	}
	for _, key := range order {
		ops := groups[key]
		if force := ops["-force"]; len(force) != 0 {
			target.set(key, rawValue(force[len(force)-1]))
			continue
		}
		kind := schema[scope][key]
		value, present := target.values[key]
		if replacements := ops[""]; len(replacements) != 0 {
			next := replacements[len(replacements)-1]
			if child, ok := next.(*orderedMap); ok && (kind == object || kind == generic) {
				current := asMap(value)
				childScope := ""
				if kind == object {
					childScope = key
				}
				apply(current, child, childScope)
				value = current
			} else {
				value = rawValue(next)
			}
			present = true
		}
		switch kind {
		case list, namedList, rules:
			base, _ := value.([]any)
			if replacement := ops[""]; len(replacement) != 0 {
				base = items(replacement[len(replacement)-1:])
			}
			var terminal []any
			if kind == rules {
				for i, entry := range base {
					if text, ok := entry.(string); ok {
						head, _, _ := strings.Cut(text, ",")
						if strings.EqualFold(strings.TrimSpace(head), "MATCH") {
							base, terminal = base[:i], base[i:]
							break
						}
					}
				}
			}
			merged := slices.Concat(items(ops["-start"]), base, items(ops["-merge"]), items(ops["-end"]), terminal)
			if kind == namedList {
				merged = uniqueNames(merged)
			}
			value, present = merged, true
		case generic, mappingField, object:
			for _, next := range ops["-merge"] {
				value, present = merge(value, next), true
			}
			if kind == generic && len(ops["-start"])+len(ops["-end"]) != 0 {
				base, _ := value.([]any)
				value, present = slices.Concat(items(ops["-start"]), base, items(ops["-end"])), true
			}
		}
		if present {
			target.set(key, value)
		}
	}
}

func asMap(value any) *orderedMap {
	if m, ok := value.(*orderedMap); ok {
		return m
	}
	return &orderedMap{values: make(map[string]any)}
}

func merge(target, patch any) any {
	if m, ok := patch.(*orderedMap); ok {
		out := asMap(target)
		for _, key := range m.keys {
			name := literal(key)
			out.set(name, merge(out.values[name], m.values[key]))
		}
		return out
	}
	return rawValue(patch)
}

func rawValue(value any) any {
	switch v := value.(type) {
	case *orderedMap:
		return merge(nil, v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = rawValue(item)
		}
		return out
	default:
		return value
	}
}

func items(values []any) []any {
	var out []any
	for _, value := range values {
		switch v := rawValue(value).(type) {
		case nil:
		case []any:
			out = append(out, v...)
		default:
			out = append(out, v)
		}
	}
	return out
}

func uniqueNames(items []any) []any {
	seen := make(map[string]bool)
	result := make([]any, 0, len(items))
	for i := len(items) - 1; i >= 0; i-- {
		item := items[i]
		var name string
		if m, ok := item.(*orderedMap); ok {
			name, _ = m.values["name"].(string)
		}
		name = strings.TrimSpace(name)
		if name == "" || !seen[name] {
			result = append(result, item)
			seen[name] = true
		}
	}
	slices.Reverse(result)
	return result
}
