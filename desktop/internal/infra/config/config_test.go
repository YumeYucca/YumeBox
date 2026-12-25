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
	"encoding/json"
	"net/netip"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestPrepareConfigSanitizesDNSAndProxies(t *testing.T) {
	settings := model.Defaults()
	settings.Network = model.CoreOnly
	settings.Port = 7890

	cases := []struct {
		name     string
		listen   any
		want     string
		wantDrop bool
	}{
		{"privileged wildcard", "0.0.0.0:53", "", true},
		{"privileged loopback", "127.0.0.1:53", "", true},
		{"non-privileged wildcard", "0.0.0.0:1053", "127.0.0.1:1053", false},
		{"empty host", ":1053", "127.0.0.1:1053", false},
		{"ipv6 loopback", "[::1]:1053", "[::1]:1053", false},
		{"malformed type", 53, "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := map[string]any{
				"dns": map[string]any{"enable": true, "listen": tc.listen},
				"proxies": []any{
					map[string]any{
						"name":        "node-1",
						"type":        "trojan",
						"ca":          "/etc/shadow",
						"certificate": "/etc/passwd",
						"private-key": "/var/lib/yumebox/service.json",
						"ca-str":      "-----BEGIN CERTIFICATE-----",
					},
					map[string]any{
						"name":        "wg-1",
						"type":        "wireguard",
						"private-key": "cHJpdmF0ZS1rZXktYmFzZTY0LWRhdGE=",
					},
					map[string]any{
						"name":        "ssh-inline",
						"type":        "ssh",
						"certificate": "-----BEGIN CERTIFICATE-----\nABC\n-----END CERTIFICATE-----",
						"private-key": "-----BEGIN PRIVATE KEY-----\nXYZ\n-----END PRIVATE KEY-----",
					},
				},
				"proxy-providers": map[string]any{
					"inline-sub": map[string]any{
						"type": "inline",
						"payload": []any{
							map[string]any{
								"name":        "inline-node",
								"type":        "vless",
								"ca":          "/etc/shadow",
								"private-key": "/etc/secret.key",
							},
						},
					},
				},
			}
			if err := PrepareConfig(cfg, settings, "127.0.0.1:19090", "secret"); err != nil {
				t.Fatalf("PrepareConfig error: %v", err)
			}
			dns := cfg["dns"].(map[string]any)
			got, exists := dns["listen"]
			if tc.wantDrop {
				if exists {
					t.Fatalf("expected dns.listen to be removed, got %v", got)
				}
			} else if got != tc.want {
				t.Fatalf("dns.listen = %v, want %q", got, tc.want)
			}
			proxies := cfg["proxies"].([]any)
			proxy := proxies[0].(map[string]any)
			for _, forbidden := range []string{"ca", "certificate", "private-key"} {
				if _, ok := proxy[forbidden]; ok {
					t.Fatalf("expected proxy.%s to be stripped", forbidden)
				}
			}
			if proxy["ca-str"] == "" {
				t.Fatalf("expected inline ca-str to be preserved")
			}
			wg := proxies[1].(map[string]any)
			if wg["private-key"] != "cHJpdmF0ZS1rZXktYmFzZTY0LWRhdGE=" {
				t.Fatalf("expected WireGuard private-key to be preserved, got %v", wg["private-key"])
			}
			sshNode := proxies[2].(map[string]any)
			if sshNode["certificate"] == nil || sshNode["private-key"] == nil {
				t.Fatalf("expected inline PEM certificate/private-key to be preserved")
			}
			inlinePayload := cfg["proxy-providers"].(map[string]any)["inline-sub"].(map[string]any)["payload"].([]any)[0].(map[string]any)
			if _, ok := inlinePayload["ca"]; ok {
				t.Fatalf("expected inline proxy-provider ca path to be stripped")
			}
			if _, ok := inlinePayload["private-key"]; ok {
				t.Fatalf("expected inline proxy-provider private-key path to be stripped")
			}
		})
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

func TestAllocControllerAvoidsPortAndRotatesToken(t *testing.T) {
	ep1, tok1, err := allocController(7890)
	if err != nil {
		t.Fatalf("allocController failed: %v", err)
	}
	addr, err := netip.ParseAddrPort(ep1)
	if err != nil || int(addr.Port()) == 7890 {
		t.Fatalf("unexpected endpoint %q", ep1)
	}
	_, tok2, err := allocController(int(addr.Port()))
	if err != nil {
		t.Fatalf("second allocController failed: %v", err)
	}
	if tok1 == tok2 || len(tok1) != 64 {
		t.Fatalf("expected distinct 64-hex tokens, got %q and %q", tok1, tok2)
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

func TestPrepareConfigAllowLAN(t *testing.T) {
	base := model.Defaults()
	base.Port = 7890

	docOff := map[string]any{"allow-lan": true, "bind-address": "*"}
	if err := PrepareConfig(docOff, base, "127.0.0.1:19090", "secret"); err != nil {
		t.Fatal(err)
	}
	if docOff["allow-lan"] != false || docOff["bind-address"] != "127.0.0.1" {
		t.Fatalf("AllowLAN=false produced allow-lan=%v bind-address=%v", docOff["allow-lan"], docOff["bind-address"])
	}

	lan := base
	lan.AllowLAN = true
	docOn := map[string]any{}
	if err := PrepareConfig(docOn, lan, "127.0.0.1:19090", "secret"); err != nil {
		t.Fatal(err)
	}
	if docOn["allow-lan"] != true || docOn["bind-address"] != "*" {
		t.Fatalf("AllowLAN=true produced allow-lan=%v bind-address=%v", docOn["allow-lan"], docOn["bind-address"])
	}
	if docOn["external-controller"] != "127.0.0.1:19090" {
		t.Fatalf("external-controller changed unexpectedly: %v", docOn["external-controller"])
	}
}
