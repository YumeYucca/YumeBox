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
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestInheritProfileWithoutOverrides(t *testing.T) {
	raw := []byte(`external-controller: 0.0.0.0:9090
secret: from-profile
external-controller-tls: 127.0.0.1:9443
external-controller-cors: {allow-origins: [https://panel.example]}
external-ui: ./web
mixed-port: 7800
port: 8123
socks-port: 1080
allow-lan: true
bind-address: '*'
authentication: [example:password]
geo-auto-update: true
ntp: {enable: true}
dns: {enable: true, listen: '0.0.0.0:53'}
tun: {enable: true, stack: system, mtu: 1500, include-interface: [en0]}
ipv6: true
mode: direct
profile: {store-selected: false}
listeners: [{type: http, port: 8888}]
proxies: [{type: wireguard, private-key: example}]
rule-providers:
  private: {type: file, path: ./rules/a.yaml}
  online: {type: http, url: https://example.org/rules, path: ./lists/remote.yaml}
  implicit: {type: http, url: https://example.org/auto}
`)
	cfg, err := parseProfileYAML(raw, false)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(cfg)
	s := model.Defaults()
	s.RoutingMode = "global"
	s.Port = 9999
	if err := PrepareConfig(cfg, s); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	p := model.Profile{Files: map[string][]byte{"rules/a.yaml": []byte("payload: []")}}
	if err := stageProviders(home, p, cfg); err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(filepath.Join(home, "rules", "a.yaml")); err != nil || string(body) != "payload: []" {
		t.Fatal("provider was not staged at its configured path")
	}
	after, _ := json.Marshal(cfg)
	if !bytes.Equal(before, after) {
		t.Fatal("disabled overrides modified a profile")
	}
	if port, tun, err := RuntimeNetwork(cfg); err != nil || port != 7800 || !tun {
		t.Fatal("runtime did not follow the profile")
	}
	s.Overrides = model.Overrides{Port: true, LAN: true, Mode: true, Tun: true}
	if err := PrepareConfig(cfg, s); err != nil {
		t.Fatal(err)
	}
	tunnel := cfg["tun"].(map[string]any)
	if cfg["mixed-port"] != 9999 || cfg["mode"] != "global" || cfg["allow-lan"] != false ||
		cfg["bind-address"] != "*" || tunnel["enable"] != false || tunnel["mtu"] != 1500 || cfg["ipv6"] != true {
		t.Fatal("explicit overrides did not stay within their scope")
	}
	s.Network = model.Tun
	s.Overrides.Tunnel = true
	if err := PrepareConfig(cfg, s); err != nil || tunnel["stack"] != s.Tunnel.Stack || tunnel["mtu"] != 1500 || tunnel["include-interface"] == nil {
		t.Fatal("TUN options lost inherited fields")
	}
}

func TestUnsafeFileIsRejectedWithoutRewriting(t *testing.T) {
	for _, key := range []string{"ca", "private-key", "certificate"} {
		node := map[string]any{"type": "trojan", key: "/etc/shadow"}
		for _, cfg := range []map[string]any{
			{"proxies": []any{node}},
			{"proxy-providers": map[string]any{"provider": map[string]any{"type": "inline", "payload": []any{node}}}},
		} {
			if ValidateRuntime(cfg) == nil || node[key] != "/etc/shadow" {
				t.Fatal("unsafe key reference accepted or silently stripped")
			}
		}
	}
}

func TestParseProfileYAMLSpecialFloatsMarshalJSON(t *testing.T) {
	cfg, err := parseProfileYAML([]byte("a: .nan\nb: .inf\nc: -.inf\nd: 1.5\n"), false)
	if err != nil {
		t.Fatalf("parseProfileYAML failed: %v", err)
	}
	if _, err := json.Marshal(cfg); err != nil {
		t.Fatalf("json.Marshal failed on normalized YAML: %v", err)
	}
	if _, err := parseProfileYAML([]byte("a: [unclosed-secret-token"), true); err == nil || err.Error() != "无法解析配置 YAML" {
		t.Fatalf("expected generic error for encrypted YAML, got %v", err)
	}
}

func TestInternalControllerPath(t *testing.T) {
	for _, key := range []string{"external-controller-pipe", "external-controller-unix"} {
		doc := map[string]any{key: "/tmp/untrusted.sock"}
		if ValidateRuntime(doc) == nil || doc[key] != "/tmp/untrusted.sock" {
			t.Fatal("conflicting listener was accepted or silently overwritten")
		}
	}
	first := kernel.Endpoint()
	if !kernel.ValidEndpoint(first) || first == kernel.Endpoint() {
		t.Fatal("private endpoint was invalid or reused")
	}
	for _, path := range []string{"", "127.0.0.1:9090", "/tmp/api.sock", first + "/../../other", first + "."} {
		if kernel.ValidEndpoint(path) {
			t.Fatal("accepted a caller-selected IPC path")
		}
	}
}

func TestProviderFileDeterministic(t *testing.T) {
	files := map[string][]byte{
		"rules/a.yaml":   []byte("from-rules"),
		"ruleset/a.yaml": []byte("from-ruleset"),
		"proxies/a.yaml": []byte("from-proxies"),
	}
	_, firstKey, ok := providerFile(files, "a.yaml")
	if !ok {
		t.Fatal("expected providerFile match")
	}
	for range 32 {
		_, key, ok := providerFile(files, "a.yaml")
		if !ok || key != firstKey {
			t.Fatalf("nondeterministic key: got %q, want %q", key, firstKey)
		}
	}
}

func TestNoImplicitListeners(t *testing.T) {
	d := make(map[string]any)
	if err := PrepareConfig(d, model.Defaults()); err != nil || len(d) != 0 {
		t.Fatal("desktop injected listeners or defaults")
	}
}
