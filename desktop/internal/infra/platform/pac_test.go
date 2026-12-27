// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package platform

import (
	"strings"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestPACUsesAvailableProtocols(t *testing.T) {
	for _, c := range []struct {
		name  string
		ports model.ProxyPorts
		want  string
	}{
		{"mixed", model.ProxyPorts{HTTP: 7890, SOCKS: 7890}, "PROXY 127.0.0.1:7890; SOCKS5 127.0.0.1:7890; DIRECT"},
		{"separate", model.ProxyPorts{HTTP: 7891, SOCKS: 7892}, "PROXY 127.0.0.1:7891; SOCKS5 127.0.0.1:7892; DIRECT"},
		{"HTTP only", model.ProxyPorts{HTTP: 7891}, "PROXY 127.0.0.1:7891; DIRECT"},
		{"SOCKS only", model.ProxyPorts{SOCKS: 7892}, "SOCKS5 127.0.0.1:7892; DIRECT"},
	} {
		t.Run(c.name, func(t *testing.T) {
			script, err := renderPAC("", c.ports)
			if err != nil || !strings.Contains(script, "return "+`"`+c.want+`"`) {
				t.Fatalf("unexpected PAC: %s (%v)", script, err)
			}
		})
	}
	if _, err := renderPAC("", model.ProxyPorts{}); err == nil {
		t.Fatal("PAC requires at least one proxy listener")
	}
}

func TestPACPreservesUserScriptAndLegacyTokens(t *testing.T) {
	source := `function FindProxyForURL(u, h) { return "PROXY localhost:%mixed-port%; SOCKS5 localhost:%mixed-port%"; }`
	ports := model.ProxyPorts{HTTP: 7891, SOCKS: 7892}
	want := `function FindProxyForURL(u, h) { return "PROXY localhost:7891; SOCKS5 localhost:7892"; }`
	script, err := renderPAC(source, ports)
	if err != nil || script != want {
		t.Fatalf("unexpected PAC: %s (%v)", script, err)
	}
	ports.SOCKS = 0
	if _, err := renderPAC(source, ports); err == nil {
		t.Fatal("custom PAC silently referenced an absent listener")
	}
}

func TestPACDoesNotGuessLegacyPortInComputedDirective(t *testing.T) {
	script := `function FindProxyForURL(u, h) { var port = %mixed-port%; return "SOCKS5 127.0.0.1:" + port + "; DIRECT"; }`
	if _, err := renderPAC(script, model.ProxyPorts{HTTP: 7891, SOCKS: 7892}); err == nil {
		t.Fatal("ambiguous legacy token was assigned a protocol")
	}
	mixed, err := renderPAC(script, model.ProxyPorts{HTTP: 7890, SOCKS: 7890})
	if err != nil || !strings.Contains(mixed, "var port = 7890;") {
		t.Fatalf("mixed port compatibility lost: %s (%v)", mixed, err)
	}
	script = strings.ReplaceAll(script, "%mixed-port%", "%socks-port%")
	split, err := renderPAC(script, model.ProxyPorts{HTTP: 7891, SOCKS: 7892})
	if err != nil || !strings.Contains(split, "var port = 7892;") {
		t.Fatalf("explicit SOCKS port not used: %s (%v)", split, err)
	}
}
