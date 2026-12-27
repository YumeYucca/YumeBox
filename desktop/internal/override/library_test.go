// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package override

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestOverrideImportUsesPackagedParser(t *testing.T) {
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to packaged core and override tools")
	}
	dir := t.TempDir()
	var chain []Input
	for _, sample := range []struct{ name, ext, content string }{
		{"host.YML", "yaml", "dns: {enable: on}\n"},
		{"script.js", "js", "throw new Error('import must not execute JS'); function main(p) { return p; }"},
	} {
		path := filepath.Join(dir, sample.name)
		if err := os.WriteFile(path, []byte(sample.content), 0o600); err != nil {
			t.Fatal(err)
		}
		file, err := Import(path)
		if err != nil || file.Ext != sample.ext || file.Content != sample.content {
			t.Fatalf("import %q = %+v, %v", sample.name, file, err)
		}
		chain = append(chain, Input{Ext: file.Ext, Content: file.Content})
	}
	for _, builtin := range BuiltIns() {
		content, err := builtin.Read(assets)
		if err != nil {
			t.Fatal(err)
		}
		chain = append(chain, Input{Ext: builtin.Ext, Content: content})
	}
	if err := CheckNative(t.Context(), assets, chain); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []Input{
		{Ext: "js", Content: "function main("},
		{Ext: "yaml", Content: "mode: rule\nmode: direct\n"},
	} {
		if err := CheckNative(t.Context(), assets, []Input{invalid}); err == nil {
			t.Fatalf("packaged parser accepted invalid %s", invalid.Ext)
		}
	}
}

func TestOverrideURLImport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/link":
			http.Redirect(w, r, "/dns.YML?key=hidden", http.StatusFound)
		case "/dns.YML":
			io.WriteString(w, "dns: {enable: true}")
		case "/attachment":
			w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''test%20script.js")
			io.WriteString(w, "function main(p) {return p}")
		case "/source":
			io.WriteString(w, "const main=p=>p;")
		case "/bad.yaml":
			io.WriteString(w, "<html>invalid</html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	for _, sample := range []struct{ source, name, ext string }{
		{"/link", "dns.YML", "yaml"},
		{"/attachment", "test script.js", "js"},
		{"/source", "source.js", "js"},
	} {
		file, err := ImportURL(t.Context(), server.URL+sample.source)
		if err != nil || file.Name != sample.name || file.Ext != sample.ext || file.ID == "" {
			t.Fatalf("import %q = %+v, %v", sample.source, file, err)
		}
	}
	for _, source := range []string{"file:///rules.yaml", "https://user@example.invalid/", server.URL + "/missing", server.URL + "/bad.yaml"} {
		if _, err := ImportURL(t.Context(), source); err == nil {
			t.Fatalf("accepted %s", source)
		}
	}
}
