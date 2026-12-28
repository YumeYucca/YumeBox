// SPDX-License-Identifier: AGPL-3.0-or-later
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/google/uuid"
	"go.yaml.in/yaml/v3"
)

func TestRouterChain(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "overrides"), 0700); err != nil {
		t.Fatal(err)
	}
	prelude, err := os.ReadFile("../../../override/rust/src/engine/js/prelude.js")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "overrides/prelude.js"), prelude, 0600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "library.json")
	js := model.OverrideFile{ID: uuid.NewString(), Name: "script", Ext: "js", Content: "async function main(p){ if(p.mode!=='direct')throw Error('order'); await Promise.resolve(); return deepMerge(p,yaml.parse('ipv6: true')) }"}
	patch := model.OverrideFile{ID: uuid.NewString(), Name: "patch", Ext: "yaml", Content: "mode: direct"}
	var l *model.OverrideLibrary
	l = l.WithFiles(js, patch).WithBindings("legacy", []model.OverrideBinding{{ID: patch.ID, Enabled: true}, {ID: js.ID, Enabled: true}})
	write := func() {
		data, _ := json.Marshal(l)
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	if err := checkLibrary(file); err != nil {
		t.Fatal(err)
	}
	src := []byte("mode: rule\n")
	out, err := applyLibrary(src, file, "legacy", dir)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if yaml.Unmarshal(out, &result) != nil || result["ipv6"] != true || result["mode"] != "direct" {
		t.Fatal(string(out))
	}
	if out, err = applyLibrary(src, file, "other", dir); err != nil || string(src) != string(out) {
		t.Fatal("profile leaked")
	}
	l.Files[0].Content = "function main(p){throw Error('fail')}"
	write()
	if err := checkLibrary(file); err != nil {
		t.Fatal("import executed script", err)
	}
	if _, err := applyLibrary(src, file, "legacy", dir); err == nil {
		t.Fatal("error ignored")
	}
	l.Files[0].Content = "function main("
	write()
	if checkLibrary(file) == nil {
		t.Fatal("syntax error ignored")
	}
}
