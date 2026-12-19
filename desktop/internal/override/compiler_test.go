// SPDX-License-Identifier: AGPL-3.0-only
package override

import (
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopChain(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires Rust compiler")
	}
	c := Compiler{Root: t.TempDir(), Path: filepath.Join(assets, "override")}
	p := profile.New("覆写次序")
	p.Content = []byte("mode: rule\nmixed-port: 7000\n")
	p.Overrides = []profile.Override{{Ext: "yaml", Text: "mode: direct"}, {Ext: "js", Text: "function main(c) { if(c.mode == 'direct') c.mode='global'; return c; }"}, {Ext: "yaml", Text: "mode: rule", Disabled: true}}
	for _, disable := range []bool{false, true} {
		cfg, _, err := c.Compile(t.Context(), p, "", false, disable)
		if err != nil {
			t.Fatal(err)
		}
		want := "global"
		if disable {
			want = "rule"
		}
		if cfg["mode"] != want {
			t.Errorf("mode %v wanted %s", cfg["mode"], want)
		}
	}
}
func TestPreviewIsolation(t *testing.T) {
	cfg := map[string]any{"allow-lan": true, "mixed-port": 7890, "port": 6789, "tun": map[string]any{"enable": true}, "dns": map[string]any{"listen": "0.0.0.0:53"}, "external-controller-unix": "bad", "listeners": []any{"bad"}}
	if err := Prepare(cfg, 7890, "127.0.0.1:1234", "random", true); err != nil {
		t.Fatal(err)
	}
	if cfg["allow-lan"] != false || cfg["mixed-port"] != 0 || cfg["tun"].(map[string]any)["enable"] != false || cfg["dns"].(map[string]any)["listen"] != nil || cfg["external-controller-unix"] != nil || cfg["listeners"] != nil || cfg["port"] != nil {
		t.Fatal("unexpected listeners")
	}
}
