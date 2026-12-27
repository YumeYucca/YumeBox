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
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/metacubex/age"
)

func TestSharedOverrideIsValidatedWithPlatformFields(t *testing.T) {
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to packaged core and override tools")
	}
	c := New(t.TempDir(), assets)
	profile := model.Profile{
		ID:      "9f0b4b3a-7fa2-4629-909e-047539514f93",
		Content: []byte("mode: direct\nmixed-port: 7787\nrules: ['MATCH,DIRECT']\n"),
	}
	settings := model.Defaults()
	settings.Network = model.CoreOnly
	settings.DefaultOverride = "mode: rule\nmixed-port: 7788\nrules-end: ['DOMAIN,example.invalid,DIRECT']\n"
	settings.Overrides.Port = true
	settings.Port = 7789
	spec, err := c.Compile(context.Background(), profile, "", settings, nil)
	if err != nil {
		t.Fatal(err)
	}
	text := string(spec.Config)
	if spec.State.Port != 7789 || !strings.Contains(text, "mode: rule") ||
		!strings.Contains(text, "DOMAIN,example.invalid,DIRECT") {
		t.Fatalf("unexpected compiled configuration: %s", text)
	}
	settings.DefaultOverride = "mode: invalid\n"
	if _, err := c.Compile(context.Background(), profile, "", settings, nil); err == nil {
		t.Fatal("installed core accepted an invalid compiled configuration")
	}
}

func TestSourceBytesSurviveCompilation(t *testing.T) {
	const yaml = "\xef\xbb\xbf# 原文\r\n---\r\nmode: 'rule'  # keep\r\nsecret: 00123\r\nrules: &rs ['MATCH,DIRECT']"
	for _, o := range []model.Overrides{{}, {Tunnel: true}, {Mode: true}} {
		cfg := model.Defaults()
		cfg.Overrides = o
		src := []byte(yaml)
		out, f, err := compileDocument(src, cfg, false)
		if err != nil || string(out) != yaml || f.Launch.Secret != "00123" {
			t.Fatalf("disabled or dormant override changed source: %v", err)
		}
		src[0] = 'x'
		if string(out) != yaml {
			t.Fatal("rollback bytes alias a mutable editor buffer")
		}
	}
}

func TestProfileOverrideChainWithSelectedMihomo(t *testing.T) {
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to packaged core and override tools")
	}
	c := New(t.TempDir(), assets)
	profile := model.Profile{
		ID:      "274db24c-0937-4c9d-9337-e68750d97fb3",
		Content: []byte("mode: direct\nrules: ['MATCH,DIRECT']\n"),
	}
	settings := model.Defaults()
	settings.Network = model.CoreOnly
	settings.DefaultOverride = "mode: global\n"
	var library *model.OverrideLibrary
	library = library.WithFiles(
		model.OverrideFile{ID: "yaml", Ext: "yaml", Content: "mode: direct\n"},
		model.OverrideFile{ID: "js", Ext: "js", Content: "async function main(profile) { await Promise.resolve(); profile.mode = profile.mode === 'direct' ? 'rule' : 'global'; return profile; }"},
		model.OverrideFile{ID: "disabled", Ext: "js", Content: "throw new Error('disabled entry ran')"},
	)
	chain := []model.OverrideBinding{
		{ID: "builtin-add-direct-rules", Enabled: true},
		{ID: "yaml", Enabled: true},
		{ID: "disabled"},
		{ID: "js", Enabled: true},
	}
	settings.OverrideLibrary = library.WithBindings(profile.ID, chain)
	spec, err := c.Compile(t.Context(), profile, "", settings, nil)
	if err != nil || !strings.Contains(string(spec.Config), "mode: rule") ||
		strings.Count(string(spec.Config), "DIRECT") <= 1 {
		t.Fatalf("ordered built-in/YAML/JS compilation = %v\n%s", err, spec.Config)
	}
	chain[1], chain[3] = chain[3], chain[1]
	settings.OverrideLibrary = library.WithBindings(profile.ID, chain)
	spec, err = c.Compile(t.Context(), profile, "", settings, nil)
	if err != nil || !strings.Contains(string(spec.Config), "mode: direct") {
		t.Fatalf("reordered compilation = %v\n%s", err, spec.Config)
	}
	settings.OverrideLibrary = settings.OverrideLibrary.WithFiles(model.OverrideFile{
		ID: "yaml", Ext: "yaml", Content: "mode: invalid\n",
	})
	if _, err := c.Compile(t.Context(), profile, "", settings, nil); err == nil {
		t.Fatal("selected Mihomo accepted an invalid override result")
	}
}

func TestAgePassesDecryptedYAMLWithoutReencoding(t *testing.T) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	var encrypted bytes.Buffer
	w, err := age.Encrypt(&encrypted, id.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte("# encrypted\r\nmode: 'rule'\r\nsecret: '00042'")
	if _, err := w.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	source, err := decodeSource(model.Profile{Content: encrypted.Bytes()}, id.String())
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := compileDocument(source, model.Defaults(), true)
	if err != nil || !bytes.Equal(out, raw) {
		t.Fatal("decrypted bytes changed")
	}
	if _, _, err := compileDocument([]byte("secret: [bad-key"), model.Defaults(), true); err == nil || err.Error() != "无法解析配置 YAML" {
		t.Fatal("encrypted input was not redacted")
	}
}

func TestOverrideDoesNotChangeAliasConsumers(t *testing.T) {
	for _, source := range []string{
		"base: &net {enable: false, mtu: 1440}\ntun: *net\nother: *net\n",
		"tun: &net {enable: false, mtu: 1440}\nother: *net\n",
		"base: &net {enable: false, mtu: 1440}\ntun: {<<: *net}\nother: *net\n",
		"base: &profile {tun: &net {enable: false, mtu: 1440}}\n<<: *profile\nother: *net\n",
	} {
		raw := []byte(source + "mixed-port: &port 8123\nport: *port\ncopy: *port\nsecret: 000123\n")
		s := model.Defaults()
		s.Network = model.Tun
		s.Overrides = model.Overrides{Tun: true, Port: true}
		body, f, err := compileDocument(raw, s, false)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := parseProfileYAML(body, false)
		if err != nil {
			t.Fatal(err)
		}
		if f.Port != s.Port || f.Launch.Tun["enable"] != true || f.Launch.Tun["mtu"] != 1440 ||
			f.Launch.Secret != "000123" || doc["other"].(map[string]any)["enable"] != false ||
			doc["port"] != 8123 || doc["copy"] != 8123 {
			t.Fatal("overriding one YAML key modified a different consumer")
		}
	}
}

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
	s := model.Defaults()
	s.RoutingMode = "global"
	s.Port = 9999
	original := bytes.Clone(raw)
	body, fields, err := compileDocument(raw, s, false)
	if err != nil {
		t.Fatal(err)
	}
	cfg := fields.values()
	home := t.TempDir()
	p := model.Profile{Files: map[string][]byte{"rules/a.yaml": []byte("payload: []")}}
	if err := stageProviders(home, p, cfg); err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(filepath.Join(home, "rules", "a.yaml")); err != nil || string(body) != "payload: []" {
		t.Fatal("provider was not staged at its configured path")
	}
	if !bytes.Equal(original, body) || !bytes.Equal(original, raw) {
		t.Fatal("disabled overrides modified a profile")
	}
	if port, tun, err := RuntimeNetwork(cfg); err != nil || port != 7800 || !tun {
		t.Fatal("runtime did not follow the profile")
	}
	s.Overrides = model.Overrides{Port: true, LAN: true, Mode: true, Tun: true}
	apply := func() map[string]any {
		t.Helper()
		body, _, err := compileDocument(raw, s, false)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := parseProfileYAML(body, false)
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	cfg = apply()
	tunnel := cfg["tun"].(map[string]any)
	if cfg["mixed-port"] != 9999 || cfg["mode"] != "global" || cfg["allow-lan"] != false ||
		cfg["bind-address"] != "*" || tunnel["enable"] != false || tunnel["mtu"] != 1500 || cfg["ipv6"] != true {
		t.Fatal("explicit overrides did not stay within their scope")
	}
	s.Network = model.Tun
	s.Overrides.Tunnel = true
	tunnel = apply()["tun"].(map[string]any)
	if tunnel["stack"] != s.Tunnel.Stack || tunnel["mtu"] != 1500 || tunnel["include-interface"] == nil {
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
	out, _, err := compileDocument([]byte("{}"), model.Defaults(), false)
	if err != nil || string(out) != "{}" {
		t.Fatal("desktop injected listeners or defaults")
	}
}
